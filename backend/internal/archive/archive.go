// Package archive keeps the append-only version history of every item (F14).
package archive

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"hambaa/internal/archive/archivedb"
)

type Revision struct {
	ID        uuid.UUID       `json:"id"`
	ItemType  string          `json:"item_type"`
	ItemID    uuid.UUID       `json:"item_id"`
	Version   int32           `json:"version"`
	Data      json.RawMessage `json:"data"`
	ChangedBy *uuid.UUID      `json:"changed_by,omitempty"`
	Note      *string         `json:"note,omitempty"`
	CreatedAt time.Time       `json:"created_at"`
}

type Service struct {
	pool *pgxpool.Pool
}

func NewService(pool *pgxpool.Pool) *Service { return &Service{pool: pool} }

// Record stores a snapshot inside the caller's transaction, so history and
// the change itself commit together.
func (s *Service) Record(ctx context.Context, tx pgx.Tx, itemType string, itemID uuid.UUID, version int32, snapshot any, changedBy *uuid.UUID, note string) error {
	data, err := json.Marshal(snapshot)
	if err != nil {
		return fmt.Errorf("archive: marshal snapshot: %w", err)
	}
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}
	var notePtr *string
	if note != "" {
		notePtr = &note
	}
	return archivedb.New(tx).InsertRevision(ctx, archivedb.InsertRevisionParams{
		ID: id, ItemType: itemType, ItemID: itemID, Version: version, Data: data, ChangedBy: changedBy, Note: notePtr,
	})
}

func (s *Service) List(ctx context.Context, itemType string, itemID uuid.UUID) ([]Revision, error) {
	rows, err := archivedb.New(s.pool).ListRevisions(ctx, archivedb.ListRevisionsParams{ItemType: itemType, ItemID: itemID})
	if err != nil {
		return nil, err
	}
	out := make([]Revision, len(rows))
	for i, r := range rows {
		out[i] = Revision{
			ID: r.ID, ItemType: itemType, ItemID: itemID, Version: r.Version,
			Data: r.Data, ChangedBy: r.ChangedBy, Note: r.Note, CreatedAt: r.CreatedAt,
		}
	}
	return out, nil
}

// PurgeTx deletes an item's history. It is the only exception to
// append-only history, used by the D8 purge.
func (s *Service) PurgeTx(ctx context.Context, tx pgx.Tx, itemType string, itemID uuid.UUID) error {
	return archivedb.New(tx).DeleteRevisionsForItem(ctx, archivedb.DeleteRevisionsForItemParams{ItemType: itemType, ItemID: itemID})
}

// AllRevisions returns every version of an item, oldest first, for export.
func (s *Service) AllRevisions(ctx context.Context, itemType string, itemID uuid.UUID) ([]Revision, error) {
	rows, err := archivedb.New(s.pool).ListAllRevisions(ctx, archivedb.ListAllRevisionsParams{ItemType: itemType, ItemID: itemID})
	if err != nil {
		return nil, err
	}
	out := make([]Revision, len(rows))
	for i, r := range rows {
		out[i] = Revision{ID: r.ID, ItemType: r.ItemType, ItemID: r.ItemID, Version: r.Version, Data: r.Data, ChangedBy: r.ChangedBy, Note: r.Note, CreatedAt: r.CreatedAt}
	}
	return out, nil
}

// ImportTx restores exported revisions as they were.
func (s *Service) ImportTx(ctx context.Context, tx pgx.Tx, revs []Revision) error {
	q := archivedb.New(tx)
	for _, r := range revs {
		err := q.ImportRevision(ctx, archivedb.ImportRevisionParams{
			ID: r.ID, ItemType: r.ItemType, ItemID: r.ItemID, Version: r.Version, Data: r.Data,
			ChangedBy: r.ChangedBy, Note: r.Note, CreatedAt: r.CreatedAt,
		})
		if err != nil {
			return err
		}
	}
	return nil
}
