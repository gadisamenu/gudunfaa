package contributions

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"hambaa/internal/identity"
	"hambaa/internal/platform/apperr"
	"hambaa/internal/platform/httpx"
)

func (s *Service) Routes(r chi.Router) {
	r.Group(func(r chi.Router) {
		r.Use(identity.RequireRole(identity.RoleContributor))
		r.Post("/contributions", s.handleSubmit)
		r.Get("/contributions/mine", s.handleMine)
		r.Get("/contributions/{id}", s.handleGet)
		r.Put("/contributions/{id}", s.handleResubmit)
		r.Post("/contributions/{id}/withdraw", s.handleWithdraw)
	})
	r.Group(func(r chi.Router) {
		r.Use(identity.RequireRole(identity.RoleReviewer))
		r.Get("/review/submissions", s.handleQueue)
		r.Get("/review/submissions/counts", s.handleCounts)
		r.Post("/review/submissions/{id}/decision", s.handleDecide)
	})
}

func pathID(r *http.Request) (uuid.UUID, error) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		return uuid.Nil, apperr.NotFoundf("contribution not found")
	}
	return id, nil
}

func respond(w http.ResponseWriter, r *http.Request, status int, v any, err error) {
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.NoStore(w)
	if v == nil {
		w.WriteHeader(status)
		return
	}
	httpx.WriteJSON(w, status, v)
}

func (s *Service) handleSubmit(w http.ResponseWriter, r *http.Request) {
	var in SubmitInput
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	sub, err := s.Submit(r.Context(), identity.UserFrom(r.Context()), in)
	respond(w, r, http.StatusCreated, sub, err)
}

func (s *Service) handleMine(w http.ResponseWriter, r *http.Request) {
	items, err := s.Mine(r.Context(), identity.UserFrom(r.Context()))
	respond(w, r, http.StatusOK, map[string]any{"items": items}, err)
}

func (s *Service) handleGet(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	sub, err := s.Get(r.Context(), identity.UserFrom(r.Context()), id)
	respond(w, r, http.StatusOK, sub, err)
}

func (s *Service) handleResubmit(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var in SubmitInput
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	sub, err := s.Resubmit(r.Context(), identity.UserFrom(r.Context()), id, in)
	respond(w, r, http.StatusOK, sub, err)
}

func (s *Service) handleWithdraw(w http.ResponseWriter, r *http.Request) {
	id, err := pathID(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	err = s.Withdraw(r.Context(), identity.UserFrom(r.Context()), id)
	respond(w, r, http.StatusNoContent, nil, err)
}

func (s *Service) handleQueue(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	if status == "" {
		status = "pending"
	}
	items, next, err := s.Queue(r.Context(), status, r.URL.Query().Get("cursor"))
	respond(w, r, http.StatusOK, map[string]any{"items": items, "next_cursor": next}, err)
}

func (s *Service) handleDecide(w http.ResponseWriter, r *http.Request) {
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
	sub, err := s.Decide(r.Context(), identity.UserFrom(r.Context()), id, in)
	respond(w, r, http.StatusOK, sub, err)
}

func (s *Service) handleCounts(w http.ResponseWriter, r *http.Request) {
	rows, err := s.q.CountSubmissionsByStatus(r.Context())
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	counts := map[string]int{}
	for st := range statuses {
		counts[st] = 0
	}
	for _, row := range rows {
		counts[row.Status] = int(row.N)
	}
	httpx.NoStore(w)
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"counts": counts})
}
