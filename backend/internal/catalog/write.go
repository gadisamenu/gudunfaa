package catalog

import (
	"context"
	"encoding/json"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hambaa/internal/catalog/catalogdb"
	"hambaa/internal/events"
	"hambaa/internal/identity"
	"hambaa/internal/platform/apperr"
	"hambaa/internal/platform/db"
)

// Write methods ending in Tx run inside the caller's transaction, so another
// module (e.g. review approval) can commit its own change and the catalog
// change together. Each one records history and publishes its event.

type ExampleInput struct {
	Text        string  `json:"text"`
	Translation *string `json:"translation"`
	RegionID    *string `json:"region_id"`
}

type SenseInput struct {
	Definition     string         `json:"definition"`
	DefinitionLang string         `json:"definition_lang"`
	RegionID       *string        `json:"region_id"`
	UsageNote      *string        `json:"usage_note"`
	Examples       []ExampleInput `json:"examples"`
}

type VariantInput struct {
	Form     string  `json:"form"`
	Kind     string  `json:"kind"`
	RegionID *string `json:"region_id"`
	Note     *string `json:"note"`
}

type EntryInput struct {
	Headword     string         `json:"headword"`
	PartOfSpeech *string        `json:"part_of_speech"`
	Sharing      Sharing        `json:"sharing"`
	Senses       []SenseInput   `json:"senses"`
	Variants     []VariantInput `json:"variants"`
	Note         string         `json:"note,omitempty"`
}

// Validate checks and normalises input in place.
func (s *Service) Validate(ctx context.Context, in *EntryInput) error {
	_, regions, err := s.Regions(ctx)
	if err != nil {
		return err
	}
	checkRegion := func(id *string) error {
		if id != nil && *id != "" {
			if _, ok := regions[*id]; !ok {
				return apperr.Invalidf("unknown_region", "unknown region %q", *id)
			}
		}
		return nil
	}
	in.Headword = strings.TrimSpace(in.Headword)
	if n := utf8.RuneCountInString(in.Headword); n < 1 || n > 100 {
		return apperr.Invalidf("invalid_headword", "headword must be 1 to 100 characters")
	}
	if SearchKey(in.Headword) == "" {
		return apperr.Invalidf("invalid_headword", "headword must contain letters")
	}
	if in.Sharing == "" {
		in.Sharing = SharingPublic
	}
	if !in.Sharing.Valid() {
		return apperr.Invalidf("invalid_sharing", "sharing must be public, community or restricted")
	}
	if len(in.Senses) == 0 || len(in.Senses) > 50 {
		return apperr.Invalidf("invalid_senses", "an entry needs 1 to 50 meanings")
	}
	if len(in.Variants) > 50 {
		return apperr.Invalidf("invalid_variants", "an entry can have at most 50 variants")
	}
	for _, sn := range in.Senses {
		if strings.TrimSpace(sn.Definition) == "" {
			return apperr.Invalidf("invalid_definition", "every meaning needs a definition")
		}
		if sn.DefinitionLang != "om" && sn.DefinitionLang != "en" {
			return apperr.Invalidf("invalid_definition_lang", "definition_lang must be om or en")
		}
		if err := checkRegion(sn.RegionID); err != nil {
			return err
		}
		if len(sn.Examples) > 20 {
			return apperr.Invalidf("invalid_examples", "a meaning can have at most 20 examples")
		}
		for _, x := range sn.Examples {
			if strings.TrimSpace(x.Text) == "" {
				return apperr.Invalidf("invalid_example", "examples cannot be empty")
			}
			if err := checkRegion(x.RegionID); err != nil {
				return err
			}
		}
	}
	for _, v := range in.Variants {
		if SearchKey(v.Form) == "" {
			return apperr.Invalidf("invalid_variant", "variant form must contain letters")
		}
		if !variantKinds[v.Kind] {
			return apperr.Invalidf("invalid_variant_kind", "variant kind must be regional, dialect, spelling or script")
		}
		if err := checkRegion(v.RegionID); err != nil {
			return err
		}
	}
	return nil
}

