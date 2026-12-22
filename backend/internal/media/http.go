package media

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"hambaa/internal/catalog"
	"hambaa/internal/identity"
	"hambaa/internal/platform/apperr"
	"hambaa/internal/platform/httpx"
)

var itemPaths = map[string]string{"/entries": catalog.ItemType, "/proverbs": catalog.ItemProverb, "/works": catalog.ItemWork}

// Routes registers media endpoints. They are mounted outside the API's
// request timeout: uploads on slow connections and long recordings take
// longer than ordinary requests, so each handler sets its own deadlines.
func (s *Service) Routes(r chi.Router) {
	r.With(identity.RequireRole(identity.RoleContributor), httpx.RateLimit(20, 5)).Post("/media", s.handleUpload)
	r.Get("/media/{id}", s.handleGet)
	r.Get("/media/{id}/audio", s.handleAudio)
	for path, itemType := range itemPaths {
		r.Get(path+"/{id}/media", s.handleForItem(itemType))
	}
}

func mediaID(r *http.Request) (uuid.UUID, error) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		return uuid.Nil, apperr.NotFoundf("not found")
	}
	return id, nil
}

func (s *Service) handleUpload(w http.ResponseWriter, r *http.Request) {
	rc := http.NewResponseController(w)
	_ = rc.SetReadDeadline(time.Now().Add(20 * time.Minute))
	_ = rc.SetWriteDeadline(time.Now().Add(21 * time.Minute))
	r.Body = http.MaxBytesReader(w, r.Body, MaxUploadBytes+1<<20)
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		httpx.WriteError(w, r, apperr.Invalidf("invalid_file", "a recording must be under %d MB", MaxUploadBytes>>20))
		return
	}
	defer r.MultipartForm.RemoveAll()
	file, header, err := r.FormFile("file")
	if err != nil {
		httpx.WriteError(w, r, apperr.Invalidf("file_required", "choose a recording to upload"))
		return
	}
	defer file.Close()
	in := UploadInput{
		Title: r.FormValue("title"), SpeakerMode: r.FormValue("speaker_mode"), SpeakerName: r.FormValue("speaker_name"),
		RegionID: r.FormValue("region_id"), ConsentMethod: r.FormValue("consent_method"), ConsentDate: r.FormValue("consent_date"),
	}
	rec, err := s.Upload(r.Context(), identity.UserFrom(r.Context()), file, header.Size, header.Header.Get("Content-Type"), in)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.NoStore(w)
	httpx.WriteJSON(w, http.StatusCreated, rec)
}

func (s *Service) handleGet(w http.ResponseWriter, r *http.Request) {
	id, err := mediaID(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	rec, err := s.Get(r.Context(), identity.UserFrom(r.Context()), id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.NoStore(w)
	httpx.WriteJSON(w, http.StatusOK, rec)
}

// handleAudio streams a recording with range requests, so players can seek
// and resume on unreliable connections.
func (s *Service) handleAudio(w http.ResponseWriter, r *http.Request) {
	id, err := mediaID(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	obj, public, err := s.Open(r.Context(), identity.UserFrom(r.Context()), id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	defer obj.Close()
	_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(3 * time.Hour))
	if public {
		// Files never change; removal purges the URL from the CDN.
		httpx.CachePublic(w, 86400)
	} else {
		w.Header().Set("Cache-Control", "private, max-age=300")
	}
	w.Header().Set("Content-Type", "audio/mp4")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, "", obj.ModTime(), obj)
}

func (s *Service) handleForItem(itemType string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := mediaID(r)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		viewer := identity.UserFrom(r.Context())
		recs, err := s.ForItem(r.Context(), viewer, itemType, id)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		if viewer == nil {
			httpx.CachePublic(w, 300)
		} else {
			httpx.NoStore(w)
		}
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": recs})
	}
}
