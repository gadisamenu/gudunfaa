// Package contributions owns submissions and their review (module M3,
// features F9, F10, F11, F12, F13; decision D6). Nothing a contributor
// sends reaches the catalog until a reviewer approves it (N6).
package contributions

import (
	"context"
	"encoding/json"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"hambaa/internal/audit"
	"hambaa/internal/catalog"
	"hambaa/internal/consent"
	"hambaa/internal/contributions/contributionsdb"
	"hambaa/internal/events"
	"hambaa/internal/identity"
	"hambaa/internal/media"
	"hambaa/internal/platform/apperr"
	"hambaa/internal/platform/cursor"
	"hambaa/internal/platform/db"
)

const (
	KindNewEntry      = "new_entry"
	KindChangeEntry   = "change_entry"
	KindNewProverb    = "new_proverb"
	KindChangeProverb = "change_proverb"
	KindNewWork       = "new_work"
	KindChangeWork    = "change_work"
)

var kindItem = map[string]string{
	KindNewEntry: catalog.ItemType, KindChangeEntry: catalog.ItemType,
	KindNewProverb: catalog.ItemProverb, KindChangeProverb: catalog.ItemProverb,
	KindNewWork: catalog.ItemWork, KindChangeWork: catalog.ItemWork,
}

// itemTypeOf maps a submission kind to the catalog item it creates or changes.
func itemTypeOf(kind string) string { return kindItem[kind] }

func isNew(kind string) bool { return strings.HasPrefix(kind, "new_") }

// SubmitInput carries exactly one of Entry, Proverb or Work, matching Kind.
type SubmitInput struct {
	Kind        string                `json:"kind"`
	TargetID    *uuid.UUID            `json:"target_id"`
	Entry       *catalog.EntryInput   `json:"entry"`
	Proverb     *catalog.ProverbInput `json:"proverb"`
	Work        *catalog.WorkInput    `json:"work"`
	Media       []uuid.UUID           `json:"media"`
	Attribution consent.Attribution   `json:"attribution"`
	Licence     string                `json:"licence"`
	Holder      *consent.Holder       `json:"holder"`
	Note        string                `json:"note"`
}

type Submission struct {
	ID            uuid.UUID             `json:"id"`
	Kind          string                `json:"kind"`
	TargetID      *uuid.UUID            `json:"target_id,omitempty"`
	BaseVersion   *int32                `json:"base_version,omitempty"`
	ItemType      string                `json:"item_type"`
	Title         string                `json:"title"`
	Entry         *catalog.EntryInput   `json:"entry,omitempty"`
	Proverb       *catalog.ProverbInput `json:"proverb,omitempty"`
	Work          *catalog.WorkInput    `json:"work,omitempty"`
	Media         []uuid.UUID           `json:"media"`
	Status        string                `json:"status"`
	Attribution   consent.Attribution   `json:"attribution"`
	Licence       string                `json:"licence"`
	Holder        *consent.Holder       `json:"holder,omitempty"`
	Note          *string               `json:"note,omitempty"`
	DuplicateOf   *uuid.UUID            `json:"duplicate_of,omitempty"`
	SubmittedBy   uuid.UUID             `json:"submitted_by"`
	SubmitterName string                `json:"submitter_name"`
	ReviewNote    *string               `json:"review_note,omitempty"`
	ReviewedAt    *time.Time            `json:"reviewed_at,omitempty"`
	ResultID      *uuid.UUID            `json:"result_id,omitempty"`
	CreatedAt     time.Time             `json:"created_at"`
	UpdatedAt     time.Time             `json:"updated_at"`

	// Reviewer view only.
	Duplicates     []catalog.Duplicate `json:"duplicates,omitempty"`
	Current        *catalog.Entry      `json:"current,omitempty"`
	CurrentProverb *catalog.Proverb    `json:"current_proverb,omitempty"`
	CurrentWork    *catalog.Work       `json:"current_work,omitempty"`
}

