package catalog

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hambaa/internal/catalog/catalogdb"
	"hambaa/internal/events"
	"hambaa/internal/identity"
	"hambaa/internal/platform/apperr"
	"hambaa/internal/platform/db"
)

// Item-level operations shared by every catalog item type (entries,
// proverbs, works). Other modules (consent, contributions) work through these.

func ValidItemType(t string) bool { return t == ItemType || t == ItemProverb || t == ItemWork }

func notFound(itemType string) error {
	switch itemType {
	case ItemProverb:
		return apperr.NotFoundf("proverb not found")
	case ItemWork:
		return apperr.NotFoundf("item not found")
	}
	return apperr.NotFoundf("entry not found")
}

// ItemInfo is what other modules need to know about any item.
type ItemInfo struct {
	Type string
	// Collection is set for works (riddle, folktale, ...).
	Collection string
	ID         uuid.UUID
	Title      string
	Sharing    Sharing
	Status     string
	Version    int32
}

func (s *Service) Info(ctx context.Context, itemType string, id uuid.UUID) (ItemInfo, error) {
	info := ItemInfo{Type: itemType, ID: id}
	switch itemType {
	case ItemType:
		r, err := s.q.GetEntryAny(ctx, id)
		if err != nil {
			return info, notFoundIfNoRows(itemType, err)
		}
		info.Title, info.Sharing, info.Status, info.Version = r.Headword, Sharing(r.Sharing), r.Status, r.Version
	case ItemProverb:
		r, err := s.q.GetProverbAny(ctx, id)
		if err != nil {
			return info, notFoundIfNoRows(itemType, err)
		}
		info.Title, info.Sharing, info.Status, info.Version = r.Text, Sharing(r.Sharing), r.Status, r.Version
	case ItemWork:
		r, err := s.q.GetWorkAny(ctx, id)
		if err != nil {
			return info, notFoundIfNoRows(itemType, err)
		}
		info.Title, info.Sharing, info.Status, info.Version, info.Collection = r.Title, Sharing(r.Sharing), r.Status, r.Version, r.Collection
	default:
		return info, notFound(itemType)
	}
	return info, nil
}

func notFoundIfNoRows(itemType string, err error) error {
	if db.IsNoRows(err) {
		return notFound(itemType)
	}
	return err
}

// IsVisible reports whether a viewer may read a published item (D5).
func (s *Service) IsVisible(ctx context.Context, viewer *identity.User, itemType string, id uuid.UUID) (bool, error) {
	switch itemType {
	case ItemType:
		return s.q.IsEntryVisible(ctx, catalogdb.IsEntryVisibleParams{ID: id, Sharing: VisibleSharing(viewer)})
	case ItemProverb:
		return s.q.IsProverbVisible(ctx, catalogdb.IsProverbVisibleParams{ID: id, Sharing: VisibleSharing(viewer)})
	case ItemWork:
		return s.q.IsWorkVisible(ctx, catalogdb.IsWorkVisibleParams{ID: id, Sharing: VisibleSharing(viewer)})
	}
	return false, nil
}

type lockedItem struct {
	Status  string
	Sharing string
}

func lock(ctx context.Context, q *catalogdb.Queries, itemType string, id uuid.UUID) (lockedItem, error) {
	switch itemType {
	case ItemType:
		r, err := q.LockEntry(ctx, id)
		return lockedItem{r.Status, r.Sharing}, notFoundIfNoRows(itemType, err)
	case ItemProverb:
		r, err := q.LockProverb(ctx, id)
		return lockedItem{r.Status, r.Sharing}, notFoundIfNoRows(itemType, err)
	case ItemWork:
		r, err := q.LockWork(ctx, id)
		return lockedItem{r.Status, r.Sharing}, notFoundIfNoRows(itemType, err)
	}
	return lockedItem{}, notFound(itemType)
}

// SetVisibleTx hides or restores an item (D8). Hiding takes effect at once
// for every reader; the event clears cached copies elsewhere.
func (s *Service) SetVisibleTx(ctx context.Context, tx pgx.Tx, itemType string, id uuid.UUID, visible bool) error {
	q := s.q.WithTx(tx)
	cur, err := lock(ctx, q, itemType, id)
	if err != nil {
		return err
	}
	status, event := "hidden", events.ItemRemoved
	if visible {
		status, event = "published", events.ItemChanged
	}
	if cur.Status == status {
		return nil
	}
	switch itemType {
	case ItemProverb:
		err = q.SetProverbStatus(ctx, catalogdb.SetProverbStatusParams{ID: id, Status: status})
	case ItemWork:
		err = q.SetWorkStatus(ctx, catalogdb.SetWorkStatusParams{ID: id, Status: status})
	default:
		err = q.SetEntryStatus(ctx, catalogdb.SetEntryStatusParams{ID: id, Status: status})
	}
	if err != nil {
		return err
	}
	return s.publishItem(ctx, tx, event, itemType, id, map[string]string{"status": status})
}

// SetSharingTx changes who may see an item and returns the previous level.
// Permission rules (D5) are the consent module's job.
func (s *Service) SetSharingTx(ctx context.Context, tx pgx.Tx, itemType string, id uuid.UUID, to Sharing) (Sharing, error) {
	if !to.Valid() {
		return "", apperr.Invalidf("invalid_sharing", "sharing must be public, community or restricted")
	}
	q := s.q.WithTx(tx)
	cur, err := lock(ctx, q, itemType, id)
	if err != nil {
		return "", err
	}
	from := Sharing(cur.Sharing)
	if from == to {
		return from, nil
	}
	switch itemType {
	case ItemProverb:
		err = q.SetProverbSharing(ctx, catalogdb.SetProverbSharingParams{ID: id, Sharing: string(to)})
	case ItemWork:
		err = q.SetWorkSharing(ctx, catalogdb.SetWorkSharingParams{ID: id, Sharing: string(to)})
	default:
		err = q.SetEntrySharing(ctx, catalogdb.SetEntrySharingParams{ID: id, Sharing: string(to)})
	}
	if err != nil {
		return "", err
	}
	return from, s.publishItem(ctx, tx, events.ConsentChanged, itemType, id, map[string]string{"from": string(from), "to": string(to)})
}

// PurgeTx deletes an item and everything under it (D8 purge).
func (s *Service) PurgeTx(ctx context.Context, tx pgx.Tx, itemType string, id uuid.UUID) error {
	q := s.q.WithTx(tx)
	switch itemType {
	case ItemProverb, ItemWork:
		if err := q.DeleteItemWords(ctx, catalogdb.DeleteItemWordsParams{ItemType: itemType, ItemID: id}); err != nil {
			return err
		}
		if itemType == ItemWork {
			return q.DeleteWork(ctx, id)
		}
		return q.DeleteProverb(ctx, id)
	}
	return q.DeleteEntry(ctx, id)
}