func emptyToNil(s *string) *string {
	if s == nil || strings.TrimSpace(*s) == "" {
		return nil
	}
	t := strings.TrimSpace(*s)
	return &t
}

func duplicateErr(existing uuid.UUID) error {
	return apperr.New(apperr.Conflict, "duplicate_entry", "an entry for this word already exists").With("existing_id", existing)
}

// checkHeadwordFree rejects a headword already used by another entry (one entry per word, D3).
func checkHeadwordFree(ctx context.Context, q *catalogdb.Queries, norm string, self uuid.UUID) error {
	existing, err := q.FindEntryIDByNorm(ctx, norm)
	if db.IsNoRows(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if existing != self {
		return duplicateErr(existing)
	}
	return nil
}

func insertChildren(ctx context.Context, q *catalogdb.Queries, entryID uuid.UUID, in EntryInput) error {
	for i, sn := range in.Senses {
		senseID, err := uuid.NewV7()
		if err != nil {
			return err
		}
		err = q.InsertSense(ctx, catalogdb.InsertSenseParams{
			ID: senseID, EntryID: entryID, Position: int32(i), Definition: strings.TrimSpace(sn.Definition),
			DefinitionLang: sn.DefinitionLang, RegionID: emptyToNil(sn.RegionID), UsageNote: emptyToNil(sn.UsageNote),
		})
		if err != nil {
			return err
		}
		for j, x := range sn.Examples {
			exID, err := uuid.NewV7()
			if err != nil {
				return err
			}
			err = q.InsertExample(ctx, catalogdb.InsertExampleParams{
				ID: exID, SenseID: senseID, Position: int32(j), Text: strings.TrimSpace(x.Text),
				Translation: emptyToNil(x.Translation), RegionID: emptyToNil(x.RegionID),
			})
			if err != nil {
				return err
			}
		}
	}
	for _, v := range in.Variants {
		vID, err := uuid.NewV7()
		if err != nil {
			return err
		}
		err = q.InsertVariant(ctx, catalogdb.InsertVariantParams{
			ID: vID, EntryID: entryID, Form: strings.TrimSpace(v.Form), FormNorm: Normalize(v.Form), SearchKey: SearchKey(v.Form),
			Kind: v.Kind, RegionID: emptyToNil(v.RegionID), Note: emptyToNil(v.Note),
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) publish(ctx context.Context, tx pgx.Tx, t events.Type, id uuid.UUID, data map[string]string) error {
	raw, _ := json.Marshal(data)
	return s.bus.Publish(ctx, tx, events.Event{Type: t, ItemType: ItemType, ItemID: id, Data: raw})
}

// CreateTx publishes a new entry. A duplicate headword is rejected with the
// existing id so a person decides what to do (N4).
func (s *Service) CreateTx(ctx context.Context, tx pgx.Tx, createdBy *uuid.UUID, in EntryInput, note string) (uuid.UUID, error) {
	if err := s.Validate(ctx, &in); err != nil {
		return uuid.Nil, err
	}
	q := s.q.WithTx(tx)
	norm := Normalize(in.Headword)
	if err := checkHeadwordFree(ctx, q, norm, uuid.Nil); err != nil {
		return uuid.Nil, err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return uuid.Nil, err
	}
	now := nowUTC()
	err = q.InsertEntry(ctx, catalogdb.InsertEntryParams{
		ID: id, Headword: in.Headword, HeadwordNorm: norm, SearchKey: SearchKey(in.Headword),
		PartOfSpeech: emptyToNil(in.PartOfSpeech), Sharing: string(in.Sharing), Status: "published",
		CreatedBy: createdBy, PublishedAt: &now,
	})
	if db.IsUniqueViolation(err) {
		return uuid.Nil, apperr.New(apperr.Conflict, "duplicate_entry", "an entry for this word already exists")
	}
	if err != nil {
		return uuid.Nil, err
	}
	if err := insertChildren(ctx, q, id, in); err != nil {
		return uuid.Nil, err
	}
	if err := s.archive.Record(ctx, tx, ItemType, id, 1, in, createdBy, note); err != nil {
		return uuid.Nil, err
	}
	return id, s.publish(ctx, tx, events.ItemPublished, id, map[string]string{"sharing": string(in.Sharing)})
}

// UpdateTx replaces an entry's content with a new version. baseVersion is the
// version the change was written against; if the entry moved on since, the
// change is refused so a reviewer can look again. Sharing is not changed here:
// that goes through the consent module.
func (s *Service) UpdateTx(ctx context.Context, tx pgx.Tx, id uuid.UUID, baseVersion int32, in EntryInput, changedBy *uuid.UUID, note string) error {
	q := s.q.WithTx(tx)
	cur, err := q.LockEntry(ctx, id)
	if db.IsNoRows(err) {
		return apperr.NotFoundf("entry not found")
	}
	if err != nil {
		return err
	}
	if cur.Status != "published" {
		return apperr.New(apperr.Conflict, "entry_unavailable", "this entry is hidden or removed")
	}
	if cur.Version != baseVersion {
		return apperr.New(apperr.Conflict, "entry_changed", "the entry changed after this suggestion was made").
			With("current_version", cur.Version)
	}
	in.Sharing = Sharing(cur.Sharing)
	if err := s.Validate(ctx, &in); err != nil {
		return err
	}
	norm := Normalize(in.Headword)
	if err := checkHeadwordFree(ctx, q, norm, id); err != nil {
		return err
	}

	err = q.UpdateEntryCore(ctx, catalogdb.UpdateEntryCoreParams{
		ID: id, Headword: in.Headword, HeadwordNorm: norm, SearchKey: SearchKey(in.Headword), PartOfSpeech: emptyToNil(in.PartOfSpeech),
	})
	if err != nil {
		return err
	}
	if err := q.DeleteSenses(ctx, id); err != nil {
		return err
	}
	if err := q.DeleteVariants(ctx, id); err != nil {
		return err
	}
	if err := insertChildren(ctx, q, id, in); err != nil {
		return err
	}
	if err := s.archive.Record(ctx, tx, ItemType, id, baseVersion+1, in, changedBy, note); err != nil {
		return err
	}
	return s.publish(ctx, tx, events.ItemChanged, id, map[string]string{"sharing": cur.Sharing})
}

type Duplicate struct {
	ID       uuid.UUID `json:"id"`
	Headword string    `json:"headword"`
	Score    float32   `json:"score"`
}

// likelyDuplicateScore is the trigram similarity above which two loose
// search keys are flagged for a reviewer (F12).
const likelyDuplicateScore = 0.5

// LikelyDuplicates finds entries whose headword or variants resemble headword.
func (s *Service) LikelyDuplicates(ctx context.Context, headword string) ([]Duplicate, error) {
	key := SearchKey(headword)
	if key == "" {
		return nil, nil
	}
	rows, err := s.q.FindLikelyDuplicates(ctx, key)
	if err != nil {
		return nil, err
	}
	var out []Duplicate
	for _, r := range rows {
		if r.Score >= likelyDuplicateScore {
			out = append(out, Duplicate{ID: r.ID, Headword: r.Headword, Score: r.Score})
		}
	}
	return out, nil
}

// Create publishes an entry directly. Only admins use it, to seed trusted
// word lists (P3.7); everything else goes through review.
func (s *Service) Create(ctx context.Context, actor *identity.User, in EntryInput) (Entry, error) {
	var actorID *uuid.UUID
	if actor != nil {
		actorID = &actor.ID
	}
	var id uuid.UUID
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		var err error
		id, err = s.CreateTx(ctx, tx, actorID, in, in.Note)
		return err
	})
	if err != nil {
		return Entry{}, err
	}
	return s.Get(ctx, actor, id)
}
