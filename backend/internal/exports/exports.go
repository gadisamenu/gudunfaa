// Package exports runs database backups (F24) and content exports (F25).
// It reads content only through the other modules' services, so it can
// become its own service later (growth path: "Archive & Export").
package exports

import (
	"archive/tar"
	"bufio"
	"compress/gzip"
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"hambaa/internal/archive"
	"hambaa/internal/audit"
	"hambaa/internal/catalog"
	"hambaa/internal/consent"
	"hambaa/internal/events"
	"hambaa/internal/exports/exportsdb"
	"hambaa/internal/identity"
	"hambaa/internal/media"
	"hambaa/internal/platform/apperr"
	"hambaa/internal/platform/db"
	"hambaa/internal/platform/storage"
)

//go:embed format.md
var formatDoc []byte

const (
	formatName    = "hambaa-export"
	formatVersion = 1
	keepBackups   = 14
)

type Service struct {
	pool    *pgxpool.Pool
	q       *exportsdb.Queries
	store   storage.Store
	catalog *catalog.Service
	archive *archive.Service
	consent *consent.Service
	media   *media.Service
	audit   *audit.Service
	river   *river.Client[pgx.Tx]

	databaseURL string
	pgDump      []string
	pgRestore   []string
}

type Options struct {
	Store       storage.Store
	DatabaseURL string
	PgDump      string
	PgRestore   string
}

func NewService(pool *pgxpool.Pool, cat *catalog.Service, arch *archive.Service, cons *consent.Service, med *media.Service, aud *audit.Service, o Options) *Service {
	return &Service{
		pool: pool, q: exportsdb.New(pool), store: o.Store, catalog: cat, archive: arch, consent: cons, media: med, audit: aud,
		databaseURL: o.DatabaseURL, pgDump: strings.Fields(o.PgDump), pgRestore: strings.Fields(o.PgRestore),
	}
}

func (s *Service) SetClient(c *river.Client[pgx.Tx]) { s.river = c }

type Run struct {
	ID         uuid.UUID       `json:"id"`
	Kind       string          `json:"kind"`
	Scope      *string         `json:"scope,omitempty"`
	Status     string          `json:"status"`
	Bytes      *int64          `json:"bytes,omitempty"`
	Counts     json.RawMessage `json:"counts"`
	Verified   bool            `json:"verified"`
	Error      *string         `json:"error,omitempty"`
	CreatedAt  time.Time       `json:"created_at"`
	FinishedAt *time.Time      `json:"finished_at,omitempty"`
}

func toRun(r exportsdb.ExportsRun) Run {
	return Run{ID: r.ID, Kind: r.Kind, Scope: r.Scope, Status: r.Status, Bytes: r.Bytes, Counts: r.Counts,
		Verified: r.Verified, Error: r.Error, CreatedAt: r.CreatedAt, FinishedAt: r.FinishedAt}
}

func (s *Service) List(ctx context.Context, kind string) ([]Run, error) {
	rows, err := s.q.ListRuns(ctx, kind)
	if err != nil {
		return nil, err
	}
	out := make([]Run, len(rows))
	for i, r := range rows {
		out[i] = toRun(r)
	}
	return out, nil
}

// Start queues a backup or an export. actor is nil for scheduled runs.
func (s *Service) Start(ctx context.Context, actor *identity.User, kind, scope string) (Run, error) {
	var sc *string
	switch kind {
	case "backup":
	case "export":
		if scope != "full" && scope != "public" {
			return Run{}, apperr.Invalidf("invalid_scope", "scope must be full or public")
		}
		sc = &scope
	default:
		return Run{}, apperr.Invalidf("invalid_kind", "kind must be backup or export")
	}
	id, err := uuid.NewV7()
	if err != nil {
		return Run{}, err
	}
	var by *uuid.UUID
	if actor != nil {
		by = &actor.ID
	}
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := s.q.WithTx(tx).InsertRun(ctx, exportsdb.InsertRunParams{ID: id, Kind: kind, Scope: sc, RequestedBy: by}); err != nil {
			return err
		}
		if _, err := s.river.InsertTx(ctx, tx, runArgs{ID: id}, &river.InsertOpts{MaxAttempts: 3}); err != nil {
			return err
		}
		return s.audit.Record(ctx, tx, actor.Actor(), kind+".started", "", nil, map[string]any{"run_id": id, "scope": scope})
	})
	if err != nil {
		return Run{}, err
	}
	r, err := s.q.GetRun(ctx, id)
	return toRun(r), err
}

