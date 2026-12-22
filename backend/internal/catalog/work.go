package catalog

import (
	"context"
	"math"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hambaa/internal/catalog/catalogdb"
	"hambaa/internal/events"
	"hambaa/internal/identity"
	"hambaa/internal/platform/apperr"
	"hambaa/internal/platform/db"
)

// Works are riddles (F5), folktales (F6) and the wider collections
// (F26–F31). They share one shape; each collection decides which fields it
// needs. Adding a collection is a new spec here plus the migration check.

const ItemWork = "work"

type collectionSpec struct {
	Slug      string // URL path segment
	Subtypes  []string
	TitleMax  int
	NeedsBody bool
	Answer    bool // riddles: the answer is required and shown only on request
	Unique    bool // the title is the work itself, so it exists once
}

var collections = map[string]collectionSpec{
	"riddle":   {Slug: "riddles", TitleMax: 500, Answer: true, Unique: true},
	"folktale": {Slug: "folktales", TitleMax: 200, NeedsBody: true, Subtypes: []string{"tale", "fable", "legend", "myth"}},
	"song":     {Slug: "songs", TitleMax: 200, NeedsBody: true, Subtypes: []string{"song", "poem", "speech", "blessing"}},
	"history":  {Slug: "history", TitleMax: 200, NeedsBody: true, Subtypes: []string{"event", "memory", "biography", "genealogy"}},
	"custom":   {Slug: "customs", TitleMax: 200, NeedsBody: true, Subtypes: []string{"celebration", "ceremony", "ritual", "custom"}},
	"art":      {Slug: "arts", TitleMax: 200, NeedsBody: true, Subtypes: []string{"music", "dance", "clothing", "craft", "visual_art"}},
	"food":     {Slug: "food", TitleMax: 200, NeedsBody: true, Subtypes: []string{"food", "farming", "herding", "practical"}},
	"place":    {Slug: "places", TitleMax: 200, NeedsBody: true, Subtypes: []string{"town", "landmark", "sacred_site", "gathering_place"}},
}

// CollectionSlugs maps each work collection to its URL path segment.
func CollectionSlugs() map[string]string {
	out := make(map[string]string, len(collections))
	for k, c := range collections {
		out[k] = c.Slug
	}
	return out
}

func ValidCollection(c string) bool { _, ok := collections[c]; return ok }

const (
	maxWorkBodyRunes  = 100_000
	maxWorkWords      = 30
	maxWorkTokenWords = 2000
)

type Location struct {
	Lat float64 `json:"lat"`
	Lon float64 `json:"lon"`
}

type WorkInput struct {
	Collection  string    `json:"collection"`
	Subtype     *string   `json:"subtype"`
	Title       string    `json:"title"`
	Summary     *string   `json:"summary"`
	Body        *string   `json:"body"`
	BodyLang    string    `json:"body_lang"`
	Translation *string   `json:"translation"`
	Answer      *string   `json:"answer"`
	Context     *string   `json:"context"`
	RegionID    *string   `json:"region_id"`
	Location    *Location `json:"location"`
	Words       []string  `json:"words"`
	Sharing     Sharing   `json:"sharing"`
	// Audio is set by the contributions module when the work comes with
	// recordings, so it may have no written text (F6). Never taken from input.
	Audio bool `json:"audio,omitempty"`
}

