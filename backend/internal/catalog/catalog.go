// Package catalog owns dictionary content: entries, senses, examples,
// variants and regions (module M2, features F1, F2, F8, F20, F21).
package catalog

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"hambaa/internal/archive"
	"hambaa/internal/audit"
	"hambaa/internal/catalog/catalogdb"
	"hambaa/internal/events"
	"hambaa/internal/identity"
	"hambaa/internal/platform/apperr"
	"hambaa/internal/platform/db"
)

const ItemType = "entry"

type Sharing string

const (
	SharingPublic     Sharing = "public"
	SharingCommunity  Sharing = "community"
	SharingRestricted Sharing = "restricted"
)

var sharingRank = map[Sharing]int{SharingPublic: 1, SharingCommunity: 2, SharingRestricted: 3}

func (s Sharing) Valid() bool { return sharingRank[s] > 0 }

// MoreRestrictiveThan reports whether s shows the item to fewer people than o.
func (s Sharing) MoreRestrictiveThan(o Sharing) bool { return sharingRank[s] > sharingRank[o] }

// VisibleSharing lists the sharing levels a viewer may read (D5).
func VisibleSharing(u *identity.User) []string {
	switch {
	case u == nil:
		return []string{string(SharingPublic)}
	case u.Role.AtLeast(identity.RoleReviewer):
		return []string{string(SharingPublic), string(SharingCommunity), string(SharingRestricted)}
	default:
		return []string{string(SharingPublic), string(SharingCommunity)}
	}
}

var variantKinds = map[string]bool{"regional": true, "dialect": true, "spelling": true, "script": true}

type Region struct {
	ID     string `json:"id"`
	NameOm string `json:"name_om"`
	NameEn string `json:"name_en"`
	Kind   string `json:"kind"`
}

type Example struct {
	Text        string  `json:"text"`
	Translation *string `json:"translation,omitempty"`
	Region      *Region `json:"region,omitempty"`
}

type Sense struct {
	Definition     string    `json:"definition"`
	DefinitionLang string    `json:"definition_lang"`
	Region         *Region   `json:"region,omitempty"`
	UsageNote      *string   `json:"usage_note,omitempty"`
	Examples       []Example `json:"examples"`
}

type Variant struct {
	Form   string  `json:"form"`
	Kind   string  `json:"kind"`
	Region *Region `json:"region,omitempty"`
	Note   *string `json:"note,omitempty"`
}