// Perform does the work of a queued run and records the outcome.
func (s *Service) Perform(ctx context.Context, id uuid.UUID) error {
	r, err := s.q.GetRun(ctx, id)
	if db.IsNoRows(err) {
		return nil
	}
	if err != nil || r.Status != "running" {
		return err
	}
	var key string
	var size int64
	var counts map[string]int
	verified := false
	if r.Kind == "backup" {
		key, size, verified, err = s.backup(ctx, r)
	} else {
		key, size, counts, err = s.export(ctx, r, *r.Scope)
		verified = err == nil
	}
	if err != nil {
		msg := err.Error()
		_ = s.q.FailRun(context.WithoutCancel(ctx), exportsdb.FailRunParams{ID: id, Error: &msg})
		return err
	}
	raw, _ := json.Marshal(counts)
	if counts == nil {
		raw = []byte("{}")
	}
	if err := s.q.FinishRun(ctx, exportsdb.FinishRunParams{ID: id, Key: &key, Bytes: &size, Counts: raw, Verified: verified}); err != nil {
		return err
	}
	if r.Kind == "backup" {
		return s.prune(ctx)
	}
	return nil
}

// backup writes a pg_dump of the whole database and checks it can be read
// back with pg_restore --list before keeping it.
func (s *Service) backup(ctx context.Context, r exportsdb.ExportsRun) (string, int64, bool, error) {
	if len(s.pgDump) == 0 {
		return "", 0, false, errors.New("PG_DUMP is not set")
	}
	f, err := os.CreateTemp("", "backup-*.dump")
	if err != nil {
		return "", 0, false, err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	args := append(append([]string{}, s.pgDump[1:]...), "--format=custom", "--no-owner", "--no-acl", s.databaseURL)
	cmd := exec.CommandContext(ctx, s.pgDump[0], args...)
	var stderr strings.Builder
	cmd.Stdout, cmd.Stderr = f, &stderr
	if err := cmd.Run(); err != nil {
		return "", 0, false, fmt.Errorf("pg_dump: %w: %s", err, strings.TrimSpace(stderr.String()))
	}
	size, err := f.Seek(0, io.SeekEnd)
	if err != nil || size == 0 {
		return "", 0, false, fmt.Errorf("pg_dump wrote nothing: %v", err)
	}
	verified := false
	if len(s.pgRestore) > 0 {
		if _, err := f.Seek(0, io.SeekStart); err != nil {
			return "", 0, false, err
		}
		check := exec.CommandContext(ctx, s.pgRestore[0], append(append([]string{}, s.pgRestore[1:]...), "--list")...)
		check.Stdin, check.Stdout = f, io.Discard
		if err := check.Run(); err != nil {
			return "", 0, false, fmt.Errorf("backup does not read back: %w", err)
		}
		verified = true
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return "", 0, false, err
	}
	key := "backups/" + r.CreatedAt.UTC().Format("20060102-150405") + "-" + r.ID.String() + ".dump"
	return key, size, verified, s.store.Put(ctx, key, f, size, "application/octet-stream")
}

func (s *Service) prune(ctx context.Context) error {
	old, err := s.q.OldBackups(ctx, keepBackups)
	if err != nil {
		return err
	}
	for _, b := range old {
		if b.Key != nil {
			if err := s.store.Delete(ctx, *b.Key); err != nil {
				return err
			}
		}
		if err := s.q.DeleteRun(ctx, b.ID); err != nil {
			return err
		}
	}
	return nil
}

type manifest struct {
	Format    string         `json:"format"`
	Version   int            `json:"version"`
	Scope     string         `json:"scope"`
	CreatedAt time.Time      `json:"created_at"`
	Counts    map[string]int `json:"counts"`
}

// line is one item in items.jsonl.
type line struct {
	Ref        catalog.ItemRef         `json:"ref"`
	Data       json.RawMessage         `json:"data"`
	Credits    any                     `json:"credits"`
	Recordings []media.PublicRecording `json:"recordings"`
	Revisions  []archive.Revision      `json:"revisions,omitempty"`
	Removals   any                     `json:"removals,omitempty"`
	Media      []media.FileRecord      `json:"media,omitempty"`
}

func (s *Service) export(ctx context.Context, r exportsdb.ExportsRun, scope string) (string, int64, map[string]int, error) {
	f, err := os.CreateTemp("", "export-*.tar.gz")
	if err != nil {
		return "", 0, nil, err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	counts, err := s.WriteExport(ctx, f, scope)
	if err != nil {
		return "", 0, nil, err
	}
	size, err := f.Seek(0, io.SeekCurrent)
	if err != nil {
		return "", 0, nil, err
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return "", 0, nil, err
	}
	key := "exports/" + r.CreatedAt.UTC().Format("20060102-150405") + "-" + scope + "-" + r.ID.String() + ".tar.gz"
	return key, size, counts, s.store.Put(ctx, key, f, size, "application/gzip")
}

// WriteExport writes a complete export to w (format.md).
func (s *Service) WriteExport(ctx context.Context, w io.Writer, scope string) (map[string]int, error) {
	full := scope == "full"
	refs, err := s.catalog.ItemRefs(ctx, !full)
	if err != nil {
		return nil, err
	}
	regions, err := s.catalog.AllRegions(ctx)
	if err != nil {
		return nil, err
	}

	items, err := os.CreateTemp("", "items-*.jsonl")
	if err != nil {
		return nil, err
	}
	defer os.Remove(items.Name())
	defer items.Close()
	buf := bufio.NewWriter(items)
	enc := json.NewEncoder(buf)
	counts := map[string]int{}
	type file struct{ name, key string }
	var files []file
	for _, ref := range refs {
		revs, err := s.archive.AllRevisions(ctx, ref.Type, ref.ID)
		if err != nil {
			return nil, err
		}
		if len(revs) == 0 {
			continue
		}
		l := line{Ref: ref, Data: revs[len(revs)-1].Data, Recordings: []media.PublicRecording{}}
		recs, err := s.media.ExportItem(ctx, ref.Type, ref.ID)
		if err != nil {
			return nil, err
		}
		for _, m := range recs {
			l.Recordings = append(l.Recordings, media.Public(m))
			if m.Key != nil {
				files = append(files, file{"media/" + m.ID.String() + ".m4a", *m.Key})
			}
			if full {
				files = append(files, file{"originals/" + m.ID.String(), m.OriginalKey})
			}
		}
		if full {
			cx, err := s.consent.ExportItem(ctx, ref.Type, ref.ID)
			if err != nil {
				return nil, err
			}
			l.Credits, l.Removals, l.Revisions, l.Media = cx.Credits, cx.Removals, revs, recs
		} else {
			l.Ref.CreatedBy = nil // account ids stay private
			if l.Credits, err = s.consent.PublicCredits(ctx, ref.Type, ref.ID); err != nil {
				return nil, err
			}
		}
		if err := enc.Encode(l); err != nil {
			return nil, err
		}
		key := ref.Type
		if ref.Collection != "" {
			key = ref.Collection
		}
		counts[key]++
	}
	if err := buf.Flush(); err != nil {
		return nil, err
	}
	counts["recordings"] = 0
	for _, f := range files {
		if strings.HasPrefix(f.name, "media/") {
			counts["recordings"]++
		}
	}

	gz := gzip.NewWriter(w)
	tw := tar.NewWriter(gz)
	now := time.Now().UTC()
	add := func(name string, size int64, r io.Reader) error {
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: size, ModTime: now, Typeflag: tar.TypeReg}); err != nil {
			return err
		}
		_, err := io.CopyN(tw, r, size)
		return err
	}
	addBytes := func(name string, b []byte) error { return add(name, int64(len(b)), strings.NewReader(string(b))) }

	man, _ := json.MarshalIndent(manifest{Format: formatName, Version: formatVersion, Scope: scope, CreatedAt: now, Counts: counts}, "", "  ")
	reg, _ := json.MarshalIndent(regions, "", "  ")
	if err := addBytes("manifest.json", man); err != nil {
		return nil, err
	}
	if err := addBytes("README.md", formatDoc); err != nil {
		return nil, err
	}
	if err := addBytes("regions.json", reg); err != nil {
		return nil, err
	}
	size, err := items.Seek(0, io.SeekCurrent)
	if err != nil {
		return nil, err
	}
	if _, err := items.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	if err := add("items.jsonl", size, items); err != nil {
		return nil, err
	}
	for _, f := range files {
		obj, err := s.media.OpenKey(ctx, f.key)
		if errors.Is(err, storage.ErrNotFound) {
			continue
		}
		if err != nil {
			return nil, err
		}
		err = add(f.name, obj.Size(), obj)
		obj.Close()
		if err != nil {
			return nil, err
		}
	}
	if err := tw.Close(); err != nil {
		return nil, err
	}
	return counts, gz.Close()
}