func toSubmission(r contributionsdb.ContributionsSubmission) Submission {
	s := Submission{
		ID: r.ID, Kind: r.Kind, TargetID: r.TargetID, BaseVersion: r.BaseVersion, Status: r.Status,
		Attribution: consent.Attribution{Mode: r.AttributionMode, Name: r.AttributionName},
		Licence:     r.Licence, Note: r.Note, DuplicateOf: r.DuplicateOf, SubmittedBy: r.SubmittedBy,
		SubmitterName: r.SubmitterName, ReviewNote: r.ReviewNote, ReviewedAt: r.ReviewedAt,
		ResultID: r.ResultID, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt,
		ItemType: itemTypeOf(r.Kind), Title: r.Title, Media: r.Media,
	}
	if s.Media == nil {
		s.Media = []uuid.UUID{}
	}
	switch s.ItemType {
	case catalog.ItemProverb:
		s.Proverb = &catalog.ProverbInput{}
		_ = json.Unmarshal(r.Payload, s.Proverb)
		s.Proverb.Sharing = catalog.Sharing(r.Sharing)
	case catalog.ItemWork:
		s.Work = &catalog.WorkInput{}
		_ = json.Unmarshal(r.Payload, s.Work)
		s.Work.Sharing = catalog.Sharing(r.Sharing)
	default:
		s.Entry = &catalog.EntryInput{}
		_ = json.Unmarshal(r.Payload, s.Entry)
		s.Entry.Sharing = catalog.Sharing(r.Sharing)
	}
	if len(r.Holder) > 0 {
		var h consent.Holder
		if json.Unmarshal(r.Holder, &h) == nil {
			s.Holder = &h
		}
	}
	return s
}

type Service struct {
	pool    *pgxpool.Pool
	q       *contributionsdb.Queries
	catalog *catalog.Service
	consent *consent.Service
	audit   *audit.Service
	media   *media.Service
}

func NewService(pool *pgxpool.Pool, cat *catalog.Service, cons *consent.Service, aud *audit.Service, med *media.Service) *Service {
	return &Service{pool: pool, q: contributionsdb.New(pool), catalog: cat, consent: cons, audit: aud, media: med}
}

