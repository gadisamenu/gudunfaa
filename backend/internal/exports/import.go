package exports

import (
	"archive/tar"
	"bufio"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hambaa/internal/archive"
	"hambaa/internal/catalog"
	"hambaa/internal/consent"
	"hambaa/internal/media"
)

type importLine struct {
	Ref       catalog.ItemRef         `json:"ref"`
	Data      json.RawMessage         `json:"data"`
	Credits   []consent.CreditRecord  `json:"credits"`
	Revisions []archive.Revision      `json:"revisions"`
	Removals  []consent.RemovalRecord `json:"removals"`
	Media     []media.FileRecord      `json:"media"`
}

// Import loads a full export into an empty archive (F25: "can be loaded
// into a fresh copy of the site"). It returns item counts.
func (s *Service) Import(ctx context.Context, r io.Reader) (map[string]int, error) {
	existing, err := s.catalog.ItemRefs(ctx, false)
	if err != nil {
		return nil, err
	}
	if len(existing) > 0 {
		return nil, errors.New("import needs an empty archive; this one already has items")
	}
	gz, err := gzip.NewReader(r)
	if err != nil {
		return nil, fmt.Errorf("not a gzip file: %w", err)
	}
	tr := tar.NewReader(gz)
	var man manifest
	var regions []catalog.RegionInput
	items, err := os.CreateTemp("", "import-*.jsonl")
	if err != nil {
		return nil, err
	}
	defer os.Remove(items.Name())
	defer items.Close()
	haveItems := false

	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		switch {
		case h.Name == "manifest.json":
			if err := json.NewDecoder(tr).Decode(&man); err != nil {
				return nil, fmt.Errorf("manifest: %w", err)
			}
			if man.Format != formatName || man.Version != formatVersion {
				return nil, fmt.Errorf("unsupported export: %s version %d", man.Format, man.Version)
			}
			if man.Scope != "full" {
				return nil, errors.New("only a full export can be imported; a public export lacks consent records")
			}
		case h.Name == "regions.json":
			if err := json.NewDecoder(tr).Decode(&regions); err != nil {
				return nil, fmt.Errorf("regions: %w", err)
			}
		case h.Name == "items.jsonl":
			if _, err := io.Copy(items, tr); err != nil {
				return nil, err
			}
			haveItems = true
		case strings.HasPrefix(h.Name, "media/") && strings.HasSuffix(h.Name, ".m4a"):
			id, err := uuid.Parse(strings.TrimSuffix(strings.TrimPrefix(h.Name, "media/"), ".m4a"))
			if err != nil {
				return nil, fmt.Errorf("bad file name %q", h.Name)
			}
			if err := s.store.Put(ctx, "audio/"+id.String()+".m4a", tr, h.Size, "audio/mp4"); err != nil {
				return nil, err
			}
		case strings.HasPrefix(h.Name, "originals/"):
			id, err := uuid.Parse(strings.TrimPrefix(h.Name, "originals/"))
			if err != nil {
				return nil, fmt.Errorf("bad file name %q", h.Name)
			}
			if err := s.store.Put(ctx, "originals/"+id.String(), tr, h.Size, "application/octet-stream"); err != nil {
				return nil, err
			}
		}
	}
	if man.Format == "" || !haveItems {
		return nil, errors.New("not a complete export: manifest.json or items.jsonl is missing")
	}
	if _, err := items.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}

	counts := map[string]int{}
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := s.catalog.ImportRegionsTx(ctx, tx, regions); err != nil {
			return err
		}
		sc := bufio.NewScanner(items)
		sc.Buffer(make([]byte, 1<<20), 64<<20)
		for n := 1; sc.Scan(); n++ {
			var l importLine
			if err := json.Unmarshal(sc.Bytes(), &l); err != nil {
				return fmt.Errorf("items.jsonl line %d: %w", n, err)
			}
			if err := s.catalog.ImportItemTx(ctx, tx, l.Ref, l.Data); err != nil {
				return fmt.Errorf("item %s: %w", l.Ref.ID, err)
			}
			if err := s.archive.ImportTx(ctx, tx, l.Revisions); err != nil {
				return err
			}
			if err := s.consent.ImportItemTx(ctx, tx, consent.ItemExport{Credits: l.Credits, Removals: l.Removals}); err != nil {
				return err
			}
			for _, m := range l.Media {
				if err := s.media.ImportTx(ctx, tx, m, nil, nil); err != nil {
					return err
				}
			}
			key := l.Ref.Type
			if l.Ref.Collection != "" {
				key = l.Ref.Collection
			}
			counts[key]++
		}
		return sc.Err()
	})
	return counts, err
}