// Open returns a finished run's file for download.
func (s *Service) Open(ctx context.Context, id uuid.UUID) (Run, storage.Object, error) {
	r, err := s.q.GetRun(ctx, id)
	if db.IsNoRows(err) {
		return Run{}, nil, apperr.NotFoundf("not found")
	}
	if err != nil {
		return Run{}, nil, err
	}
	return s.openRun(ctx, r)
}

func (s *Service) openRun(ctx context.Context, r exportsdb.ExportsRun) (Run, storage.Object, error) {
	if r.Status != "done" || r.Key == nil {
		return Run{}, nil, apperr.NotFoundf("not ready")
	}
	obj, err := s.store.Open(ctx, *r.Key)
	if errors.Is(err, storage.ErrNotFound) {
		return Run{}, nil, apperr.NotFoundf("not found")
	}
	return toRun(r), obj, err
}

// LatestPublic is the newest open-data export, which anyone may download.
func (s *Service) LatestPublic(ctx context.Context) (Run, storage.Object, error) {
	scope := "public"
	r, err := s.q.LatestDone(ctx, exportsdb.LatestDoneParams{Kind: "export", Scope: &scope})
	if db.IsNoRows(err) {
		return Run{}, nil, apperr.NotFoundf("no public export yet")
	}
	if err != nil {
		return Run{}, nil, err
	}
	return s.openRun(ctx, r)
}

