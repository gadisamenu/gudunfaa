// Package moderation handles reports about content and accounts, and shows
// the audit log to admins (F19). Hiding content still goes through removal
// requests (D8), and blocking through account management, so every path
// to take something down keeps its own rules.
package moderation

import (
	"context"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"hambaa/internal/audit"
	"hambaa/internal/catalog"
	"hambaa/internal/events"
	"hambaa/internal/identity"
	"hambaa/internal/moderation/moderationdb"
	"hambaa/internal/platform/apperr"
	"hambaa/internal/platform/cursor"
	"hambaa/internal/platform/db"
	"hambaa/internal/platform/httpx"
)

var reasons = map[string]bool{"wrong": true, "offensive": true, "sensitive": true, "copyright": true, "spam": true, "other": true}

type Service struct {
	pool     *pgxpool.Pool
	q        *moderationdb.Queries
	catalog  *catalog.Service
	identity *identity.Service
	audit    *audit.Service
}

func NewService(pool *pgxpool.Pool, cat *catalog.Service, id *identity.Service, aud *audit.Service) *Service {
	return &Service{pool: pool, q: moderationdb.New(pool), catalog: cat, identity: id, audit: aud}
}

type ReportInput struct {
	ItemType string     `json:"item_type"`
	ItemID   *uuid.UUID `json:"item_id"`
	UserID   *uuid.UUID `json:"user_id"`
	Reason   string     `json:"reason"`
	Details  string     `json:"details"`
}

