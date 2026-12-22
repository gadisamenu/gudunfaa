// Package learn holds learner paths (F32): ordered lists of archive items
// picked by reviewers, with progress that signed-in learners can mark.
// Steps point at items; what a reader sees always follows the item's own
// visibility, so a removed or community item drops out of a public path.
package learn

import (
	"context"
	"net/http"
	"regexp"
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
	"hambaa/internal/learn/learndb"
	"hambaa/internal/platform/apperr"
	"hambaa/internal/platform/db"
	"hambaa/internal/platform/httpx"
)

const (
	maxSteps     = 60
	cacheSeconds = 120
)

var (
	slugRe = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)
	levels = map[string]bool{"beginner": true, "intermediate": true, "advanced": true}
)

type Service struct {
	pool    *pgxpool.Pool
	q       *learndb.Queries
	catalog *catalog.Service
	audit   *audit.Service
}

func NewService(pool *pgxpool.Pool, cat *catalog.Service, aud *audit.Service) *Service {
	return &Service{pool: pool, q: learndb.New(pool), catalog: cat, audit: aud}
}

type Path struct {
	ID        uuid.UUID `json:"id"`
	Slug      string    `json:"slug"`
	Title     string    `json:"title"`
	Summary   string    `json:"summary"`
	Level     string    `json:"level"`
	Status    string    `json:"status"`
	Position  int32     `json:"position"`
	Steps     int       `json:"steps"`
	Done      int       `json:"done"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Step struct {
	ID         uuid.UUID `json:"id"`
	Position   int32     `json:"position"`
	ItemType   string    `json:"item_type"`
	ItemID     uuid.UUID `json:"item_id"`
	Collection string    `json:"collection,omitempty"`
	Title      string    `json:"title"`
	Note       string    `json:"note,omitempty"`
	Done       bool      `json:"done"`
}

type PathDetail struct {
	Path
	Items []Step `json:"items"`
}

func toPath(p learndb.LearnPath, steps int) Path {
	return Path{ID: p.ID, Slug: p.Slug, Title: p.Title, Summary: p.Summary, Level: p.Level, Status: p.Status,
		Position: p.Position, Steps: steps, UpdatedAt: p.UpdatedAt}
}

func isEditor(u *identity.User) bool { return u != nil && u.Role.AtLeast(identity.RoleReviewer) }

// Paths lists published paths; editors also see drafts. Step counts are
// what the path holds; Done counts only the viewer's own progress.
func (s *Service) Paths(ctx context.Context, viewer *identity.User) ([]Path, error) {
	rows, err := s.q.ListPaths(ctx, isEditor(viewer))
	if err != nil {
		return nil, err
	}
	out := make([]Path, len(rows))
	ids := make([]uuid.UUID, len(rows))
	for i, r := range rows {
		out[i] = Path{ID: r.ID, Slug: r.Slug, Title: r.Title, Summary: r.Summary, Level: r.Level, Status: r.Status,
			Position: r.Position, Steps: int(r.Steps), UpdatedAt: r.UpdatedAt}
		ids[i] = r.ID
	}
	if viewer == nil || len(rows) == 0 {
		return out, nil
	}
	done, err := s.q.ListDone(ctx, learndb.ListDoneParams{UserID: viewer.ID, PathIds: ids})
	if err != nil {
		return nil, err
	}
	doneSet := make(map[uuid.UUID]bool, len(done))
	for _, d := range done {
		doneSet[d] = true
	}
	for i := range out {
		keys, err := s.q.ListStepKeys(ctx, out[i].ID)
		if err != nil {
			return nil, err
		}
		for _, k := range keys {
			if doneSet[k.ID] {
				out[i].Done++
			}
		}
	}
	return out, nil
}

func (s *Service) Path(ctx context.Context, viewer *identity.User, slug string) (PathDetail, error) {
	p, err := s.q.GetPathBySlug(ctx, slug)
	if db.IsNoRows(err) || (err == nil && p.Status != "published" && !isEditor(viewer)) {
		return PathDetail{}, apperr.NotFoundf("path not found")
	}
	if err != nil {
		return PathDetail{}, err
	}
	steps, err := s.q.ListSteps(ctx, p.ID)
	if err != nil {
		return PathDetail{}, err
	}
	doneSet := map[uuid.UUID]bool{}
	if viewer != nil {
		done, err := s.q.ListDone(ctx, learndb.ListDoneParams{UserID: viewer.ID, PathIds: []uuid.UUID{p.ID}})
		if err != nil {
			return PathDetail{}, err
		}
		for _, d := range done {
			doneSet[d] = true
		}
	}
	out := PathDetail{Path: toPath(p, 0), Items: []Step{}}
	for _, st := range steps {
		visible, err := s.catalog.IsVisible(ctx, viewer, st.ItemType, st.ItemID)
		if err != nil {
			return PathDetail{}, err
		}
		if !visible {
			continue
		}
		info, err := s.catalog.Info(ctx, st.ItemType, st.ItemID)
		if err != nil {
			return PathDetail{}, err
		}
		out.Items = append(out.Items, Step{ID: st.ID, Position: st.Position, ItemType: st.ItemType, ItemID: st.ItemID,
			Collection: info.Collection, Title: info.Title, Note: st.Note, Done: doneSet[st.ID]})
		if doneSet[st.ID] {
			out.Done++
		}
	}
	out.Steps = len(out.Items)
	return out, nil
}

// MarkStep records or clears the learner's progress on one step.
func (s *Service) MarkStep(ctx context.Context, user *identity.User, stepID uuid.UUID, done bool) error {
	st, err := s.q.GetStep(ctx, stepID)
	if db.IsNoRows(err) {
		return apperr.NotFoundf("step not found")
	}
	if err != nil {
		return err
	}
	visible, err := s.catalog.IsVisible(ctx, user, st.ItemType, st.ItemID)
	if err != nil {
		return err
	}
	if !visible {
		return apperr.NotFoundf("step not found")
	}
	if done {
		return s.q.MarkDone(ctx, learndb.MarkDoneParams{UserID: user.ID, StepID: stepID})
	}
	return s.q.UnmarkDone(ctx, learndb.UnmarkDoneParams{UserID: user.ID, StepID: stepID})
}

type StepInput struct {
	ItemType string    `json:"item_type"`
	ItemID   uuid.UUID `json:"item_id"`
	Note     string    `json:"note"`
}

type PathInput struct {
	Slug     string      `json:"slug"`
	Title    string      `json:"title"`
	Summary  string      `json:"summary"`
	Level    string      `json:"level"`
	Status   string      `json:"status"`
	Position int32       `json:"position"`
	Steps    []StepInput `json:"steps"`
}

func (s *Service) validate(ctx context.Context, in *PathInput) error {
	in.Slug, in.Title, in.Summary = strings.TrimSpace(in.Slug), strings.TrimSpace(in.Title), strings.TrimSpace(in.Summary)
	switch {
	case !slugRe.MatchString(in.Slug) || len(in.Slug) > 60:
		return apperr.Invalidf("invalid_slug", "slug must be lowercase letters, digits and hyphens, at most 60")
	case in.Title == "" || utf8.RuneCountInString(in.Title) > 120:
		return apperr.Invalidf("invalid_title", "title must be 1 to 120 characters")
	case utf8.RuneCountInString(in.Summary) > 1000:
		return apperr.Invalidf("invalid_summary", "summary must be at most 1000 characters")
	case !levels[in.Level]:
		return apperr.Invalidf("invalid_level", "level must be beginner, intermediate or advanced")
	case in.Status != "draft" && in.Status != "published":
		return apperr.Invalidf("invalid_status", "status must be draft or published")
	case len(in.Steps) > maxSteps:
		return apperr.Invalidf("too_many_steps", "a path holds at most %d steps", maxSteps)
	}
	seen := map[uuid.UUID]bool{}
	for i := range in.Steps {
		st := &in.Steps[i]
		st.Note = strings.TrimSpace(st.Note)
		if !catalog.ValidItemType(st.ItemType) {
			return apperr.Invalidf("invalid_item_type", "step %d: unknown item type", i+1)
		}
		if seen[st.ItemID] {
			return apperr.Invalidf("duplicate_step", "step %d: this item is already in the path", i+1)
		}
		seen[st.ItemID] = true
		if utf8.RuneCountInString(st.Note) > 500 {
			return apperr.Invalidf("invalid_note", "step %d: note must be at most 500 characters", i+1)
		}
		info, err := s.catalog.Info(ctx, st.ItemType, st.ItemID)
		if err != nil {
			return apperr.Invalidf("item_not_found", "step %d: item not found", i+1)
		}
		// A published path is for everyone, so it may only point at public items.
		if info.Status != "published" || (in.Status == "published" && info.Sharing != catalog.SharingPublic) {
			return apperr.Invalidf("item_not_public", "step %d: only published public items can be in a published path", i+1)
		}
	}
	return nil
}

// Save creates a path (id nil) or replaces one, steps included. Progress on
// steps that stay in the path is kept.
func (s *Service) Save(ctx context.Context, editor *identity.User, id *uuid.UUID, in PathInput) (Path, error) {
	if err := s.validate(ctx, &in); err != nil {
		return Path{}, err
	}
	var out Path
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		var p learndb.LearnPath
		var err error
		action := "learn.path_updated"
		if id == nil {
			action = "learn.path_created"
			newID, err := uuid.NewV7()
			if err != nil {
				return err
			}
			p, err = q.InsertPath(ctx, learndb.InsertPathParams{ID: newID, Slug: in.Slug, Title: in.Title, Summary: in.Summary,
				Level: in.Level, Status: in.Status, Position: in.Position, CreatedBy: &editor.ID})
			if err != nil {
				return err
			}
		} else {
			if _, err := q.GetPathForUpdate(ctx, *id); db.IsNoRows(err) {
				return apperr.NotFoundf("path not found")
			} else if err != nil {
				return err
			}
			p, err = q.UpdatePath(ctx, learndb.UpdatePathParams{ID: *id, Slug: in.Slug, Title: in.Title, Summary: in.Summary,
				Level: in.Level, Status: in.Status, Position: in.Position})
		}
		if db.IsUniqueViolation(err) {
			return apperr.New(apperr.Conflict, "slug_taken", "another path uses this slug")
		}
		if err != nil {
			return err
		}
		keys, err := q.ListStepKeys(ctx, p.ID)
		if err != nil {
			return err
		}
		keep := map[uuid.UUID]bool{}
		for _, st := range in.Steps {
			keep[st.ItemID] = true
		}
		for _, k := range keys {
			if !keep[k.ItemID] {
				if err := q.DeleteStep(ctx, k.ID); err != nil {
					return err
				}
			}
		}
		if err := q.ShiftSteps(ctx, p.ID); err != nil {
			return err
		}
		for i, st := range in.Steps {
			stepID, err := uuid.NewV7()
			if err != nil {
				return err
			}
			if err := q.UpsertStep(ctx, learndb.UpsertStepParams{ID: stepID, PathID: p.ID, Position: int32(i + 1),
				ItemType: st.ItemType, ItemID: st.ItemID, Note: st.Note}); err != nil {
				return err
			}
		}
		out = toPath(p, len(in.Steps))
		return s.audit.Record(ctx, tx, editor.Actor(), action, "learn_path", &p.ID, map[string]any{"slug": p.Slug, "status": p.Status, "steps": len(in.Steps)})
	})
	if db.IsUniqueViolation(err) {
		return Path{}, apperr.New(apperr.Conflict, "slug_taken", "another path uses this slug")
	}
	return out, err
}

func (s *Service) Delete(ctx context.Context, editor *identity.User, id uuid.UUID) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := s.q.WithTx(tx)
		p, err := q.GetPathForUpdate(ctx, id)
		if db.IsNoRows(err) {
			return apperr.NotFoundf("path not found")
		}
		if err != nil {
			return err
		}
		if err := q.DeletePath(ctx, id); err != nil {
			return err
		}
		return s.audit.Record(ctx, tx, editor.Actor(), "learn.path_deleted", "learn_path", &id, map[string]any{"slug": p.Slug})
	})
}

// HandleItemPurged drops steps that point at a purged item (D8).
func (s *Service) HandleItemPurged(ctx context.Context, e events.Event) error {
	_, err := s.q.DeleteStepsForItem(ctx, learndb.DeleteStepsForItemParams{ItemType: e.ItemType, ItemID: e.ItemID})
	return err
}

func (s *Service) Routes(r chi.Router) {
	r.Get("/learn/paths", s.handlePaths)
	r.Get("/learn/paths/{slug}", s.handlePath)
	r.With(identity.RequireRole(identity.RoleContributor)).Post("/learn/steps/{id}/progress", s.handleProgress)
	r.Group(func(r chi.Router) {
		r.Use(identity.RequireRole(identity.RoleReviewer))
		r.Post("/admin/learn/paths", s.handleSave)
		r.Put("/admin/learn/paths/{id}", s.handleSave)
		r.Delete("/admin/learn/paths/{id}", s.handleDelete)
	})
}

func cacheFor(w http.ResponseWriter, r *http.Request) {
	if identity.UserFrom(r.Context()) == nil {
		httpx.CachePublic(w, cacheSeconds)
	} else {
		httpx.NoStore(w)
	}
}

func (s *Service) handlePaths(w http.ResponseWriter, r *http.Request) {
	paths, err := s.Paths(r.Context(), identity.UserFrom(r.Context()))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	cacheFor(w, r)
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": paths})
}

func (s *Service) handlePath(w http.ResponseWriter, r *http.Request) {
	p, err := s.Path(r.Context(), identity.UserFrom(r.Context()), chi.URLParam(r, "slug"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	cacheFor(w, r)
	httpx.WriteJSON(w, http.StatusOK, p)
}

func (s *Service) handleProgress(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, apperr.NotFoundf("step not found"))
		return
	}
	var in struct {
		Done bool `json:"done"`
	}
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if err := s.MarkStep(r.Context(), identity.UserFrom(r.Context()), id, in.Done); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Service) handleSave(w http.ResponseWriter, r *http.Request) {
	var id *uuid.UUID
	if raw := chi.URLParam(r, "id"); raw != "" {
		parsed, err := uuid.Parse(raw)
		if err != nil {
			httpx.WriteError(w, r, apperr.NotFoundf("path not found"))
			return
		}
		id = &parsed
	}
	var in PathInput
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	p, err := s.Save(r.Context(), identity.UserFrom(r.Context()), id, in)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.NoStore(w)
	status := http.StatusOK
	if id == nil {
		status = http.StatusCreated
	}
	httpx.WriteJSON(w, status, p)
}

func (s *Service) handleDelete(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, apperr.NotFoundf("path not found"))
		return
	}
	if err := s.Delete(r.Context(), identity.UserFrom(r.Context()), id); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
