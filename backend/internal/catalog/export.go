package catalog

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hambaa/internal/catalog/catalogdb"
)

// Export and import (F25). An exported item is its reference plus the
// content of its latest version (the archive snapshot); import writes it
// back with the same id, status and version.

type ItemRef struct {
	Type        string     `json:"type"`
	ID          uuid.UUID  `json:"id"`
	Collection  string     `json:"collection,omitempty"`
	Status      string     `json:"status"`
	Sharing     Sharing    `json:"sharing"`
	Version     int32      `json:"version"`
	CreatedBy   *uuid.UUID `json:"created_by,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	PublishedAt *time.Time `json:"published_at,omitempty"`
}

func (s *Service) ItemRefs(ctx context.Context, publicOnly bool) ([]ItemRef, error) {
	rows, err := s.q.ListItemRefs(ctx, publicOnly)
	if err != nil {
		return nil, err
	}
	out := make([]ItemRef, len(rows))
	for i, r := range rows {
		out[i] = ItemRef{
			Type: r.ItemType, ID: r.ID, Collection: r.Collection, Status: r.Status, Sharing: Sharing(r.Sharing),
			Version: r.Version, CreatedBy: r.CreatedBy, CreatedAt: r.CreatedAt, PublishedAt: r.PublishedAt,
		}
	}
	return out, nil
}

func (s *Service) AllRegions(ctx context.Context) ([]RegionInput, error) {
	rows, err := s.q.ListAllRegions(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]RegionInput, len(rows))
	for i, r := range rows {
		out[i] = RegionInput{ID: r.ID, NameOm: r.NameOm, NameEn: r.NameEn, Kind: r.Kind, Sort: r.Sort}
	}
	return out, nil
}

func (s *Service) ImportRegionsTx(ctx context.Context, tx pgx.Tx, regions []RegionInput) error {
	q := s.q.WithTx(tx)
	for _, r := range regions {
		if err := r.validate(); err != nil {
			return fmt.Errorf("region %s: %w", r.ID, err)
		}
		if err := q.UpsertRegion(ctx, catalogdb.UpsertRegionParams{ID: r.ID, NameOm: r.NameOm, NameEn: r.NameEn, Kind: r.Kind, Sort: r.Sort}); err != nil {
			return err
		}
	}
	s.resetRegions()
	return nil
}

// ImportItemTx writes an exported item back. It publishes no events: an
// import fills a new, empty site.
func (s *Service) ImportItemTx(ctx context.Context, tx pgx.Tx, ref ItemRef, data json.RawMessage) error {
	q := s.q.WithTx(tx)
	switch ref.Type {
	case ItemType:
		var in EntryInput
		if err := json.Unmarshal(data, &in); err != nil {
			return err
		}
		in.Sharing = ref.Sharing
		if err := s.Validate(ctx, &in); err != nil {
			return err
		}
		norm := Normalize(in.Headword)
		err := q.InsertEntry(ctx, catalogdb.InsertEntryParams{
			ID: ref.ID, Headword: in.Headword, HeadwordNorm: norm, SearchKey: SearchKey(in.Headword),
			PartOfSpeech: emptyToNil(in.PartOfSpeech), Sharing: string(in.Sharing), Status: ref.Status,
			CreatedBy: ref.CreatedBy, PublishedAt: ref.PublishedAt,
		})
		if err != nil {
			return err
		}
		if err := insertChildren(ctx, q, ref.ID, in); err != nil {
			return err
		}
		return q.SetEntryImportState(ctx, catalogdb.SetEntryImportStateParams{ID: ref.ID, Version: ref.Version, Status: ref.Status, CreatedAt: ref.CreatedAt, PublishedAt: ref.PublishedAt})
	case ItemProverb:
		var in ProverbInput
		if err := json.Unmarshal(data, &in); err != nil {
			return err
		}
		in.Sharing = ref.Sharing
		if err := s.ValidateProverb(ctx, &in); err != nil {
			return err
		}
		err := q.InsertProverb(ctx, catalogdb.InsertProverbParams{
			ID: ref.ID, Text: in.Text, TextNorm: Normalize(in.Text), SearchKey: SearchKey(in.Text), Meaning: in.Meaning, MeaningLang: in.MeaningLang,
			Literal: emptyToNil(in.Literal), Usage: emptyToNil(in.Usage), RegionID: emptyToNil(in.RegionID),
			Sharing: string(in.Sharing), Status: ref.Status, CreatedBy: ref.CreatedBy, PublishedAt: ref.PublishedAt,
		})
		if err != nil {
			return err
		}
		if err := setItemWords(ctx, q, ItemProverb, ref.ID, append(Tokens(in.Text), in.Words...)); err != nil {
			return err
		}
		return q.SetProverbImportState(ctx, catalogdb.SetProverbImportStateParams{ID: ref.ID, Version: ref.Version, Status: ref.Status, CreatedAt: ref.CreatedAt, PublishedAt: ref.PublishedAt})
	case ItemWork:
		var in WorkInput
		if err := json.Unmarshal(data, &in); err != nil {
			return err
		}
		in.Sharing, in.Collection = ref.Sharing, ref.Collection
		if err := s.ValidateWork(ctx, &in); err != nil {
			return err
		}
		lat, lon := locParts(in.Location)
		err := q.InsertWork(ctx, catalogdb.InsertWorkParams{
			ID: ref.ID, Collection: in.Collection, Subtype: in.Subtype, Title: in.Title, TitleNorm: Normalize(in.Title), SearchKey: SearchKey(in.Title),
			Summary: in.Summary, Body: in.Body, BodyLang: in.BodyLang, Translation: in.Translation, Answer: in.Answer,
			Context: in.Context, RegionID: in.RegionID, Lat: lat, Lon: lon,
			Sharing: string(in.Sharing), Status: ref.Status, CreatedBy: ref.CreatedBy, PublishedAt: ref.PublishedAt,
		})
		if err != nil {
			return err
		}
		if err := setItemWords(ctx, q, ItemWork, ref.ID, workWords(in)); err != nil {
			return err
		}
		return q.SetWorkImportState(ctx, catalogdb.SetWorkImportStateParams{ID: ref.ID, Version: ref.Version, Status: ref.Status, CreatedAt: ref.CreatedAt, PublishedAt: ref.PublishedAt})
	}
	return fmt.Errorf("unknown item type %q", ref.Type)
}
