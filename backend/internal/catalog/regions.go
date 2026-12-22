package catalog

import (
	"context"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"hambaa/internal/catalog/catalogdb"
	"hambaa/internal/identity"
	"hambaa/internal/platform/apperr"
	"hambaa/internal/platform/db"
)

// Admins extend the region list (F8, D4). Ids are stable once used, so
// only names, kind and order can change.

type RegionInput struct {
	ID     string `json:"id"`
	NameOm string `json:"name_om"`
	NameEn string `json:"name_en"`
	Kind   string `json:"kind"`
	Sort   int32  `json:"sort"`
}

var regionID = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

func (in *RegionInput) validate() error {
	in.ID = strings.TrimSpace(in.ID)
	in.NameOm, in.NameEn = strings.TrimSpace(in.NameOm), strings.TrimSpace(in.NameEn)
	if len(in.ID) < 2 || len(in.ID) > 40 || !regionID.MatchString(in.ID) {
		return apperr.Invalidf("invalid_region_id", "the id must be 2 to 40 lower-case letters, digits and dashes")
	}
	for _, n := range []string{in.NameOm, in.NameEn} {
		if c := utf8.RuneCountInString(n); c < 1 || c > 80 {
			return apperr.Invalidf("invalid_region_name", "names must be 1 to 80 characters")
		}
	}
	if in.Kind == "" {
		in.Kind = "region"
	}
	if in.Kind != "region" && in.Kind != "diaspora" && in.Kind != "other" {
		return apperr.Invalidf("invalid_region_kind", "kind must be region, diaspora or other")
	}
	return nil
}

func (s *Service) resetRegions() {
	s.regionsMu.Lock()
	s.regionsAt = time.Time{}
	s.regionsMu.Unlock()
}

func (s *Service) CreateRegion(ctx context.Context, actor *identity.User, in RegionInput) error {
	if err := in.validate(); err != nil {
		return err
	}
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		err := s.q.WithTx(tx).InsertRegion(ctx, catalogdb.InsertRegionParams{ID: in.ID, NameOm: in.NameOm, NameEn: in.NameEn, Kind: in.Kind, Sort: in.Sort})
		if db.IsUniqueViolation(err) {
			return apperr.New(apperr.Conflict, "region_exists", "a region with this id exists")
		}
		if err != nil {
			return err
		}
		return s.audit.Record(ctx, tx, actor.Actor(), "region.created", "region", nil, map[string]any{"region_id": in.ID, "name_en": in.NameEn})
	})
	s.resetRegions()
	return err
}

func (s *Service) UpdateRegion(ctx context.Context, actor *identity.User, in RegionInput) error {
	if err := in.validate(); err != nil {
		return err
	}
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		n, err := s.q.WithTx(tx).UpdateRegion(ctx, catalogdb.UpdateRegionParams{ID: in.ID, NameOm: in.NameOm, NameEn: in.NameEn, Kind: in.Kind, Sort: in.Sort})
		if err != nil {
			return err
		}
		if n == 0 {
			return apperr.NotFoundf("region not found")
		}
		return s.audit.Record(ctx, tx, actor.Actor(), "region.updated", "region", nil, map[string]any{"region_id": in.ID, "name_en": in.NameEn})
	})
	s.resetRegions()
	return err
}
