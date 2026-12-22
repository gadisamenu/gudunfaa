package identity

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hambaa/internal/identity/identitydb"
	"hambaa/internal/platform/apperr"
	"hambaa/internal/platform/cursor"
	"hambaa/internal/platform/db"
)

// Account management for admins (F18, F19). Every change is audited.

type Account struct {
	ID          uuid.UUID `json:"id"`
	Email       string    `json:"email"`
	DisplayName string    `json:"display_name"`
	Role        Role      `json:"role"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

const usersPageSize = 50

var farFuture = time.Date(9999, 1, 1, 0, 0, 0, 0, time.UTC)

func (s *Service) ListUsers(ctx context.Context, query, cur string) ([]Account, string, error) {
	before, beforeID, err := cursor.Decode(cur)
	if err != nil {
		return nil, "", err
	}
	if cur == "" {
		before, beforeID = farFuture, uuid.Max
	}
	var q *string
	if query = strings.TrimSpace(query); query != "" {
		q = &query
	}
	rows, err := s.q.ListUsers(ctx, identitydb.ListUsersParams{Q: q, BeforeAt: before, BeforeID: beforeID, Lim: usersPageSize + 1})
	if err != nil {
		return nil, "", err
	}
	next := ""
	if len(rows) > usersPageSize {
		rows = rows[:usersPageSize]
		last := rows[len(rows)-1]
		next = cursor.Encode(last.CreatedAt, last.ID)
	}
	out := make([]Account, len(rows))
	for i, r := range rows {
		out[i] = Account{ID: r.ID, Email: r.Email, DisplayName: r.DisplayName, Role: Role(r.Role), Status: r.Status, CreatedAt: r.CreatedAt}
	}
	return out, next, nil
}

// SetStatus blocks or unblocks an account. Blocking ends its sessions at once.
func (s *Service) SetStatus(ctx context.Context, actor *User, id uuid.UUID, status, reason string) error {
	if status != "active" && status != "blocked" {
		return apperr.Invalidf("invalid_status", "status must be active or blocked")
	}
	if id == actor.ID {
		return apperr.New(apperr.Forbidden, "own_account", "you cannot block your own account")
	}
	reason = strings.TrimSpace(reason)
	if status == "blocked" && reason == "" {
		return apperr.Invalidf("reason_required", "give a reason for blocking")
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		u, err := q.GetUserByIDForUpdate(ctx, id)
		if db.IsNoRows(err) {
			return apperr.NotFoundf("account not found")
		}
		if err != nil || u.Status == status {
			return err
		}
		if err := q.SetUserStatus(ctx, identitydb.SetUserStatusParams{ID: id, Status: status}); err != nil {
			return err
		}
		if status == "blocked" {
			if err := q.DeleteUserSessions(ctx, id); err != nil {
				return err
			}
		}
		action := "account.unblocked"
		if status == "blocked" {
			action = "account.blocked"
		}
		return s.audit.Record(ctx, tx, actor.Actor(), action, "account", &id, map[string]any{"reason": reason})
	})
}

func (s *Service) ChangeRole(ctx context.Context, actor *User, id uuid.UUID, role Role) error {
	if !role.Valid() {
		return apperr.Invalidf("invalid_role", "role must be contributor, reviewer or admin")
	}
	if id == actor.ID {
		return apperr.New(apperr.Forbidden, "own_account", "you cannot change your own role")
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		u, err := q.GetUserByIDForUpdate(ctx, id)
		if db.IsNoRows(err) {
			return apperr.NotFoundf("account not found")
		}
		if err != nil || u.Role == string(role) {
			return err
		}
		if err := q.SetUserRoleByID(ctx, identitydb.SetUserRoleByIDParams{ID: id, Role: string(role)}); err != nil {
			return err
		}
		return s.audit.Record(ctx, tx, actor.Actor(), "account.role_changed", "account", &id, map[string]any{"from": u.Role, "to": string(role)})
	})
}

// DisplayName returns an account's name, or "" if it no longer exists.
func (s *Service) DisplayName(ctx context.Context, id uuid.UUID) (string, error) {
	u, err := s.q.GetUserByID(ctx, id)
	if db.IsNoRows(err) {
		return "", nil
	}
	return u.DisplayName, err
}
