package exports

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"hambaa/internal/identity"
	"hambaa/internal/platform/apperr"
	"hambaa/internal/platform/httpx"
	"hambaa/internal/platform/storage"
)

// Routes for backups and exports. Downloads can be large, so these are
// mounted outside the API's request timeout.
func (s *Service) Routes(r chi.Router) {
	r.Get("/exports/public", s.handlePublic)
	r.Group(func(r chi.Router) {
		r.Use(identity.RequireRole(identity.RoleAdmin))
		r.Get("/admin/backups", s.handleList("backup"))
		r.Post("/admin/backups", s.handleStart("backup"))
		r.Get("/admin/exports", s.handleList("export"))
		r.Post("/admin/exports", s.handleStart("export"))
		r.Get("/admin/exports/{id}/download", s.handleDownload)
	})
}

func (s *Service) handleList(kind string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		runs, err := s.List(r.Context(), kind)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		httpx.NoStore(w)
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": runs})
	}
}

func (s *Service) handleStart(kind string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Scope string `json:"scope"`
		}
		if kind == "export" {
			if err := httpx.Decode(w, r, &in); err != nil {
				httpx.WriteError(w, r, err)
				return
			}
		}
		run, err := s.Start(r.Context(), identity.UserFrom(r.Context()), kind, in.Scope)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		httpx.NoStore(w)
		httpx.WriteJSON(w, http.StatusAccepted, run)
	}
}

func serveFile(w http.ResponseWriter, r *http.Request, name, contentType string, obj storage.Object) {
	defer obj.Close()
	_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(2 * time.Hour))
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	http.ServeContent(w, r, name, obj.ModTime(), obj)
}

func (s *Service) handleDownload(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, apperr.NotFoundf("not found"))
		return
	}
	run, obj, err := s.Open(r.Context(), id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.NoStore(w)
	name := "archive-" + run.CreatedAt.UTC().Format("2006-01-02")
	if run.Kind == "backup" {
		serveFile(w, r, name+".dump", "application/octet-stream", obj)
		return
	}
	serveFile(w, r, name+"-"+*run.Scope+".tar.gz", "application/gzip", obj)
}

func (s *Service) handlePublic(w http.ResponseWriter, r *http.Request) {
	run, obj, err := s.LatestPublic(r.Context())
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.CachePublic(w, 3600)
	serveFile(w, r, "oromo-archive-open-data-"+run.CreatedAt.UTC().Format("2006-01-02")+".tar.gz", "application/gzip", obj)
}