// MediaInReview lists which uploads pending contributions still name, so
// the media module keeps them.
func (s *Service) MediaInReview(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]bool, error) {
	rows, err := s.q.MediaInReview(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make(map[uuid.UUID]bool, len(rows))
	for _, id := range rows {
		out[id] = true
	}
	return out, nil
}

// prepared is a validated submission ready to store.
type prepared struct {
	payload     []byte
	holder      []byte
	sharing     string
	attrName    *string
	note        *string
	duplicateOf *uuid.UUID
	baseVersion *int32
	title       string
}

func (s *Service) prepare(ctx context.Context, user *identity.User, in *SubmitInput) (prepared, error) {
	var p prepared
	if err := in.Attribution.Validate(); err != nil {
		return p, err
	}
	if in.Licence == "" {
		in.Licence = consent.LicenceCC
	}
	if !consent.ValidLicence(in.Licence) {
		return p, apperr.Invalidf("invalid_licence", "licence must be cc-by-nc-sa-4.0 or all-rights-reserved")
	}
	if in.Holder != nil {
		if err := in.Holder.Validate(); err != nil {
			return p, err
		}
		raw, err := json.Marshal(in.Holder)
		if err != nil {
			return p, err
		}
		p.holder = raw
	}
	if n := utf8.RuneCountInString(in.Note); n > 2000 {
		return p, apperr.Invalidf("invalid_note", "note must be at most 2000 characters")
	}
	if note := strings.TrimSpace(in.Note); note != "" {
		p.note = &note
	}

	itemType, ok := kindItem[in.Kind]
	if !ok {
		return p, apperr.Invalidf("invalid_kind", "kind must be new_entry, change_entry, new_proverb, change_proverb, new_work or change_work")
	}
	// Keep only the payload that matches the kind.
	switch itemType {
	case catalog.ItemProverb:
		in.Entry, in.Work = nil, nil
		if in.Proverb == nil {
			return p, apperr.Invalidf("proverb_required", "this kind of contribution needs a proverb")
		}
	case catalog.ItemWork:
		in.Entry, in.Proverb = nil, nil
		if in.Work == nil {
			return p, apperr.Invalidf("work_required", "this kind of contribution needs a work")
		}
	default:
		in.Proverb, in.Work = nil, nil
		if in.Entry == nil {
			return p, apperr.Invalidf("entry_required", "this kind of contribution needs an entry")
		}
	}

	if isNew(in.Kind) {
		in.TargetID = nil
	} else {
		if in.TargetID == nil {
			return p, apperr.Invalidf("target_required", "a correction needs target_id")
		}
		current, err := s.catalog.Info(ctx, itemType, *in.TargetID)
		if err != nil {
			return p, err
		}
		visible, err := s.catalog.IsVisible(ctx, user, itemType, current.ID)
		if err != nil {
			return p, err
		}
		if !visible {
			return p, apperr.NotFoundf("not found")
		}
		switch {
		case in.Entry != nil:
			in.Entry.Sharing = current.Sharing
		case in.Proverb != nil:
			in.Proverb.Sharing = current.Sharing
		default:
			in.Work.Sharing, in.Work.Collection = current.Sharing, current.Collection
		}
		p.baseVersion = &current.Version
	}
	if in.Media == nil {
		in.Media = []uuid.UUID{}
	}
	if err := s.media.CheckUsable(ctx, user, in.Media); err != nil {
		return p, err
	}
	if in.Work != nil {
		in.Work.Audio = len(in.Media) > 0
		if !in.Work.Audio && in.TargetID != nil {
			has, err := s.media.HasMedia(ctx, catalog.ItemWork, *in.TargetID)
			if err != nil {
				return p, err
			}
			in.Work.Audio = has
		}
	}

	var payload any
	collection := ""
	switch {
	case in.Entry != nil:
		if err := s.catalog.Validate(ctx, in.Entry); err != nil {
			return p, err
		}
		p.title, p.sharing, payload = in.Entry.Headword, string(in.Entry.Sharing), in.Entry
	case in.Proverb != nil:
		if err := s.catalog.ValidateProverb(ctx, in.Proverb); err != nil {
			return p, err
		}
		p.title, p.sharing, payload = in.Proverb.Text, string(in.Proverb.Sharing), in.Proverb
	default:
		if err := s.catalog.ValidateWork(ctx, in.Work); err != nil {
			return p, err
		}
		p.title, p.sharing, payload, collection = in.Work.Title, string(in.Work.Sharing), in.Work, in.Work.Collection
	}
	if isNew(in.Kind) {
		dups, err := s.duplicates(ctx, itemType, collection, p.title)
		if err != nil {
			return p, err
		}
		if len(dups) > 0 {
			p.duplicateOf = &dups[0].ID
		}
	}

	p.attrName = in.Attribution.Resolve(user.DisplayName)
	var err error
	p.payload, err = json.Marshal(payload)
	return p, err
}

func (s *Service) duplicates(ctx context.Context, itemType, collection, title string) ([]catalog.Duplicate, error) {
	switch itemType {
	case catalog.ItemProverb:
		return s.catalog.LikelyProverbDuplicates(ctx, title)
	case catalog.ItemWork:
		return s.catalog.LikelyWorkDuplicates(ctx, collection, title)
	}
	return s.catalog.LikelyDuplicates(ctx, title)
}

// Submit stores a contribution for review (F9, F10). A likely duplicate is
// flagged, never merged (N4).
func (s *Service) Submit(ctx context.Context, user *identity.User, in SubmitInput) (Submission, error) {
	p, err := s.prepare(ctx, user, &in)
	if err != nil {
		return Submission{}, err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return Submission{}, err
	}
	err = s.q.InsertSubmission(ctx, contributionsdb.InsertSubmissionParams{
		ID: id, Kind: in.Kind, TargetID: in.TargetID, BaseVersion: p.baseVersion, Payload: p.payload,
		Title: p.title, Sharing: p.sharing, AttributionMode: in.Attribution.Mode,
		AttributionName: p.attrName, Licence: in.Licence, Holder: p.holder, Note: p.note,
		DuplicateOf: p.duplicateOf, SubmittedBy: user.ID, SubmitterName: user.DisplayName, Media: in.Media,
	})
	if err != nil {
		return Submission{}, err
	}
	return s.Get(ctx, user, id)
}

func (s *Service) ownOrReviewer(ctx context.Context, user *identity.User, id uuid.UUID) (contributionsdb.ContributionsSubmission, error) {
	row, err := s.q.GetSubmission(ctx, id)
	if db.IsNoRows(err) || (err == nil && row.SubmittedBy != user.ID && !user.Role.AtLeast(identity.RoleReviewer)) {
		return row, apperr.NotFoundf("contribution not found")
	}
	return row, err
}

// Get returns a submission to its author or a reviewer. Reviewers also see
// likely duplicates and, for corrections, the entry as it is now.
func (s *Service) Get(ctx context.Context, user *identity.User, id uuid.UUID) (Submission, error) {
	row, err := s.ownOrReviewer(ctx, user, id)
	if err != nil {
		return Submission{}, err
	}
	sub := toSubmission(row)
	if user.Role.AtLeast(identity.RoleReviewer) && sub.Status == "pending" {
		switch {
		case isNew(sub.Kind):
			collection := ""
			if sub.Work != nil {
				collection = sub.Work.Collection
			}
			if sub.Duplicates, err = s.duplicates(ctx, sub.ItemType, collection, sub.Title); err != nil {
				return Submission{}, err
			}
		case sub.TargetID != nil && sub.ItemType == catalog.ItemWork:
			if current, err := s.catalog.GetWorkAny(ctx, user, *sub.TargetID); err == nil {
				sub.CurrentWork = &current
			}
		case sub.TargetID != nil && sub.ItemType == catalog.ItemProverb:
			if current, err := s.catalog.GetProverbAny(ctx, user, *sub.TargetID); err == nil {
				sub.CurrentProverb = &current
			}
		case sub.TargetID != nil:
			if current, err := s.catalog.GetAny(ctx, *sub.TargetID); err == nil {
				sub.Current = &current
			}
		}
	}
	return sub, nil
}

// Resubmit replaces the content of the author's own pending or returned submission.
func (s *Service) Resubmit(ctx context.Context, user *identity.User, id uuid.UUID, in SubmitInput) (Submission, error) {
	row, err := s.q.GetSubmission(ctx, id)
	if db.IsNoRows(err) || (err == nil && row.SubmittedBy != user.ID) {
		return Submission{}, apperr.NotFoundf("contribution not found")
	}
	if err != nil {
		return Submission{}, err
	}
	if row.Status != "pending" && row.Status != "changes_requested" {
		return Submission{}, apperr.New(apperr.Conflict, "not_editable", "this contribution can no longer be changed")
	}
	in.Kind, in.TargetID = row.Kind, row.TargetID
	p, err := s.prepare(ctx, user, &in)
	if err != nil {
		return Submission{}, err
	}
	err = s.q.UpdateSubmissionContent(ctx, contributionsdb.UpdateSubmissionContentParams{
		ID: id, Payload: p.payload, Title: p.title, Sharing: p.sharing,
		AttributionMode: in.Attribution.Mode, AttributionName: p.attrName, Licence: in.Licence,
		Holder: p.holder, Note: p.note, DuplicateOf: p.duplicateOf, Media: in.Media,
	})
	if err != nil {
		return Submission{}, err
	}
	return s.Get(ctx, user, id)
}

func (s *Service) Withdraw(ctx context.Context, user *identity.User, id uuid.UUID) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		row, err := q.GetSubmissionForUpdate(ctx, id)
		if db.IsNoRows(err) || (err == nil && row.SubmittedBy != user.ID) {
			return apperr.NotFoundf("contribution not found")
		}
		if err != nil {
			return err
		}
		if row.Status != "pending" && row.Status != "changes_requested" {
			return apperr.New(apperr.Conflict, "not_editable", "this contribution can no longer be withdrawn")
		}
		return q.SetSubmissionStatus(ctx, contributionsdb.SetSubmissionStatusParams{ID: id, Status: "withdrawn"})
	})
}