type Work struct {
	ID          uuid.UUID  `json:"id"`
	Collection  string     `json:"collection"`
	Subtype     *string    `json:"subtype,omitempty"`
	Title       string     `json:"title"`
	Summary     *string    `json:"summary,omitempty"`
	Body        *string    `json:"body,omitempty"`
	BodyLang    string     `json:"body_lang"`
	Translation *string    `json:"translation,omitempty"`
	Answer      *string    `json:"answer,omitempty"`
	Context     *string    `json:"context,omitempty"`
	Region      *Region    `json:"region,omitempty"`
	Location    *Location  `json:"location,omitempty"`
	Words       []string   `json:"words"`
	Links       []WordLink `json:"links"`
	Sharing     Sharing    `json:"sharing"`
	Status      string     `json:"status"`
	Version     int32      `json:"version"`
	PublishedAt *time.Time `json:"published_at,omitempty"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type WorkSummary struct {
	ID         uuid.UUID `json:"id"`
	Collection string    `json:"collection"`
	Subtype    *string   `json:"subtype,omitempty"`
	Title      string    `json:"title"`
	Summary    string    `json:"summary"`
	Region     *Region   `json:"region,omitempty"`
}

func trimOpt(p **string, max int, code, field string) error {
	if *p == nil {
		return nil
	}
	v := strings.TrimSpace(**p)
	if v == "" {
		*p = nil
		return nil
	}
	if utf8.RuneCountInString(v) > max {
		return apperr.Invalidf(code, "%s must be at most %d characters", field, max)
	}
	*p = &v
	return nil
}

// ValidateWork checks and normalises input in place.
func (s *Service) ValidateWork(ctx context.Context, in *WorkInput) error {
	spec, ok := collections[in.Collection]
	if !ok {
		return apperr.Invalidf("invalid_collection", "unknown collection %q", in.Collection)
	}
	_, regions, err := s.Regions(ctx)
	if err != nil {
		return err
	}
	in.Title = strings.Join(strings.Fields(in.Title), " ")
	if n := utf8.RuneCountInString(in.Title); n < 1 || n > spec.TitleMax {
		return apperr.Invalidf("invalid_title", "the title must be 1 to %d characters", spec.TitleMax)
	}
	if SearchKey(in.Title) == "" {
		return apperr.Invalidf("invalid_title", "the title must contain letters")
	}
	if in.Subtype != nil && *in.Subtype == "" {
		in.Subtype = nil
	}
	if in.Subtype != nil {
		known := false
		for _, st := range spec.Subtypes {
			known = known || st == *in.Subtype
		}
		if !known {
			return apperr.Invalidf("invalid_subtype", "unknown kind %q for %s", *in.Subtype, in.Collection)
		}
	}
	checks := []struct {
		p           **string
		max         int
		code, field string
	}{
		{&in.Summary, 500, "invalid_summary", "the summary"},
		{&in.Body, maxWorkBodyRunes, "invalid_body", "the text"},
		{&in.Translation, maxWorkBodyRunes, "invalid_translation", "the translation"},
		{&in.Answer, 500, "invalid_answer", "the answer"},
		{&in.Context, 2000, "invalid_context", "the context"},
	}
	for _, c := range checks {
		if err := trimOpt(c.p, c.max, c.code, c.field); err != nil {
			return err
		}
	}
	if spec.NeedsBody && in.Body == nil && !in.Audio {
		return apperr.Invalidf("invalid_body", "the text is required")
	}
	if spec.Answer && in.Answer == nil {
		return apperr.Invalidf("invalid_answer", "a riddle needs its answer")
	}
	if !spec.Answer {
		in.Answer = nil
	}
	if in.BodyLang == "" {
		in.BodyLang = "om"
	}
	if in.BodyLang != "om" && in.BodyLang != "en" {
		return apperr.Invalidf("invalid_body_lang", "body_lang must be om or en")
	}
	if in.RegionID != nil && *in.RegionID == "" {
		in.RegionID = nil
	}
	if in.RegionID != nil {
		if _, ok := regions[*in.RegionID]; !ok {
			return apperr.Invalidf("unknown_region", "unknown region %q", *in.RegionID)
		}
	}
	if l := in.Location; l != nil {
		if math.IsNaN(l.Lat) || math.IsNaN(l.Lon) || l.Lat < -90 || l.Lat > 90 || l.Lon < -180 || l.Lon > 180 {
			return apperr.Invalidf("invalid_location", "latitude must be -90 to 90 and longitude -180 to 180")
		}
	}
	if in.Sharing == "" {
		in.Sharing = SharingPublic
	}
	if !in.Sharing.Valid() {
		return apperr.Invalidf("invalid_sharing", "sharing must be public, community or restricted")
	}
	words, err := cleanWords(in.Words, maxWorkWords)
	if err != nil {
		return err
	}
	in.Words = words
	return nil
}

// cleanWords normalises the dictionary forms a contributor linked by hand.
func cleanWords(in []string, max int) ([]string, error) {
	var out []string
	seen := map[string]bool{}
	for _, w := range in {
		w = Normalize(w)
		if w == "" || seen[w] {
			continue
		}
		if utf8.RuneCountInString(w) > 100 || SearchKey(w) == "" {
			return nil, apperr.Invalidf("invalid_word", "each linked word must be 1 to 100 characters with letters")
		}
		seen[w] = true
		out = append(out, w)
	}
	if len(out) > max {
		return nil, apperr.Invalidf("invalid_words", "at most %d linked words", max)
	}
	return out, nil
}

// workWords are the distinct words of a work's text plus its explicit links.
// Long tales are capped so one story cannot flood the index.
func workWords(in WorkInput) []string {
	text := in.Title
	for _, p := range []*string{in.Answer, in.Body} {
		if p != nil {
			text += " " + *p
		}
	}
	seen := map[string]bool{}
	var out []string
	for _, w := range append(Tokens(text), in.Words...) {
		if !seen[w] && len(out) < maxWorkTokenWords {
			seen[w] = true
			out = append(out, w)
		}
	}
	return out
}

func duplicateRiddleErr(existing uuid.UUID) error {
	return apperr.New(apperr.Conflict, "duplicate_work", "this is already in the archive").With("existing_id", existing)
}

func checkWorkFree(ctx context.Context, q *catalogdb.Queries, collection, norm string, self uuid.UUID) error {
	if !collections[collection].Unique {
		return nil
	}
	existing, err := q.FindRiddleIDByNorm(ctx, norm)
	if db.IsNoRows(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if existing != self {
		return duplicateRiddleErr(existing)
	}
	return nil
}

func locParts(l *Location) (*float64, *float64) {
	if l == nil {
		return nil, nil
	}
	return &l.Lat, &l.Lon
}

// CreateWorkTx publishes a new work inside the caller's transaction.
func (s *Service) CreateWorkTx(ctx context.Context, tx pgx.Tx, createdBy *uuid.UUID, in WorkInput, note string) (uuid.UUID, error) {
	if err := s.ValidateWork(ctx, &in); err != nil {
		return uuid.Nil, err
	}
	q := s.q.WithTx(tx)
	norm := Normalize(in.Title)
	if err := checkWorkFree(ctx, q, in.Collection, norm, uuid.Nil); err != nil {
		return uuid.Nil, err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return uuid.Nil, err
	}
	now := nowUTC()
	lat, lon := locParts(in.Location)
	err = q.InsertWork(ctx, catalogdb.InsertWorkParams{
		ID: id, Collection: in.Collection, Subtype: in.Subtype, Title: in.Title, TitleNorm: norm, SearchKey: SearchKey(in.Title),
		Summary: in.Summary, Body: in.Body, BodyLang: in.BodyLang, Translation: in.Translation, Answer: in.Answer,
		Context: in.Context, RegionID: in.RegionID, Lat: lat, Lon: lon,
		Sharing: string(in.Sharing), Status: "published", CreatedBy: createdBy, PublishedAt: &now,
	})
	if db.IsUniqueViolation(err) {
		return uuid.Nil, apperr.New(apperr.Conflict, "duplicate_work", "this is already in the archive")
	}
	if err != nil {
		return uuid.Nil, err
	}
	if err := setItemWords(ctx, q, ItemWork, id, workWords(in)); err != nil {
		return uuid.Nil, err
	}
	if err := s.archive.Record(ctx, tx, ItemWork, id, 1, in, createdBy, note); err != nil {
		return uuid.Nil, err
	}
	return id, s.publishItem(ctx, tx, events.ItemPublished, ItemWork, id, map[string]string{"sharing": string(in.Sharing), "collection": in.Collection})
}

// UpdateWorkTx replaces a work with a new version written against baseVersion.
// A work stays in its collection.
func (s *Service) UpdateWorkTx(ctx context.Context, tx pgx.Tx, id uuid.UUID, baseVersion int32, in WorkInput, changedBy *uuid.UUID, note string) error {
	q := s.q.WithTx(tx)
	cur, err := q.LockWork(ctx, id)
	if db.IsNoRows(err) {
		return notFound(ItemWork)
	}
	if err != nil {
		return err
	}
	if cur.Status != "published" {
		return apperr.New(apperr.Conflict, "entry_unavailable", "this item is hidden or removed")
	}
	if cur.Version != baseVersion {
		return apperr.New(apperr.Conflict, "entry_changed", "the item changed after this suggestion was made").
			With("current_version", cur.Version)
	}
	in.Collection, in.Sharing = cur.Collection, Sharing(cur.Sharing)
	if err := s.ValidateWork(ctx, &in); err != nil {
		return err
	}
	norm := Normalize(in.Title)
	if err := checkWorkFree(ctx, q, in.Collection, norm, id); err != nil {
		return err
	}
	lat, lon := locParts(in.Location)
	err = q.UpdateWorkCore(ctx, catalogdb.UpdateWorkCoreParams{
		ID: id, Subtype: in.Subtype, Title: in.Title, TitleNorm: norm, SearchKey: SearchKey(in.Title),
		Summary: in.Summary, Body: in.Body, BodyLang: in.BodyLang, Translation: in.Translation, Answer: in.Answer,
		Context: in.Context, RegionID: in.RegionID, Lat: lat, Lon: lon,
	})
	if err != nil {
		return err
	}
	if err := setItemWords(ctx, q, ItemWork, id, workWords(in)); err != nil {
		return err
	}
	if err := s.archive.Record(ctx, tx, ItemWork, id, baseVersion+1, in, changedBy, note); err != nil {
		return err
	}
	return s.publishItem(ctx, tx, events.ItemChanged, ItemWork, id, map[string]string{"sharing": cur.Sharing, "collection": cur.Collection})
}

// GetWork returns a published work the viewer may see, with its word links.
func (s *Service) GetWork(ctx context.Context, viewer *identity.User, id uuid.UUID) (Work, error) {
	visible, err := s.q.IsWorkVisible(ctx, catalogdb.IsWorkVisibleParams{ID: id, Sharing: VisibleSharing(viewer)})
	if err != nil {
		return Work{}, err
	}
	if !visible {
		return Work{}, notFound(ItemWork)
	}
	return s.loadWork(ctx, viewer, id)
}

// GetWorkAny returns a work in any status, for reviewers and other modules.
func (s *Service) GetWorkAny(ctx context.Context, viewer *identity.User, id uuid.UUID) (Work, error) {
	return s.loadWork(ctx, viewer, id)
}

func (s *Service) loadWork(ctx context.Context, viewer *identity.User, id uuid.UUID) (Work, error) {
	row, err := s.q.GetWorkAny(ctx, id)
	if err != nil {
		return Work{}, notFoundIfNoRows(ItemWork, err)
	}
	_, regions, err := s.Regions(ctx)
	if err != nil {
		return Work{}, err
	}
	links, err := s.links(ctx, viewer, ItemWork, id)
	if err != nil {
		return Work{}, err
	}
	var loc *Location
	if row.Lat != nil && row.Lon != nil {
		loc = &Location{Lat: *row.Lat, Lon: *row.Lon}
	}
	return Work{
		ID: row.ID, Collection: row.Collection, Subtype: row.Subtype, Title: row.Title, Summary: row.Summary,
		Body: row.Body, BodyLang: row.BodyLang, Translation: row.Translation, Answer: row.Answer, Context: row.Context,
		Region: regionRef(regions, row.RegionID), Location: loc, Words: []string{}, Links: links,
		Sharing: Sharing(row.Sharing), Status: row.Status, Version: row.Version, PublishedAt: row.PublishedAt, UpdatedAt: row.UpdatedAt,
	}, nil
}

func (s *Service) workSummaries(ctx context.Context, n int, at func(int) (uuid.UUID, string, *string, string, string, *string)) ([]WorkSummary, error) {
	_, regions, err := s.Regions(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]WorkSummary, n)
	for i := range out {
		id, coll, sub, title, sum, region := at(i)
		out[i] = WorkSummary{ID: id, Collection: coll, Subtype: sub, Title: title, Summary: sum, Region: regionRef(regions, region)}
	}
	return out, nil
}

// BrowseWorks lists one collection alphabetically with keyset pagination (S5).
func (s *Service) BrowseWorks(ctx context.Context, viewer *identity.User, collection string, f ListFilter) ([]WorkSummary, string, error) {
	if !ValidCollection(collection) {
		return nil, "", apperr.Invalidf("invalid_collection", "unknown collection %q", collection)
	}
	after, err := f.start(Normalize)
	if err != nil {
		return nil, "", err
	}
	rows, err := s.q.BrowseWorks(ctx, catalogdb.BrowseWorksParams{
		Collection: collection, Sharing: VisibleSharing(viewer), Region: f.region(),
		AfterNorm: after.Norm, AfterID: after.ID, Lim: pageSize + 1,
	})
	if err != nil {
		return nil, "", err
	}
	next := ""
	if len(rows) > pageSize {
		rows = rows[:pageSize]
		last := rows[len(rows)-1]
		next = nextCursor(last.TitleNorm, last.ID)
	}
	out, err := s.workSummaries(ctx, len(rows), func(i int) (uuid.UUID, string, *string, string, string, *string) {
		r := rows[i]
		return r.ID, r.Collection, r.Subtype, r.Title, r.Summary, r.RegionID
	})
	return out, next, err
}

// SearchWorks finds works by title, in one collection or all of them.
func (s *Service) SearchWorks(ctx context.Context, viewer *identity.User, collection, query string, page int) ([]WorkSummary, bool, error) {
	key := SearchKey(query)
	if key == "" {
		return []WorkSummary{}, false, nil
	}
	if page < 1 || page > maxSearchPages {
		return nil, false, apperr.Invalidf("invalid_page", "page must be between 1 and %d", maxSearchPages)
	}
	var coll *string
	if collection != "" {
		if !ValidCollection(collection) {
			return nil, false, apperr.Invalidf("invalid_collection", "unknown collection %q", collection)
		}
		coll = &collection
	}
	rows, err := s.q.SearchWorks(ctx, catalogdb.SearchWorksParams{
		Collection: coll, Sharing: VisibleSharing(viewer), Pattern: "%" + key + "%", Key: key,
		Lim: pageSize + 1, Off: int32((page - 1) * pageSize),
	})
	if err != nil {
		return nil, false, err
	}
	more := len(rows) > pageSize && page < maxSearchPages
	if len(rows) > pageSize {
		rows = rows[:pageSize]
	}
	out, err := s.workSummaries(ctx, len(rows), func(i int) (uuid.UUID, string, *string, string, string, *string) {
		r := rows[i]
		return r.ID, r.Collection, r.Subtype, r.Title, r.Summary, r.RegionID
	})
	return out, more, err
}

// WorksUsing lists works that use an entry's word (F7).
func (s *Service) WorksUsing(ctx context.Context, viewer *identity.User, entryID uuid.UUID) ([]WorkSummary, error) {
	rows, err := s.q.WorksUsingEntry(ctx, catalogdb.WorksUsingEntryParams{Sharing: VisibleSharing(viewer), EntryID: entryID})
	if err != nil {
		return nil, err
	}
	return s.workSummaries(ctx, len(rows), func(i int) (uuid.UUID, string, *string, string, string, *string) {
		r := rows[i]
		return r.ID, r.Collection, r.Subtype, r.Title, r.Summary, r.RegionID
	})
}

// LikelyWorkDuplicates finds works in the same collection with a similar title (F12).
func (s *Service) LikelyWorkDuplicates(ctx context.Context, collection, title string) ([]Duplicate, error) {
	key := SearchKey(title)
	if key == "" {
		return nil, nil
	}
	rows, err := s.q.FindLikelyWorkDuplicates(ctx, catalogdb.FindLikelyWorkDuplicatesParams{Collection: collection, Key: key})
	if err != nil {
		return nil, err
	}
	var out []Duplicate
	for _, r := range rows {
		if r.Score >= likelyDuplicateScore {
			out = append(out, Duplicate{ID: r.ID, Headword: r.Title, Score: r.Score})
		}
	}
	return out, nil
}

type MapPoint struct {
	ID         uuid.UUID `json:"id"`
	Collection string    `json:"collection"`
	Title      string    `json:"title"`
	Location   Location  `json:"location"`
	Region     *Region   `json:"region,omitempty"`
}

// MappedWorks lists works with a location for the places map (F31).
func (s *Service) MappedWorks(ctx context.Context, viewer *identity.User) ([]MapPoint, error) {
	rows, err := s.q.ListMappedWorks(ctx, VisibleSharing(viewer))
	if err != nil {
		return nil, err
	}
	_, regions, err := s.Regions(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]MapPoint, len(rows))
	for i, r := range rows {
		out[i] = MapPoint{ID: r.ID, Collection: r.Collection, Title: r.Title, Location: Location{Lat: r.Lat, Lon: r.Lon}, Region: regionRef(regions, r.RegionID)}
	}
	return out, nil
}
