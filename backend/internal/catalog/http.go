package catalog

import (
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"hambaa/internal/archive"
	"hambaa/internal/identity"
	"hambaa/internal/platform/apperr"
	"hambaa/internal/platform/httpx"
)

// CDN lifetimes for anonymous responses. Changes purge entry pages through
// events, so entries can be cached longer than search results.
const (
	entryCacheSeconds  = 3600
	listCacheSeconds   = 120
	regionCacheSeconds = 3600
)

type Handler struct {
	svc     *Service
	archive *archive.Service
}

func NewHandler(svc *Service, arch *archive.Service) *Handler {
	return &Handler{svc: svc, archive: arch}
}

func (h *Handler) Routes(r chi.Router) {
	r.Get("/regions", h.handleRegions)
	r.Get("/entries", h.handleList)
	r.Get("/entries/{id}", h.handleGet)
	r.With(identity.RequireRole(identity.RoleReviewer)).Get("/entries/{id}/history", h.handleHistory)
	r.With(identity.RequireRole(identity.RoleReviewer)).Get("/review/entries/{id}", h.handleGetAny)
	r.With(identity.RequireRole(identity.RoleAdmin)).Post("/admin/entries", h.handleCreate)

	r.Get("/entries/{id}/used-in", h.handleUsedIn)
	r.Get("/proverbs", h.handleListProverbs)
	r.Get("/proverbs/{id}", h.handleGetProverb)
	r.With(identity.RequireRole(identity.RoleReviewer)).Get("/proverbs/{id}/history", h.handleProverbHistory)
	r.With(identity.RequireRole(identity.RoleReviewer)).Get("/review/proverbs/{id}", h.handleGetProverbAny)

	r.Get("/works", h.handleListWorks)
	r.Get("/works/{id}", h.handleGetWork)
	r.With(identity.RequireRole(identity.RoleReviewer)).Get("/works/{id}/history", h.historyHandler(ItemWork))
	r.With(identity.RequireRole(identity.RoleReviewer)).Get("/review/works/{id}", h.handleGetWorkAny)

	r.With(identity.RequireRole(identity.RoleAdmin)).Post("/admin/regions", h.handleRegionWrite(false))
	r.With(identity.RequireRole(identity.RoleAdmin)).Put("/admin/regions/{id}", h.handleRegionWrite(true))
	r.Get("/search", h.handleSearchAll)

	r.Get("/daily", h.handleDaily)
	r.Get("/stats", h.handleStats)
	r.Get("/map", h.handleMap)
}

// cacheFor marks responses cacheable only for anonymous visitors; anything
// tied to a signed-in user may include community content and stays private.
func cacheFor(w http.ResponseWriter, r *http.Request, seconds int) {
	if identity.UserFrom(r.Context()) == nil {
		httpx.CachePublic(w, seconds)
	} else {
		httpx.NoStore(w)
	}
}

func (h *Handler) handleRegions(w http.ResponseWriter, r *http.Request) {
	regions, _, err := h.svc.Regions(r.Context())
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.CachePublic(w, regionCacheSeconds)
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"regions": regions})
}

func (h *Handler) handleList(w http.ResponseWriter, r *http.Request) {
	viewer := identity.UserFrom(r.Context())
	if q := r.URL.Query().Get("q"); q != "" {
		page := 1
		if p := r.URL.Query().Get("page"); p != "" {
			var err error
			if page, err = strconv.Atoi(p); err != nil {
				httpx.WriteError(w, r, apperr.Invalidf("invalid_page", "page must be a number"))
				return
			}
		}
		items, more, err := h.svc.Search(r.Context(), viewer, q, page)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		cacheFor(w, r, listCacheSeconds)
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": items, "page": page, "has_more": more})
		return
	}

	items, next, err := h.svc.Browse(r.Context(), viewer, listFilter(r))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	cacheFor(w, r, listCacheSeconds)
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": items, "next_cursor": next})
}