type Entry struct {
	ID           uuid.UUID  `json:"id"`
	Headword     string     `json:"headword"`
	PartOfSpeech *string    `json:"part_of_speech,omitempty"`
	Sharing      Sharing    `json:"sharing"`
	Status       string     `json:"status"`
	Version      int32      `json:"version"`
	Senses       []Sense    `json:"senses"`
	Variants     []Variant  `json:"variants"`
	PublishedAt  *time.Time `json:"published_at,omitempty"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

type Summary struct {
	ID           uuid.UUID `json:"id"`
	Headword     string    `json:"headword"`
	PartOfSpeech *string   `json:"part_of_speech,omitempty"`
	Summary      string    `json:"summary"`
}

type Service struct {
	pool    *pgxpool.Pool
	q       *catalogdb.Queries
	archive *archive.Service
	audit   *audit.Service
	bus     *events.Bus

	regionsMu      sync.RWMutex
	regions        map[string]Region
	regionsOrdered []Region
	regionsAt      time.Time
}

func NewService(pool *pgxpool.Pool, arch *archive.Service, aud *audit.Service, bus *events.Bus) *Service {
	return &Service{pool: pool, q: catalogdb.New(pool), archive: arch, audit: aud, bus: bus}
}

// Regions are tiny and rarely change, so each instance caches them briefly.
const regionsTTL = 5 * time.Minute

func (s *Service) Regions(ctx context.Context) ([]Region, map[string]Region, error) {
	s.regionsMu.RLock()
	if time.Since(s.regionsAt) < regionsTTL {
		defer s.regionsMu.RUnlock()
		return s.regionsOrdered, s.regions, nil
	}
	s.regionsMu.RUnlock()

	rows, err := s.q.ListRegions(ctx)
	if err != nil {
		return nil, nil, err
	}
	ordered := make([]Region, len(rows))
	byID := make(map[string]Region, len(rows))
	for i, r := range rows {
		ordered[i] = Region{ID: r.ID, NameOm: r.NameOm, NameEn: r.NameEn, Kind: r.Kind}
		byID[r.ID] = ordered[i]
	}

	s.regionsMu.Lock()
	s.regions, s.regionsOrdered, s.regionsAt = byID, ordered, time.Now()
	s.regionsMu.Unlock()
	return ordered, byID, nil
}

func regionRef(byID map[string]Region, id *string) *Region {
	if id == nil {
		return nil
	}
	if r, ok := byID[*id]; ok {
		return &r
	}
	return nil
}

// Get returns a published entry the viewer may see (D5).
func (s *Service) Get(ctx context.Context, viewer *identity.User, id uuid.UUID) (Entry, error) {
	row, err := s.q.GetVisibleEntry(ctx, catalogdb.GetVisibleEntryParams{ID: id, Sharing: VisibleSharing(viewer)})
	if db.IsNoRows(err) {
		return Entry{}, apperr.NotFoundf("entry not found")
	}
	if err != nil {
		return Entry{}, err
	}
	return s.load(ctx, catalogdb.GetEntryAnyRow{
		ID: row.ID, Headword: row.Headword, PartOfSpeech: row.PartOfSpeech, Sharing: row.Sharing, Status: "published",
		Version: row.Version, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt, PublishedAt: row.PublishedAt,
	})
}

// GetAny returns an entry in any status. For reviewers and other modules only.
func (s *Service) GetAny(ctx context.Context, id uuid.UUID) (Entry, error) {
	row, err := s.q.GetEntryAny(ctx, id)
	if db.IsNoRows(err) {
		return Entry{}, apperr.NotFoundf("entry not found")
	}
	if err != nil {
		return Entry{}, err
	}
	return s.load(ctx, row)
}

func (s *Service) load(ctx context.Context, row catalogdb.GetEntryAnyRow) (Entry, error) {
	id := row.ID
	_, regions, err := s.Regions(ctx)
	if err != nil {
		return Entry{}, err
	}
	senses, err := s.q.ListSenses(ctx, id)
	if err != nil {
		return Entry{}, err
	}
	examples, err := s.q.ListExamplesForEntry(ctx, id)
	if err != nil {
		return Entry{}, err
	}
	variants, err := s.q.ListVariants(ctx, id)
	if err != nil {
		return Entry{}, err
	}

	bySense := map[uuid.UUID][]Example{}
	for _, x := range examples {
		bySense[x.SenseID] = append(bySense[x.SenseID], Example{Text: x.Text, Translation: x.Translation, Region: regionRef(regions, x.RegionID)})
	}
	e := Entry{
		ID: row.ID, Headword: row.Headword, PartOfSpeech: row.PartOfSpeech, Sharing: Sharing(row.Sharing),
		Status: row.Status, Version: row.Version, PublishedAt: row.PublishedAt, UpdatedAt: row.UpdatedAt,
		Senses: make([]Sense, len(senses)), Variants: make([]Variant, len(variants)),
	}
	for i, sn := range senses {
		e.Senses[i] = Sense{
			Definition: sn.Definition, DefinitionLang: sn.DefinitionLang, Region: regionRef(regions, sn.RegionID),
			UsageNote: sn.UsageNote, Examples: bySense[sn.ID],
		}
		if e.Senses[i].Examples == nil {
			e.Senses[i].Examples = []Example{}
		}
	}
	for i, v := range variants {
		e.Variants[i] = Variant{Form: v.Form, Kind: v.Kind, Region: regionRef(regions, v.RegionID), Note: v.Note}
	}
	return e, nil
}

const (
	pageSize       = 20
	maxSearchPages = 10
)

type browseCursor struct {
	Norm string    `json:"n"`
	ID   uuid.UUID `json:"i"`
}

// Browse lists entries alphabetically with keyset pagination (S5).
// Without a cursor, from (e.g. a letter) sets where the list starts.
// Region, when set, keeps entries with a sense or variant from that region.
// It returns the cursor for the next page, or "" on the last page.
func (s *Service) Browse(ctx context.Context, viewer *identity.User, f ListFilter) ([]Summary, string, error) {
	after, err := f.start(SearchKey)
	if err != nil {
		return nil, "", err
	}
	rows, err := s.q.BrowseEntries(ctx, catalogdb.BrowseEntriesParams{
		Sharing: VisibleSharing(viewer), Region: f.region(), AfterNorm: after.Norm, AfterID: after.ID, Lim: pageSize + 1,
	})
	if err != nil {
		return nil, "", err
	}

	next := ""
	if len(rows) > pageSize {
		rows = rows[:pageSize]
		last := rows[len(rows)-1]
		next = nextCursor(last.HeadwordNorm, last.ID)
	}
	out := make([]Summary, len(rows))
	for i, r := range rows {
		out[i] = Summary{ID: r.ID, Headword: r.Headword, PartOfSpeech: r.PartOfSpeech, Summary: r.Summary}
	}
	return out, next, nil
}

// Search matches headwords and variants, tolerant of spelling differences (D3).
// Page is 1-based; deep pages are capped because ranked search is not a list to scroll.
func (s *Service) Search(ctx context.Context, viewer *identity.User, query string, page int) ([]Summary, bool, error) {
	key := SearchKey(query)
	if key == "" {
		return []Summary{}, false, nil
	}
	if page < 1 || page > maxSearchPages {
		return nil, false, apperr.Invalidf("invalid_page", "page must be between 1 and %d", maxSearchPages)
	}
	rows, err := s.q.SearchEntries(ctx, catalogdb.SearchEntriesParams{
		Sharing: VisibleSharing(viewer), Key: key, Prefix: key + "%",
		Lim: pageSize + 1, Off: int32((page - 1) * pageSize),
	})
	if err != nil {
		return nil, false, err
	}
	more := len(rows) > pageSize && page < maxSearchPages
	if len(rows) > pageSize {
		rows = rows[:pageSize]
	}
	out := make([]Summary, len(rows))
	for i, r := range rows {
		out[i] = Summary{ID: r.ID, Headword: r.Headword, PartOfSpeech: r.PartOfSpeech, Summary: r.Summary}
	}
	return out, more, nil
}

func nowUTC() time.Time { return time.Now().UTC() }

// ListFilter selects a page of an A–Z list: a cursor from the previous page,
// or a starting point (e.g. a letter), optionally within one region (F21).
type ListFilter struct {
	Cursor string
	From   string
	Region string
}

func (f ListFilter) start(key func(string) string) (browseCursor, error) {
	var after browseCursor
	if f.Cursor == "" {
		after.Norm = key(f.From)
		return after, nil
	}
	raw, err := base64.RawURLEncoding.DecodeString(f.Cursor)
	if err != nil || json.Unmarshal(raw, &after) != nil {
		return after, apperr.Invalidf("invalid_cursor", "cursor is not valid")
	}
	return after, nil
}

func (f ListFilter) region() *string {
	if f.Region == "" {
		return nil
	}
	return &f.Region
}

func nextCursor(norm string, id uuid.UUID) string {
	raw, _ := json.Marshal(browseCursor{Norm: norm, ID: id})
	return base64.RawURLEncoding.EncodeToString(raw)
}