func (s *Service) Mine(ctx context.Context, user *identity.User) ([]Submission, error) {
	rows, err := s.q.ListMySubmissions(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	out := make([]Submission, len(rows))
	for i, r := range rows {
		out[i] = toSubmission(r)
	}
	return out, nil
}

const pageSize = 20

var statuses = map[string]bool{"pending": true, "changes_requested": true, "approved": true, "rejected": true, "withdrawn": true}

// Queue lists submissions by status, oldest first, for reviewers.
func (s *Service) Queue(ctx context.Context, status, cur string) ([]Submission, string, error) {
	if !statuses[status] {
		return nil, "", apperr.Invalidf("invalid_status", "unknown status %q", status)
	}
	afterAt, afterID, err := cursor.Decode(cur)
	if err != nil {
		return nil, "", err
	}
	rows, err := s.q.ListQueue(ctx, contributionsdb.ListQueueParams{Status: status, AfterAt: afterAt, AfterID: afterID, Lim: pageSize + 1})
	if err != nil {
		return nil, "", err
	}
	next := ""
	if len(rows) > pageSize {
		rows = rows[:pageSize]
		last := rows[len(rows)-1]
		next = cursor.Encode(last.CreatedAt, last.ID)
	}
	out := make([]Submission, len(rows))
	for i, r := range rows {
		out[i] = toSubmission(r)
	}
	return out, next, nil
}

type DecisionInput struct {
	Action string `json:"action"` // approve | request_changes | reject
	Note   string `json:"note"`
	// Sharing lets a reviewer make a new entry more restricted, never less (D5).
	Sharing *catalog.Sharing `json:"sharing"`
}

// Decide applies a reviewer's decision (F13, D6). Approval writes to the
// catalog and records the credit in the same transaction.
func (s *Service) Decide(ctx context.Context, reviewer *identity.User, id uuid.UUID, in DecisionInput) (Submission, error) {
	in.Note = strings.TrimSpace(in.Note)
	if in.Action != "approve" && in.Action != "request_changes" && in.Action != "reject" {
		return Submission{}, apperr.Invalidf("invalid_action", "action must be approve, request_changes or reject")
	}
	if in.Action != "approve" && in.Note == "" {
		return Submission{}, apperr.Invalidf("note_required", "tell the contributor why in a note")
	}
	var note *string
	if in.Note != "" {
		note = &in.Note
	}

	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		row, err := q.GetSubmissionForUpdate(ctx, id)
		if db.IsNoRows(err) {
			return apperr.NotFoundf("contribution not found")
		}
		if err != nil {
			return err
		}
		if row.Status != "pending" {
			return apperr.New(apperr.Conflict, "not_pending", "this contribution is not waiting for review")
		}
		if row.SubmittedBy == reviewer.ID {
			return apperr.New(apperr.Forbidden, "own_submission", "reviewers cannot decide on their own contributions")
		}

		status := map[string]string{"approve": "approved", "request_changes": "changes_requested", "reject": "rejected"}[in.Action]
		var result *uuid.UUID
		if in.Action == "approve" {
			entryID, err := s.approveTx(ctx, tx, reviewer, row, in.Sharing)
			if err != nil {
				return err
			}
			result = &entryID
		}
		err = q.SetSubmissionStatus(ctx, contributionsdb.SetSubmissionStatusParams{
			ID: id, Status: status, ReviewedBy: &reviewer.ID, ReviewNote: note, ResultID: result,
		})
		if err != nil {
			return err
		}
		detail := map[string]any{"kind": row.Kind, "submission_id": row.ID}
		itemType, itemID := itemTypeOf(row.Kind), row.TargetID
		if result != nil {
			itemID = result
		}
		if itemID == nil {
			itemType = ""
		}
		return s.audit.Record(ctx, tx, reviewer.Actor(), "review."+in.Action, itemType, itemID, detail)
	})
	if err != nil {
		return Submission{}, err
	}
	return s.Get(ctx, reviewer, id)
}