type Report struct {
	ID             uuid.UUID  `json:"id"`
	ItemType       *string    `json:"item_type,omitempty"`
	ItemID         *uuid.UUID `json:"item_id,omitempty"`
	ItemTitle      string     `json:"item_title,omitempty"`
	ItemCollection string     `json:"item_collection,omitempty"`
	ItemStatus     string     `json:"item_status,omitempty"`
	ReportedUserID *uuid.UUID `json:"reported_user_id,omitempty"`
	ReportedUser   string     `json:"reported_user,omitempty"`
	Reason         string     `json:"reason"`
	Details        *string    `json:"details,omitempty"`
	ReportedBy     uuid.UUID  `json:"reported_by"`
	Status         string     `json:"status"`
	ResolutionNote *string    `json:"resolution_note,omitempty"`
	HandledAt      *time.Time `json:"handled_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
}

func (s *Service) toReport(ctx context.Context, r moderationdb.ModerationReport) Report {
	out := Report{
		ID: r.ID, ItemType: r.ItemType, ItemID: r.ItemID, ReportedUserID: r.ReportedUserID, Reason: r.Reason,
		Details: r.Details, ReportedBy: r.ReportedBy, Status: r.Status, ResolutionNote: r.ResolutionNote,
		HandledAt: r.HandledAt, CreatedAt: r.CreatedAt,
	}
	if r.ItemType != nil && r.ItemID != nil {
		if info, err := s.catalog.Info(ctx, *r.ItemType, *r.ItemID); err == nil {
			out.ItemTitle, out.ItemCollection, out.ItemStatus = info.Title, info.Collection, info.Status
		} else {
			out.ItemStatus = "removed"
		}
	}
	if r.ReportedUserID != nil {
		out.ReportedUser, _ = s.identity.DisplayName(ctx, *r.ReportedUserID)
	}
	return out
}

// Report records a report from a signed-in user about an item they can see
// or about an account.
func (s *Service) Report(ctx context.Context, user *identity.User, in ReportInput) (Report, error) {
	if !reasons[in.Reason] {
		return Report{}, apperr.Invalidf("invalid_reason", "reason must be wrong, offensive, sensitive, copyright, spam or other")
	}
	in.Details = strings.TrimSpace(in.Details)
	if utf8.RuneCountInString(in.Details) > 2000 {
		return Report{}, apperr.Invalidf("invalid_details", "details must be at most 2000 characters")
	}
	var itemType *string
	switch {
	case in.ItemID != nil:
		if !catalog.ValidItemType(in.ItemType) {
			return Report{}, apperr.Invalidf("invalid_item_type", "unknown item type")
		}
		visible, err := s.catalog.IsVisible(ctx, user, in.ItemType, *in.ItemID)
		if err != nil {
			return Report{}, err
		}
		if !visible {
			return Report{}, apperr.NotFoundf("not found")
		}
		itemType = &in.ItemType
	case in.UserID != nil:
		name, err := s.identity.DisplayName(ctx, *in.UserID)
		if err != nil {
			return Report{}, err
		}
		if name == "" {
			return Report{}, apperr.NotFoundf("account not found")
		}
	default:
		return Report{}, apperr.Invalidf("target_required", "report an item or an account")
	}
	var details *string
	if in.Details != "" {
		details = &in.Details
	}
	id, err := uuid.NewV7()
	if err != nil {
		return Report{}, err
	}
	row, err := s.q.InsertReport(ctx, moderationdb.InsertReportParams{
		ID: id, ItemType: itemType, ItemID: in.ItemID, ReportedUserID: in.UserID, Reason: in.Reason, Details: details, ReportedBy: user.ID,
	})
	if db.IsUniqueViolation(err) {
		return Report{}, apperr.New(apperr.Conflict, "already_reported", "you have already reported this; it is waiting for an admin")
	}
	if err != nil {
		return Report{}, err
	}
	return s.toReport(ctx, row), nil
}

const pageSize = 20

func (s *Service) List(ctx context.Context, status, cur string) ([]Report, string, int, error) {
	if status != "open" && status != "resolved" && status != "dismissed" {
		return nil, "", 0, apperr.Invalidf("invalid_status", "status must be open, resolved or dismissed")
	}
	afterAt, afterID, err := cursor.Decode(cur)
	if err != nil {
		return nil, "", 0, err
	}
	rows, err := s.q.ListReports(ctx, moderationdb.ListReportsParams{Status: status, AfterAt: afterAt, AfterID: afterID, Lim: pageSize + 1})
	if err != nil {
		return nil, "", 0, err
	}
	open, err := s.q.CountOpenReports(ctx)
	if err != nil {
		return nil, "", 0, err
	}
	next := ""
	if len(rows) > pageSize {
		rows = rows[:pageSize]
		last := rows[len(rows)-1]
		next = cursor.Encode(last.CreatedAt, last.ID)
	}
	out := make([]Report, len(rows))
	for i, r := range rows {
		out[i] = s.toReport(ctx, r)
	}
	return out, next, int(open), nil
}

type DecisionInput struct {
	Action string `json:"action"` // resolve | dismiss
	Note   string `json:"note"`
}

func (s *Service) Decide(ctx context.Context, admin *identity.User, id uuid.UUID, in DecisionInput) error {
	status := map[string]string{"resolve": "resolved", "dismiss": "dismissed"}[in.Action]
	if status == "" {
		return apperr.Invalidf("invalid_action", "action must be resolve or dismiss")
	}
	in.Note = strings.TrimSpace(in.Note)
	if in.Note == "" {
		return apperr.Invalidf("note_required", "say what was done in a note")
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		r, err := q.GetReportForUpdate(ctx, id)
		if db.IsNoRows(err) {
			return apperr.NotFoundf("report not found")
		}
		if err != nil {
			return err
		}
		if r.Status != "open" {
			return apperr.New(apperr.Conflict, "not_open", "this report was already handled")
		}
		if err := q.HandleReport(ctx, moderationdb.HandleReportParams{ID: id, Status: status, ResolutionNote: &in.Note, HandledBy: &admin.ID}); err != nil {
			return err
		}
		itemType, itemID := "", r.ItemID
		if r.ItemType != nil {
			itemType = *r.ItemType
		} else if r.ReportedUserID != nil {
			itemType, itemID = "account", r.ReportedUserID
		}
		return s.audit.Record(ctx, tx, admin.Actor(), "report."+in.Action, itemType, itemID, map[string]any{"report_id": id, "reason": r.Reason})
	})
}

// AuditEntry adds the item's current title, when it still exists.
type AuditEntry struct {
	audit.Entry
	ItemTitle      string `json:"item_title,omitempty"`
	ItemCollection string `json:"item_collection,omitempty"`
}

func (s *Service) Audit(ctx context.Context, action, cur string) ([]AuditEntry, string, error) {
	rows, next, err := s.audit.List(ctx, action, cur)
	if err != nil {
		return nil, "", err
	}
	out := make([]AuditEntry, len(rows))
	for i, e := range rows {
		out[i] = AuditEntry{Entry: e}
		if e.ItemType != nil && e.ItemID != nil && catalog.ValidItemType(*e.ItemType) {
			if info, err := s.catalog.Info(ctx, *e.ItemType, *e.ItemID); err == nil {
				out[i].ItemTitle, out[i].ItemCollection = info.Title, info.Collection
			}
		}
	}
	return out, next, nil
}

// HandleItemPurged drops report details about a purged item (D8).
func (s *Service) HandleItemPurged(ctx context.Context, e events.Event) error {
	_, err := s.q.ScrubReportsForItem(ctx, &e.ItemID)
	return err
}

func (s *Service) Routes(r chi.Router) {
	r.With(identity.RequireRole(identity.RoleContributor), httpx.RateLimit(5, 10)).Post("/reports", s.handleReport)
	r.Group(func(r chi.Router) {
		r.Use(identity.RequireRole(identity.RoleAdmin))
		r.Get("/admin/reports", s.handleList)
		r.Post("/admin/reports/{id}/decision", s.handleDecide)
		r.Get("/admin/audit", s.handleAudit)
	})
}

func (s *Service) handleReport(w http.ResponseWriter, r *http.Request) {
	var in ReportInput
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	rep, err := s.Report(r.Context(), identity.UserFrom(r.Context()), in)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.NoStore(w)
	httpx.WriteJSON(w, http.StatusCreated, rep)
}

func (s *Service) handleList(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	if status == "" {
		status = "open"
	}
	items, next, open, err := s.List(r.Context(), status, r.URL.Query().Get("cursor"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.NoStore(w)
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": items, "next_cursor": next, "open": open})
}

func (s *Service) handleDecide(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, apperr.NotFoundf("report not found"))
		return
	}
	var in DecisionInput
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if err := s.Decide(r.Context(), identity.UserFrom(r.Context()), id, in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Service) handleAudit(w http.ResponseWriter, r *http.Request) {
	items, next, err := s.Audit(r.Context(), r.URL.Query().Get("action"), r.URL.Query().Get("cursor"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.NoStore(w)
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": items, "next_cursor": next})
}
