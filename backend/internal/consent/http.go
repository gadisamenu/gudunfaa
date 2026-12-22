package consent

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/riverqueue/river"

	"hambaa/internal/catalog"
	"hambaa/internal/identity"
	"hambaa/internal/platform/apperr"
	"hambaa/internal/platform/httpx"
)

// itemPaths maps URL collections to catalog item types; every item type
// gets the same credits, sharing and removal endpoints.
var itemPaths = map[string]string{"/entries": catalog.ItemType, "/proverbs": catalog.ItemProverb, "/works": catalog.ItemWork}

func (s *Service) Routes(r chi.Router) {
	for path, itemType := range itemPaths {
		r.Get(path+"/{id}/credits", s.handleCredits(itemType))
		r.Get(path+"/{id}/versions", s.handleHistory(itemType))
		r.Group(func(r chi.Router) {
			r.Use(identity.RequireRole(identity.RoleContributor))
			r.Post(path+"/{id}/sharing", s.handleSharing(itemType))
			r.Post(path+"/{id}/removal-requests", s.handleRequestRemoval(itemType))
		})
	}
	r.Group(func(r chi.Router) {
		r.Use(identity.RequireRole(identity.RoleReviewer))
		r.Get("/review/removals", s.handleListRemovals)
		r.Get("/review/removals/counts", s.handleRemovalCounts)
		r.Post("/review/removals/{id}/decision", s.handleDecideRemoval)
	})
}

func pathID(r *http.Request) (uuid.UUID, error) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		return uuid.Nil, apperr.NotFoundf("not found")
	}
	return id, nil
}

func (s *Service) handleCredits(itemType string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := pathID(r)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		viewer := identity.UserFrom(r.Context())
		credits, err := s.Credits(r.Context(), viewer, itemType, id)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		if viewer == nil {
			httpx.CachePublic(w, 3600)
		} else {
			httpx.NoStore(w)
		}
		httpx.WriteJSON(w, http.StatusOK, credits)
	}
}

func (s *Service) handleSharing(itemType string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := pathID(r)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		var in struct {
			Sharing catalog.Sharing `json:"sharing"`
		}
		if err := httpx.Decode(w, r, &in); err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		if err := s.ChangeSharing(r.Context(), identity.UserFrom(r.Context()), itemType, id, in.Sharing); err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

func (s *Service) handleRequestRemoval(itemType string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := pathID(r)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		var in RemovalInput
		if err := httpx.Decode(w, r, &in); err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		removal, err := s.RequestRemoval(r.Context(), identity.UserFrom(r.Context()), itemType, id, in)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		httpx.NoStore(w)
		httpx.WriteJSON(w, http.StatusCreated, removal)
	}
}

func (s *Service) handleListRemovals(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	if status == "" {
		status = "open"
	}
	items, next, err := s.ListRemovals(r.Context(), status, r.URL.Query().Get("cursor"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.NoStore(w)
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": items, "next_cursor": next})
}

func (s *Service) handleDecideRemoval(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var in DecisionInput
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	removal, err := s.DecideRemoval(r.Context(), identity.UserFrom(r.Context()), id, in)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.NoStore(w)
	httpx.WriteJSON(w, http.StatusOK, removal)
}

type purgeArgs struct{}

func (purgeArgs) Kind() string { return "consent_purge_hidden" }

type purgeWorker struct {
	river.WorkerDefaults[purgeArgs]
	svc *Service
}

func (w *purgeWorker) Work(ctx context.Context, _ *river.Job[purgeArgs]) error {
	n, err := w.svc.PurgeDue(ctx)
	if n > 0 {
		slog.InfoContext(ctx, "hidden items purged", "count", n)
	}
	return err
}

func (s *Service) RegisterWorkers(w *river.Workers) {
	river.AddWorker(w, &purgeWorker{svc: s})
}

func (s *Service) PeriodicJobs() []*river.PeriodicJob {
	return []*river.PeriodicJob{
		river.NewPeriodicJob(river.PeriodicInterval(time.Hour), func() (river.JobArgs, *river.InsertOpts) {
			return purgeArgs{}, nil
		}, &river.PeriodicJobOpts{RunOnStart: true}),
	}
}

func (s *Service) handleHistory(itemType string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := pathID(r)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		viewer := identity.UserFrom(r.Context())
		versions, err := s.History(r.Context(), viewer, itemType, id)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		if viewer == nil {
			httpx.CachePublic(w, 300)
		} else {
			httpx.NoStore(w)
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"versions": versions})
	}
}

func (s *Service) handleRemovalCounts(w http.ResponseWriter, r *http.Request) {
	rows, err := s.q.CountRemovalsByStatus(r.Context())
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	counts := map[string]int{"open": 0, "hidden": 0}
	for _, row := range rows {
		counts[row.Status] = int(row.N)
	}
	httpx.NoStore(w)
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"counts": counts})
}
