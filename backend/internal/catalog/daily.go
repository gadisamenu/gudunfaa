package catalog

import (
	"context"
	"time"

	"hambaa/internal/catalog/catalogdb"
	"hambaa/internal/platform/db"
)

// Daily picks (F32): the same word, proverb and riddle for everyone on a
// given day, chosen from public items only so the response can be cached.

type Daily struct {
	Day     string          `json:"day"`
	Entry   *Summary        `json:"entry,omitempty"`
	Proverb *ProverbSummary `json:"proverb,omitempty"`
	Riddle  *WorkSummary    `json:"riddle,omitempty"`
}

func (s *Service) Daily(ctx context.Context, now time.Time) (Daily, error) {
	d := Daily{Day: now.UTC().Format(time.DateOnly)}
	if e, err := s.q.DailyEntry(ctx, d.Day); err == nil {
		d.Entry = &Summary{ID: e.ID, Headword: e.Headword, PartOfSpeech: e.PartOfSpeech, Summary: e.Summary}
	} else if !db.IsNoRows(err) {
		return d, err
	}
	if p, err := s.q.DailyProverb(ctx, d.Day); err == nil {
		d.Proverb = &ProverbSummary{ID: p.ID, Text: p.Text, Meaning: p.Meaning}
	} else if !db.IsNoRows(err) {
		return d, err
	}
	r, err := s.q.DailyWork(ctx, catalogdb.DailyWorkParams{Collection: "riddle", Day: d.Day})
	if err == nil {
		_, regions, rerr := s.Regions(ctx)
		if rerr != nil {
			return d, rerr
		}
		d.Riddle = &WorkSummary{ID: r.ID, Collection: r.Collection, Subtype: r.Subtype, Title: r.Title, Summary: r.Summary, Region: regionRef(regions, r.RegionID)}
	} else if !db.IsNoRows(err) {
		return d, err
	}
	return d, nil
}

// Counts are public item counts per collection ("entry", "proverb" and each
// work collection), for showing real numbers instead of claims.
func (s *Service) Counts(ctx context.Context) (map[string]int, error) {
	rows, err := s.q.CollectionCounts(ctx)
	if err != nil {
		return nil, err
	}
	out := map[string]int{"entry": 0, "proverb": 0}
	for c := range collections {
		out[c] = 0
	}
	for _, r := range rows {
		out[r.Collection] = int(r.N)
	}
	return out, nil
}