func entryID(r *http.Request) (uuid.UUID, error) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		return uuid.Nil, apperr.NotFoundf("entry not found")
	}
	return id, nil
}

func (h *Handler) handleGet(w http.ResponseWriter, r *http.Request) {
	id, err := entryID(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	entry, err := h.svc.Get(r.Context(), identity.UserFrom(r.Context()), id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	cacheFor(w, r, entryCacheSeconds)
	httpx.WriteJSON(w, http.StatusOK, entry)
}

func (h *Handler) handleHistory(w http.ResponseWriter, r *http.Request) {
	id, err := entryID(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	revisions, err := h.archive.List(r.Context(), ItemType, id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.NoStore(w)
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"revisions": revisions})
}

func (h *Handler) handleCreate(w http.ResponseWriter, r *http.Request) {
	var in EntryInput
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	entry, err := h.svc.Create(r.Context(), identity.UserFrom(r.Context()), in)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.NoStore(w)
	httpx.WriteJSON(w, http.StatusCreated, entry)
}

// handleGetAny lets reviewers see hidden entries, e.g. when deciding on removal.
func (h *Handler) handleGetAny(w http.ResponseWriter, r *http.Request) {
	id, err := entryID(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	entry, err := h.svc.GetAny(r.Context(), id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.NoStore(w)
	httpx.WriteJSON(w, http.StatusOK, entry)
}

func listFilter(r *http.Request) ListFilter {
	q := r.URL.Query()
	return ListFilter{Cursor: q.Get("cursor"), From: q.Get("from"), Region: q.Get("region")}
}

func pageParam(r *http.Request) (int, error) {
	p := r.URL.Query().Get("page")
	if p == "" {
		return 1, nil
	}
	page, err := strconv.Atoi(p)
	if err != nil {
		return 0, apperr.Invalidf("invalid_page", "page must be a number")
	}
	return page, nil
}

func (h *Handler) handleListProverbs(w http.ResponseWriter, r *http.Request) {
	viewer := identity.UserFrom(r.Context())
	if q := r.URL.Query().Get("q"); q != "" {
		page, err := pageParam(r)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		items, more, err := h.svc.SearchProverbs(r.Context(), viewer, q, page)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		cacheFor(w, r, listCacheSeconds)
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": items, "page": page, "has_more": more})
		return
	}
	items, next, err := h.svc.BrowseProverbs(r.Context(), viewer, listFilter(r))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	cacheFor(w, r, listCacheSeconds)
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": items, "next_cursor": next})
}

func (h *Handler) handleGetProverb(w http.ResponseWriter, r *http.Request) {
	id, err := entryID(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	p, err := h.svc.GetProverb(r.Context(), identity.UserFrom(r.Context()), id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	// Shorter than entries: word links change when the dictionary grows.
	cacheFor(w, r, listCacheSeconds*5)
	httpx.WriteJSON(w, http.StatusOK, p)
}

func (h *Handler) handleGetProverbAny(w http.ResponseWriter, r *http.Request) {
	id, err := entryID(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	p, err := h.svc.GetProverbAny(r.Context(), identity.UserFrom(r.Context()), id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.NoStore(w)
	httpx.WriteJSON(w, http.StatusOK, p)
}

func (h *Handler) handleProverbHistory(w http.ResponseWriter, r *http.Request) {
	id, err := entryID(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	revisions, err := h.archive.List(r.Context(), ItemProverb, id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.NoStore(w)
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"revisions": revisions})
}

// handleUsedIn lists proverbs that use an entry's word (F7).
func (h *Handler) handleUsedIn(w http.ResponseWriter, r *http.Request) {
	id, err := entryID(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	viewer := identity.UserFrom(r.Context())
	visible, err := h.svc.IsVisible(r.Context(), viewer, ItemType, id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if !visible {
		httpx.WriteError(w, r, apperr.NotFoundf("entry not found"))
		return
	}
	proverbs, err := h.svc.ProverbsUsing(r.Context(), viewer, id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	works, err := h.svc.WorksUsing(r.Context(), viewer, id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	cacheFor(w, r, listCacheSeconds)
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"proverbs": proverbs, "works": works})
}

func (h *Handler) historyHandler(itemType string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := entryID(r)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		revisions, err := h.archive.List(r.Context(), itemType, id)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		httpx.NoStore(w)
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"revisions": revisions})
	}
}

// handleListWorks browses one collection A–Z, or searches one or all collections.
func (h *Handler) handleListWorks(w http.ResponseWriter, r *http.Request) {
	viewer := identity.UserFrom(r.Context())
	collection := r.URL.Query().Get("collection")
	if q := r.URL.Query().Get("q"); q != "" {
		page, err := pageParam(r)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		items, more, err := h.svc.SearchWorks(r.Context(), viewer, collection, q, page)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		cacheFor(w, r, listCacheSeconds)
		httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": items, "page": page, "has_more": more})
		return
	}
	items, next, err := h.svc.BrowseWorks(r.Context(), viewer, collection, listFilter(r))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	cacheFor(w, r, listCacheSeconds)
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": items, "next_cursor": next})
}

func (h *Handler) handleGetWork(w http.ResponseWriter, r *http.Request) {
	id, err := entryID(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	work, err := h.svc.GetWork(r.Context(), identity.UserFrom(r.Context()), id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	cacheFor(w, r, listCacheSeconds*5)
	httpx.WriteJSON(w, http.StatusOK, work)
}

func (h *Handler) handleGetWorkAny(w http.ResponseWriter, r *http.Request) {
	id, err := entryID(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	work, err := h.svc.GetWorkAny(r.Context(), identity.UserFrom(r.Context()), id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.NoStore(w)
	httpx.WriteJSON(w, http.StatusOK, work)
}

func (h *Handler) handleDaily(w http.ResponseWriter, r *http.Request) {
	d, err := h.svc.Daily(r.Context(), time.Now())
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.CachePublic(w, listCacheSeconds*5)
	httpx.WriteJSON(w, http.StatusOK, d)
}

func (h *Handler) handleStats(w http.ResponseWriter, r *http.Request) {
	counts, err := h.svc.Counts(r.Context())
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.CachePublic(w, listCacheSeconds*5)
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"counts": counts})
}

func (h *Handler) handleMap(w http.ResponseWriter, r *http.Request) {
	points, err := h.svc.MappedWorks(r.Context(), identity.UserFrom(r.Context()))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	cacheFor(w, r, listCacheSeconds*5)
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"points": points})
}

func (h *Handler) handleRegionWrite(update bool) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var in RegionInput
		if err := httpx.Decode(w, r, &in); err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		actor := identity.UserFrom(r.Context())
		var err error
		if update {
			in.ID = chi.URLParam(r, "id")
			err = h.svc.UpdateRegion(r.Context(), actor, in)
		} else {
			err = h.svc.CreateRegion(r.Context(), actor, in)
		}
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

// handleSearchAll searches every collection at once (F20): the first page of
// each, so the reader sees where matches are and can open one collection.
func (h *Handler) handleSearchAll(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	viewer := identity.UserFrom(r.Context())
	entries, moreEntries, err := h.svc.Search(r.Context(), viewer, q, 1)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	proverbs, moreProverbs, err := h.svc.SearchProverbs(r.Context(), viewer, q, 1)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	works, moreWorks, err := h.svc.SearchWorks(r.Context(), viewer, "", q, 1)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	cacheFor(w, r, listCacheSeconds)
	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"entries": entries, "proverbs": proverbs, "works": works,
		"more": map[string]bool{"entries": moreEntries, "proverbs": moreProverbs, "works": moreWorks},
	})
}