func (s *Service) approveTx(ctx context.Context, tx pgx.Tx, reviewer *identity.User, row contributionsdb.ContributionsSubmission, sharing *catalog.Sharing) (uuid.UUID, error) {
	sub := toSubmission(row)
	if sharing != nil && isNew(row.Kind) {
		if !sharing.Valid() {
			return uuid.Nil, apperr.Invalidf("invalid_sharing", "sharing must be public, community or restricted")
		}
		if catalog.Sharing(row.Sharing).MoreRestrictiveThan(*sharing) {
			return uuid.Nil, apperr.Invalidf("cannot_widen_sharing", "reviewers can make an item more restricted, not less")
		}
		switch {
		case sub.Entry != nil:
			sub.Entry.Sharing = *sharing
		case sub.Proverb != nil:
			sub.Proverb.Sharing = *sharing
		default:
			sub.Work.Sharing = *sharing
		}
	}
	note := strings.TrimSpace(deref(row.Note) + " (approved by " + reviewer.DisplayName + ")")

	var itemID uuid.UUID
	var err error
	switch row.Kind {
	case KindNewEntry:
		itemID, err = s.catalog.CreateTx(ctx, tx, &row.SubmittedBy, *sub.Entry, note)
	case KindChangeEntry:
		itemID = *row.TargetID
		err = s.catalog.UpdateTx(ctx, tx, itemID, *row.BaseVersion, *sub.Entry, &row.SubmittedBy, note)
	case KindNewProverb:
		itemID, err = s.catalog.CreateProverbTx(ctx, tx, &row.SubmittedBy, *sub.Proverb, note)
	case KindChangeProverb:
		itemID = *row.TargetID
		err = s.catalog.UpdateProverbTx(ctx, tx, itemID, *row.BaseVersion, *sub.Proverb, &row.SubmittedBy, note)
	case KindNewWork:
		itemID, err = s.catalog.CreateWorkTx(ctx, tx, &row.SubmittedBy, *sub.Work, note)
	case KindChangeWork:
		itemID = *row.TargetID
		err = s.catalog.UpdateWorkTx(ctx, tx, itemID, *row.BaseVersion, *sub.Work, &row.SubmittedBy, note)
	}
	if err != nil {
		return uuid.Nil, err
	}
	if len(row.Media) > 0 {
		if err := s.media.AttachTx(ctx, tx, row.SubmittedBy, row.Media, sub.ItemType, itemID); err != nil {
			return uuid.Nil, err
		}
	}
	err = s.consent.AddCreditTx(ctx, tx, consent.CreditInput{
		ItemType: sub.ItemType, ItemID: itemID, ContributorID: row.SubmittedBy,
		DisplayName: row.AttributionName, Holder: sub.Holder, Licence: row.Licence, SubmissionID: &row.ID,
	})
	return itemID, err
}

// HandleItemPurged drops submission content about a purged item (D8).
func (s *Service) HandleItemPurged(ctx context.Context, e events.Event) error {
	_, err := s.q.ScrubSubmissionsForItem(ctx, &e.ItemID)
	return err
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}
