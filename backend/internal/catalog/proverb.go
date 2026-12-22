package catalog

import (
	"context"
	"encoding/json"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hambaa/internal/catalog/catalogdb"
	"hambaa/internal/events"
	"hambaa/internal/identity"
	"hambaa/internal/platform/apperr"
	"hambaa/internal/platform/db"
)

// Proverbs and sayings (F4). Each written proverb exists once (like a headword, D3).

const ItemProverb = "proverb"

type ProverbInput struct {
	Text        string  `json:"text"`
	Meaning     string  `json:"meaning"`
	MeaningLang string  `json:"meaning_lang"`
	Literal     *string `json:"literal"`
	Usage       *string `json:"usage"`
	RegionID    *string `json:"region_id"`
	// Words are dictionary forms of words in the proverb that its own
	// spelling would not match, e.g. "mana" for "manni".
	Words   []string `json:"words"`
	Sharing Sharing  `json:"sharing"`
}

// WordLink ties a word of a proverb to a dictionary entry (F4, F7).
type WordLink struct {
	Word     string    `json:"word"`
	EntryID  uuid.UUID `json:"entry_id"`
	Headword string    `json:"headword"`
}

type Proverb struct {
	ID          uuid.UUID  `json:"id"`
	Text        string     `json:"text"`
	Meaning     string     `json:"meaning"`
	MeaningLang string     `json:"meaning_lang"`
	Literal     *string    `json:"literal,omitempty"`
	Usage       *string    `json:"usage,omitempty"`
	Region      *Region    `json:"region,omitempty"`
	Words       []string   `json:"words"`
	Links       []WordLink `json:"links"`
	Sharing     Sharing    `json:"sharing"`
	Status      string     `json:"status"`
	Version     int32      `json:"version"`
	PublishedAt *time.Time `json:"published_at,omitempty"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

type ProverbSummary struct {
	ID      uuid.UUID `json:"id"`
	Text    string    `json:"text"`
	Meaning string    `json:"meaning"`
}

const (
	maxProverbRunes = 300
	maxProverbWords = 20
)

// ValidateProverb checks and normalises input in place.
func (s *Service) ValidateProverb(ctx context.Context, in *ProverbInput) error {
	_, regions, err := s.Regions(ctx)
	if err != nil {
		return err
	}
	in.Text = strings.Join(strings.Fields(in.Text), " ")
	if n := utf8.RuneCountInString(in.Text); n < 1 || n > maxProverbRunes {
		return apperr.Invalidf("invalid_text", "a proverb must be 1 to %d characters", maxProverbRunes)
	}
	if SearchKey(in.Text) == "" {
		return apperr.Invalidf("invalid_text", "a proverb must contain letters")
	}
	in.Meaning = strings.TrimSpace(in.Meaning)
	if n := utf8.RuneCountInString(in.Meaning); n < 1 || n > 2000 {
		return apperr.Invalidf("invalid_meaning", "the meaning must be 1 to 2000 characters")
	}
	if in.MeaningLang == "" {
		in.MeaningLang = "om"
	}
	if in.MeaningLang != "om" && in.MeaningLang != "en" {
		return apperr.Invalidf("invalid_meaning_lang", "meaning_lang must be om or en")
	}
	if in.Literal != nil && utf8.RuneCountInString(*in.Literal) > 500 {
		return apperr.Invalidf("invalid_literal", "the literal translation must be at most 500 characters")
	}
	if in.Usage != nil && utf8.RuneCountInString(*in.Usage) > 2000 {
		return apperr.Invalidf("invalid_usage", "the usage note must be at most 2000 characters")
	}
	if in.RegionID != nil && *in.RegionID != "" {
		if _, ok := regions[*in.RegionID]; !ok {
			return apperr.Invalidf("unknown_region", "unknown region %q", *in.RegionID)
		}
	}
	if in.Sharing == "" {
		in.Sharing = SharingPublic
	}
	if !in.Sharing.Valid() {
		return apperr.Invalidf("invalid_sharing", "sharing must be public, community or restricted")
	}
	var words []string
	seen := map[string]bool{}
	for _, w := range in.Words {
		w = Normalize(w)
		if w == "" || seen[w] {
			continue
		}
		if utf8.RuneCountInString(w) > 100 || SearchKey(w) == "" {
			return apperr.Invalidf("invalid_word", "each linked word must be 1 to 100 characters with letters")
		}
		seen[w] = true
		words = append(words, w)
	}
	if len(words) > maxProverbWords {
		return apperr.Invalidf("invalid_words", "at most %d linked words", maxProverbWords)
	}
	in.Words = words
	return nil
}

// Tokens splits text into normalised words. The apostrophe stays: it is a
// letter in Qubee (the hudhaa).
func Tokens(text string) []string {
	norm := Normalize(text)
	fields := strings.FieldsFunc(norm, func(r rune) bool {
		return !(unicode.IsLetter(r) || unicode.IsDigit(r) || r == '\'' || unicode.Is(unicode.Mn, r))
	})
	out := make([]string, 0, len(fields))
	for _, f := range fields {
		if f = strings.Trim(f, "'"); utf8.RuneCountInString(f) >= 2 {
			out = append(out, f)
		}
	}
	return out
}

// setItemWords replaces the words an item links to the dictionary by (F7).
func setItemWords(ctx context.Context, q *catalogdb.Queries, itemType string, id uuid.UUID, words []string) error {
	if err := q.DeleteItemWords(ctx, catalogdb.DeleteItemWordsParams{ItemType: itemType, ItemID: id}); err != nil {
		return err
	}
	for i, w := range words {
		if err := q.InsertItemWord(ctx, catalogdb.InsertItemWordParams{ItemType: itemType, ItemID: id, WordNorm: w, Position: int32(i)}); err != nil {
			return err
		}
	}
	return nil
}

func duplicateProverbErr(existing uuid.UUID) error {
	return apperr.New(apperr.Conflict, "duplicate_proverb", "this proverb is already in the archive").With("existing_id", existing)
}

func checkProverbFree(ctx context.Context, q *catalogdb.Queries, norm string, self uuid.UUID) error {
	existing, err := q.FindProverbIDByNorm(ctx, norm)
	if db.IsNoRows(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if existing != self {
		return duplicateProverbErr(existing)
	}
	return nil
}

func (s *Service) publishItem(ctx context.Context, tx pgx.Tx, t events.Type, itemType string, id uuid.UUID, data map[string]string) error {
	raw, _ := json.Marshal(data)
	return s.bus.Publish(ctx, tx, events.Event{Type: t, ItemType: itemType, ItemID: id, Data: raw})
}

// CreateProverbTx publishes a new proverb inside the caller's transaction.
func (s *Service) CreateProverbTx(ctx context.Context, tx pgx.Tx, createdBy *uuid.UUID, in ProverbInput, note string) (uuid.UUID, error) {
	if err := s.ValidateProverb(ctx, &in); err != nil {
		return uuid.Nil, err
	}
	q := s.q.WithTx(tx)
	norm := Normalize(in.Text)
	if err := checkProverbFree(ctx, q, norm, uuid.Nil); err != nil {
		return uuid.Nil, err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return uuid.Nil, err
	}
	now := nowUTC()
	err = q.InsertProverb(ctx, catalogdb.InsertProverbParams{
		ID: id, Text: in.Text, TextNorm: norm, SearchKey: SearchKey(in.Text), Meaning: in.Meaning, MeaningLang: in.MeaningLang,
		Literal: emptyToNil(in.Literal), Usage: emptyToNil(in.Usage), RegionID: emptyToNil(in.RegionID),
		Sharing: string(in.Sharing), Status: "published", CreatedBy: createdBy, PublishedAt: &now,
	})
	if db.IsUniqueViolation(err) {
		return uuid.Nil, apperr.New(apperr.Conflict, "duplicate_proverb", "this proverb is already in the archive")
	}
	if err != nil {
		return uuid.Nil, err
	}
	if err := setItemWords(ctx, q, ItemProverb, id, append(Tokens(in.Text), in.Words...)); err != nil {
		return uuid.Nil, err
	}
	if err := s.archive.Record(ctx, tx, ItemProverb, id, 1, in, createdBy, note); err != nil {
		return uuid.Nil, err
	}
	return id, s.publishItem(ctx, tx, events.ItemPublished, ItemProverb, id, map[string]string{"sharing": string(in.Sharing)})
}

// UpdateProverbTx replaces a proverb with a new version written against baseVersion.
func (s *Service) UpdateProverbTx(ctx context.Context, tx pgx.Tx, id uuid.UUID, baseVersion int32, in ProverbInput, changedBy *uuid.UUID, note string) error {
	q := s.q.WithTx(tx)
	cur, err := q.LockProverb(ctx, id)
	if db.IsNoRows(err) {
		return apperr.NotFoundf("proverb not found")
	}
	if err != nil {
		return err
	}
	if cur.Status != "published" {
		return apperr.New(apperr.Conflict, "entry_unavailable", "this proverb is hidden or removed")
	}
	if cur.Version != baseVersion {
		return apperr.New(apperr.Conflict, "entry_changed", "the proverb changed after this suggestion was made").
			With("current_version", cur.Version)
	}
	in.Sharing = Sharing(cur.Sharing)
	if err := s.ValidateProverb(ctx, &in); err != nil {
		return err
	}
	norm := Normalize(in.Text)
	if err := checkProverbFree(ctx, q, norm, id); err != nil {
		return err
	}
	err = q.UpdateProverbCore(ctx, catalogdb.UpdateProverbCoreParams{
		ID: id, Text: in.Text, TextNorm: norm, SearchKey: SearchKey(in.Text), Meaning: in.Meaning, MeaningLang: in.MeaningLang,
		Literal: emptyToNil(in.Literal), Usage: emptyToNil(in.Usage), RegionID: emptyToNil(in.RegionID),
	})
	if err != nil {
		return err
	}
	if err := setItemWords(ctx, q, ItemProverb, id, append(Tokens(in.Text), in.Words...)); err != nil {
		return err
	}
	if err := s.archive.Record(ctx, tx, ItemProverb, id, baseVersion+1, in, changedBy, note); err != nil {
		return err
	}
	return s.publishItem(ctx, tx, events.ItemChanged, ItemProverb, id, map[string]string{"sharing": cur.Sharing})
}

// GetProverb returns a published proverb the viewer may see, with its word links.
func (s *Service) GetProverb(ctx context.Context, viewer *identity.User, id uuid.UUID) (Proverb, error) {
	visible, err := s.q.IsProverbVisible(ctx, catalogdb.IsProverbVisibleParams{ID: id, Sharing: VisibleSharing(viewer)})
	if err != nil {
		return Proverb{}, err
	}
	if !visible {
		return Proverb{}, apperr.NotFoundf("proverb not found")
	}
	return s.loadProverb(ctx, viewer, id)
}

// GetProverbAny returns a proverb in any status, for reviewers and other modules.
// Links use the reviewer's view of the dictionary.
func (s *Service) GetProverbAny(ctx context.Context, viewer *identity.User, id uuid.UUID) (Proverb, error) {
	return s.loadProverb(ctx, viewer, id)
}

func (s *Service) loadProverb(ctx context.Context, viewer *identity.User, id uuid.UUID) (Proverb, error) {
	row, err := s.q.GetProverbAny(ctx, id)
	if db.IsNoRows(err) {
		return Proverb{}, apperr.NotFoundf("proverb not found")
	}
	if err != nil {
		return Proverb{}, err
	}
	_, regions, err := s.Regions(ctx)
	if err != nil {
		return Proverb{}, err
	}
	words, err := s.q.ListProverbWords(ctx, id)
	if err != nil {
		return Proverb{}, err
	}
	// Words that are not in the text itself are the contributor's explicit links.
	inText := map[string]bool{}
	for _, t := range Tokens(row.Text) {
		inText[t] = true
	}
	explicit := []string{}
	for _, w := range words {
		if !inText[w] {
			explicit = append(explicit, w)
		}
	}
	links, err := s.links(ctx, viewer, ItemProverb, id)
	if err != nil {
		return Proverb{}, err
	}
	return Proverb{
		ID: row.ID, Text: row.Text, Meaning: row.Meaning, MeaningLang: row.MeaningLang, Literal: row.Literal, Usage: row.Usage,
		Region: regionRef(regions, row.RegionID), Words: explicit, Links: links, Sharing: Sharing(row.Sharing),
		Status: row.Status, Version: row.Version, PublishedAt: row.PublishedAt, UpdatedAt: row.UpdatedAt,
	}, nil
}

func (s *Service) links(ctx context.Context, viewer *identity.User, itemType string, id uuid.UUID) ([]WordLink, error) {
	rows, err := s.q.ListItemLinks(ctx, catalogdb.ListItemLinksParams{ItemType: itemType, ItemID: id, Sharing: VisibleSharing(viewer)})
	if err != nil {
		return nil, err
	}
	out := make([]WordLink, len(rows))
	for i, r := range rows {
		out[i] = WordLink{Word: r.WordNorm, EntryID: r.ID, Headword: r.Headword}
	}
	return out, nil
}

// BrowseProverbs lists proverbs alphabetically with keyset pagination (S5).
func (s *Service) BrowseProverbs(ctx context.Context, viewer *identity.User, f ListFilter) ([]ProverbSummary, string, error) {
	after, err := f.start(Normalize)
	if err != nil {
		return nil, "", err
	}
	rows, err := s.q.BrowseProverbs(ctx, catalogdb.BrowseProverbsParams{
		Sharing: VisibleSharing(viewer), Region: f.region(), AfterNorm: after.Norm, AfterID: after.ID, Lim: pageSize + 1,
	})
	if err != nil {
		return nil, "", err
	}
	next := ""
	if len(rows) > pageSize {
		rows = rows[:pageSize]
		last := rows[len(rows)-1]
		next = nextCursor(last.TextNorm, last.ID)
	}
	out := make([]ProverbSummary, len(rows))
	for i, r := range rows {
		out[i] = ProverbSummary{ID: r.ID, Text: r.Text, Meaning: r.Meaning}
	}
	return out, next, nil
}

// SearchProverbs finds a word or phrase anywhere in a proverb, tolerant of spelling (D3).
func (s *Service) SearchProverbs(ctx context.Context, viewer *identity.User, query string, page int) ([]ProverbSummary, bool, error) {
	key := SearchKey(query)
	if key == "" {
		return []ProverbSummary{}, false, nil
	}
	if page < 1 || page > maxSearchPages {
		return nil, false, apperr.Invalidf("invalid_page", "page must be between 1 and %d", maxSearchPages)
	}
	rows, err := s.q.SearchProverbs(ctx, catalogdb.SearchProverbsParams{
		Sharing: VisibleSharing(viewer), Pattern: "%" + key + "%", Key: key,
		Lim: pageSize + 1, Off: int32((page - 1) * pageSize),
	})
	if err != nil {
		return nil, false, err
	}
	more := len(rows) > pageSize && page < maxSearchPages
	if len(rows) > pageSize {
		rows = rows[:pageSize]
	}
	out := make([]ProverbSummary, len(rows))
	for i, r := range rows {
		out[i] = ProverbSummary{ID: r.ID, Text: r.Text, Meaning: r.Meaning}
	}
	return out, more, nil
}

// ProverbsUsing lists proverbs that use an entry's word (F7).
func (s *Service) ProverbsUsing(ctx context.Context, viewer *identity.User, entryID uuid.UUID) ([]ProverbSummary, error) {
	rows, err := s.q.ProverbsUsingEntry(ctx, catalogdb.ProverbsUsingEntryParams{Sharing: VisibleSharing(viewer), EntryID: entryID})
	if err != nil {
		return nil, err
	}
	out := make([]ProverbSummary, len(rows))
	for i, r := range rows {
		out[i] = ProverbSummary{ID: r.ID, Text: r.Text, Meaning: r.Meaning}
	}
	return out, nil
}

// LikelyProverbDuplicates finds proverbs that read almost the same (F12).
func (s *Service) LikelyProverbDuplicates(ctx context.Context, text string) ([]Duplicate, error) {
	key := SearchKey(text)
	if key == "" {
		return nil, nil
	}
	rows, err := s.q.FindLikelyProverbDuplicates(ctx, key)
	if err != nil {
		return nil, err
	}
	var out []Duplicate
	for _, r := range rows {
		if r.Score >= likelyDuplicateScore {
			out = append(out, Duplicate{ID: r.ID, Headword: r.Text, Score: r.Score})
		}
	}
	return out, nil
}
