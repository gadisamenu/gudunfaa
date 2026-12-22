package consent

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hambaa/internal/audit"
	"hambaa/internal/consent/consentdb"
	"hambaa/internal/events"
	"hambaa/internal/identity"
	"hambaa/internal/platform/apperr"
	"hambaa/internal/platform/cursor"
	"hambaa/internal/platform/db"
)

// purgeDelay is how long hidden items wait before permanent deletion (D8).
const purgeDelay = 30 * 24 * time.Hour

var relations = map[string]bool{"contributor": true, "knowledge_holder": true, "family": true, "reviewer": true, "other": true}

// Requests for these reasons hide the item while a reviewer decides (D8).
var hideWhileDeciding = map[string]bool{"consent_withdrawn": true, "sensitive": true}

var reasons = map[string]bool{"consent_withdrawn": true, "sensitive": true, "incorrect": true, "other": true}

type RemovalInput struct {
	Relation string `json:"relation"`
	Reason   string `json:"reason"`
	Details  string `json:"details"`
}

type Removal struct {
	ID           uuid.UUID  `json:"id"`
	ItemType     string     `json:"item_type"`
	ItemID       uuid.UUID  `json:"item_id"`
	Headword     string     `json:"headword,omitempty"`
	Relation     string     `json:"relation"`
	Reason       string     `json:"reason"`
	Details      *string    `json:"details,omitempty"`
	Status       string     `json:"status"`
	ItemHidden   bool       `json:"item_hidden"`
	DecisionNote *string    `json:"decision_note,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	DecidedAt    *time.Time `json:"decided_at,omitempty"`
	PurgeAfter   *time.Time `json:"purge_after,omitempty"`
}

func toRemoval(r consentdb.ConsentRemoval) Removal {
	return Removal{
		ID: r.ID, ItemType: r.ItemType, ItemID: r.ItemID, Relation: r.Relation, Reason: r.Reason, Details: r.Details, Status: r.Status,
		ItemHidden: r.ItemHidden, DecisionNote: r.DecisionNote, CreatedAt: r.CreatedAt, DecidedAt: r.DecidedAt, PurgeAfter: r.PurgeAfter,
	}
}

// RequestRemoval records a request (F17). A contributor's request about
// their own item hides it at once; consent or sensitivity requests hide it
// while a reviewer decides; others wait for a decision.
func (s *Service) RequestRemoval(ctx context.Context, user *identity.User, itemType string, itemID uuid.UUID, in RemovalInput) (Removal, error) {
	if !relations[in.Relation] {
		return Removal{}, apperr.Invalidf("invalid_relation", "relation must be contributor, knowledge_holder, family, reviewer or other")
	}
	if !reasons[in.Reason] {
		return Removal{}, apperr.Invalidf("invalid_reason", "reason must be consent_withdrawn, sensitive, incorrect or other")
	}
	in.Details = strings.TrimSpace(in.Details)
	if utf8.RuneCountInString(in.Details) > 2000 {
		return Removal{}, apperr.Invalidf("invalid_details", "details must be at most 2000 characters")
	}

	credited, err := s.isCredited(ctx, itemType, itemID, user.ID)
	if err != nil {
		return Removal{}, err
	}
	visible, err := s.catalog.IsVisible(ctx, user, itemType, itemID)
	if err != nil {
		return Removal{}, err
	}
	if !credited && !visible {
		return Removal{}, apperr.NotFoundf("not found")
	}

	id, err := uuid.NewV7()
	if err != nil {
		return Removal{}, err
	}
	now := time.Now().UTC()
	p := consentdb.InsertRemovalParams{
		ID: id, ItemType: itemType, ItemID: itemID, RequestedBy: user.ID,
		Relation: in.Relation, Reason: in.Reason, Status: "open",
	}
	if in.Details != "" {
		p.Details = &in.Details
	}
	switch {
	case credited:
		purge := now.Add(purgeDelay)
		note := "requested by the item's contributor"
		p.Status, p.ItemHidden, p.DecidedBy, p.DecisionNote = "hidden", true, &user.ID, &note
		p.DecidedAt, p.HiddenAt, p.PurgeAfter = &now, &now, &purge
	case hideWhileDeciding[in.Reason]:
		p.ItemHidden, p.HiddenAt = true, &now
	}

	var row consentdb.ConsentRemoval
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if p.ItemHidden {
			if err := s.catalog.SetVisibleTx(ctx, tx, itemType, itemID, false); err != nil {
				return err
			}
		}
		var err error
		row, err = s.q.WithTx(tx).InsertRemoval(ctx, p)
		return err
	})
	return toRemoval(row), err
}

type DecisionInput struct {
	Action string `json:"action"` // uphold | reject | restore
	Note   string `json:"note"`
}

// DecideRemoval is a reviewer's decision. Restoring an item that was already
// hidden is reserved for admins, so a contributor's withdrawal is not undone lightly.
func (s *Service) DecideRemoval(ctx context.Context, reviewer *identity.User, id uuid.UUID, in DecisionInput) (Removal, error) {
	in.Note = strings.TrimSpace(in.Note)
	if (in.Action == "reject" || in.Action == "restore") && in.Note == "" {
		return Removal{}, apperr.Invalidf("note_required", "explain the decision in a note")
	}
	if in.Action == "restore" && reviewer.Role != identity.RoleAdmin {
		return Removal{}, apperr.New(apperr.Forbidden, "forbidden", "only admins can restore a hidden item")
	}
	var note *string
	if in.Note != "" {
		note = &in.Note
	}

	var out consentdb.ConsentRemoval
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		r, err := q.GetRemovalForUpdate(ctx, id)
		if err != nil {
			return notFoundIfNoRows(err)
		}
		othersHiding := func() (bool, error) {
			n, err := q.CountOtherHidingRemovals(ctx, consentdb.CountOtherHidingRemovalsParams{ItemType: r.ItemType, ItemID: r.ItemID, ID: r.ID})
			return n > 0, err
		}
		p := consentdb.UpdateRemovalParams{ID: r.ID, DecidedBy: &reviewer.ID, DecisionNote: note, HiddenAt: r.HiddenAt, PurgeAfter: r.PurgeAfter}

		switch {
		case in.Action == "uphold" && r.Status == "open":
			hiddenAt := time.Now().UTC()
			if r.HiddenAt != nil {
				hiddenAt = *r.HiddenAt
			}
			purge := hiddenAt.Add(purgeDelay)
			if err := s.catalog.SetVisibleTx(ctx, tx, r.ItemType, r.ItemID, false); err != nil {
				return err
			}
			p.Status, p.ItemHidden, p.HiddenAt, p.PurgeAfter = "hidden", true, &hiddenAt, &purge

		case (in.Action == "reject" && r.Status == "open") || (in.Action == "restore" && r.Status == "hidden"):
			others, err := othersHiding()
			if err != nil {
				return err
			}
			if r.ItemHidden && !others {
				if err := s.catalog.SetVisibleTx(ctx, tx, r.ItemType, r.ItemID, true); err != nil {
					return err
				}
			}
			p.Status, p.ItemHidden, p.PurgeAfter = "rejected", false, nil
			if in.Action == "restore" {
				p.Status = "restored"
			}

		default:
			return apperr.New(apperr.Conflict, "invalid_transition", "this decision does not apply to a request in status "+r.Status)
		}
		if out, err = q.UpdateRemoval(ctx, p); err != nil {
			return err
		}
		return s.audit.Record(ctx, tx, reviewer.Actor(), "removal."+in.Action, r.ItemType, &r.ItemID, map[string]any{"removal_id": r.ID})
	})
	return toRemoval(out), err
}

const pageSize = 20

// ListRemovals is the reviewer queue for removal requests.
func (s *Service) ListRemovals(ctx context.Context, status, cur string) ([]Removal, string, error) {
	afterAt, afterID, err := cursor.Decode(cur)
	if err != nil {
		return nil, "", err
	}
	rows, err := s.q.ListRemovals(ctx, consentdb.ListRemovalsParams{Status: status, AfterAt: afterAt, AfterID: afterID, Lim: pageSize + 1})
	if err != nil {
		return nil, "", err
	}
	next := ""
	if len(rows) > pageSize {
		rows = rows[:pageSize]
		last := rows[len(rows)-1]
		next = cursor.Encode(last.CreatedAt, last.ID)
	}
	out := make([]Removal, len(rows))
	for i, r := range rows {
		out[i] = toRemoval(r)
		if info, err := s.catalog.Info(ctx, r.ItemType, r.ItemID); err == nil {
			out[i].Headword = info.Title
		}
	}
	return out, next, nil
}

// PurgeDue permanently deletes items hidden for longer than purgeDelay,
// together with their history and credits. Other modules drop what they
// hold when they receive ItemPurged.
func (s *Service) PurgeDue(ctx context.Context) (int, error) {
	purged := 0
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		due, err := q.DuePurges(ctx)
		if err != nil {
			return err
		}
		done := map[uuid.UUID]bool{}
		for _, r := range due {
			if done[r.ItemID] {
				continue
			}
			done[r.ItemID] = true
			if err := s.catalog.PurgeTx(ctx, tx, r.ItemType, r.ItemID); err != nil {
				return err
			}
			if err := s.archive.PurgeTx(ctx, tx, r.ItemType, r.ItemID); err != nil {
				return err
			}
			if err := q.DeleteCreditsForItem(ctx, consentdb.DeleteCreditsForItemParams{ItemType: r.ItemType, ItemID: r.ItemID}); err != nil {
				return err
			}
			if err := q.MarkItemRemovalsPurged(ctx, consentdb.MarkItemRemovalsPurgedParams{ItemType: r.ItemType, ItemID: r.ItemID}); err != nil {
				return err
			}
			if err := s.bus.Publish(ctx, tx, events.Event{Type: events.ItemPurged, ItemType: r.ItemType, ItemID: r.ItemID}); err != nil {
				return err
			}
			if err := s.audit.Record(ctx, tx, audit.System, "item.purged", r.ItemType, &r.ItemID, nil); err != nil {
				return err
			}
			purged++
		}
		return nil
	})
	return purged, err
}

func notFoundIfNoRows(err error) error {
	if db.IsNoRows(err) {
		return apperr.NotFoundf("not found")
	}
	return err
}