// HandleItemEvent keeps exports from outliving a removal (D8): when an item
// is hidden or stops being public, public exports are withdrawn and a new
// one is queued; after a purge, full exports are withdrawn too. Copies
// people already downloaded cannot be recalled, which the policy says.
func (s *Service) HandleItemEvent(ctx context.Context, e events.Event) error {
	scopes := []string{}
	switch e.Type {
	case events.ItemRemoved:
		scopes = append(scopes, "public")
	case events.ConsentChanged:
		var d struct {
			To string `json:"to"`
		}
		if json.Unmarshal(e.Data, &d) == nil && d.To != "public" {
			scopes = append(scopes, "public")
		}
	case events.ItemPurged:
		scopes = append(scopes, "public", "full")
	}
	for _, scope := range scopes {
		runs, err := s.q.ListDoneExports(ctx, &scope)
		if err != nil {
			return err
		}
		for _, r := range runs {
			if r.Key != nil {
				if err := s.store.Delete(ctx, *r.Key); err != nil {
					return err
				}
			}
			msg := "withdrawn: an item in it was removed"
			if err := s.q.WithdrawRun(ctx, exportsdb.WithdrawRunParams{ID: r.ID, Error: &msg}); err != nil {
				return err
			}
		}
		if scope == "public" && len(runs) > 0 {
			running, err := s.q.CountRunning(ctx, &scope)
			if err != nil {
				return err
			}
			if running == 0 {
				if _, err := s.Start(ctx, nil, "export", "public"); err != nil {
					return err
				}
			}
		}
	}
	return nil
}
