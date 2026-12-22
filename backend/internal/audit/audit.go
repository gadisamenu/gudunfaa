// Package audit keeps the log of moderator and admin actions (F19). Like the
// archive, other modules write to it inside their own transaction, so an
// action and its log entry commit together. Entries never hold item content.
package audit

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"hambaa/internal/audit/auditdb"
	"hambaa/internal/platform/cursor"
)

// Actor is who did something. A nil ID is the system (e.g. a scheduled purge).
type Actor struct {
	ID   *uuid.UUID
	Name string
}

var System = Actor{Name: "system"}

type Entry struct {
	ID        uuid.UUID       `json:"id"`
	ActorID   *uuid.UUID      `json:"actor_id,omitempty"`
	ActorName string          `json:"actor_name"`
	Action    string          `json:"action"`
	ItemType  *string         `json:"item_type,omitempty"`
	ItemID    *uuid.UUID      `json:"item_id,omitempty"`
	Detail    json.RawMessage `json:"detail"`
	CreatedAt time.Time       `json:"created_at"`
}

type Service struct {
	pool *pgxpool.Pool
}

func NewService(pool *pgxpool.Pool) *Service { return &Service{pool: pool} }

// Record logs an action inside the caller's transaction. itemType and
// itemID may be empty for actions not about one item (e.g. an export).
func (s *Service) Record(ctx context.Context, tx pgx.Tx, actor Actor, action, itemType string, itemID *uuid.UUID, detail map[string]any) error {
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}
	if detail == nil {
		detail = map[string]any{}
	}
	raw, err := json.Marshal(detail)
	if err != nil {
		return err
	}
	var it *string
	if itemType != "" {
		it = &itemType
	}
	return auditdb.New(tx).InsertAudit(ctx, auditdb.InsertAuditParams{
		ID: id, ActorID: actor.ID, ActorName: actor.Name, Action: action, ItemType: it, ItemID: itemID, Detail: raw,
	})
}

const pageSize = 50

var farFuture = time.Date(9999, 1, 1, 0, 0, 0, 0, time.UTC)

// List returns entries newest first. action filters by prefix, e.g. "review.".
func (s *Service) List(ctx context.Context, action, cur string) ([]Entry, string, error) {
	before, beforeID, err := cursor.Decode(cur)
	if err != nil {
		return nil, "", err
	}
	if cur == "" {
		before, beforeID = farFuture, uuid.Max
	}
	var act *string
	if action != "" {
		act = &action
	}
	rows, err := auditdb.New(s.pool).ListAudit(ctx, auditdb.ListAuditParams{Action: act, BeforeAt: before, BeforeID: beforeID, Lim: pageSize + 1})
	if err != nil {
		return nil, "", err
	}
	next := ""
	if len(rows) > pageSize {
		rows = rows[:pageSize]
		last := rows[len(rows)-1]
		next = cursor.Encode(last.CreatedAt, last.ID)
	}
	out := make([]Entry, len(rows))
	for i, r := range rows {
		out[i] = Entry{ID: r.ID, ActorID: r.ActorID, ActorName: r.ActorName, Action: r.Action, ItemType: r.ItemType, ItemID: r.ItemID, Detail: r.Detail, CreatedAt: r.CreatedAt}
	}
	return out, next, nil
}
