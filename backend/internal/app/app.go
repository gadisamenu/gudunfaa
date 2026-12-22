// Package app wires modules together. The API and worker processes build the
// same App, so both know every event subscriber and job kind.
package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"hambaa/internal/archive"
	"hambaa/internal/audit"
	"hambaa/internal/catalog"
	"hambaa/internal/consent"
	"hambaa/internal/contributions"
	"hambaa/internal/events"
	"hambaa/internal/exports"
	"hambaa/internal/identity"
	"hambaa/internal/media"
	"hambaa/internal/learn"
	"hambaa/internal/moderation"
	"hambaa/internal/platform/cdn"
	"hambaa/internal/platform/config"
	"hambaa/internal/platform/httpx"
	"hambaa/internal/platform/storage"
)

type App struct {
	Config     config.Config
	Pool       *pgxpool.Pool
	River      *river.Client[pgx.Tx]
	Bus        *events.Bus
	Identity   *identity.Service
	Archive    *archive.Service
	Audit      *audit.Service
	Catalog    *catalog.Service
	Consent    *consent.Service
	Contrib    *contributions.Service
	Moderation *moderation.Service
	Learn      *learn.Service
	Media      *media.Service
	Exports    *exports.Service
	Store      storage.Store
	Purger     cdn.Purger
}

type Options struct {
	// RunJobs makes this process work job queues (the worker). Otherwise the
	// River client only inserts jobs (the API).
	RunJobs bool
}

func New(cfg config.Config, pool *pgxpool.Pool, opts Options) (*App, error) {
	a := &App{Config: cfg, Pool: pool, Bus: events.NewBus(), Archive: archive.NewService(pool), Audit: audit.NewService(pool)}

	var err error
	if a.Identity, err = identity.NewService(pool, a.Audit); err != nil {
		return nil, err
	}
	a.Catalog = catalog.NewService(pool, a.Archive, a.Audit, a.Bus)
	a.Consent = consent.NewService(pool, a.Catalog, a.Archive, a.Audit, a.Bus)
	a.Purger = cdn.LogPurger{}
	if cfg.CloudflareZoneID != "" && cfg.CloudflareToken != "" {
		a.Purger = cdn.NewCloudflare(cfg.CloudflareZoneID, cfg.CloudflareToken)
	}
	if a.Store, err = newStore(cfg); err != nil {
		return nil, err
	}
	a.Media = media.NewService(pool, a.Catalog, media.Options{
		Store: a.Store, Purger: a.Purger, BaseURL: cfg.PublicBaseURL, FFmpeg: cfg.FFmpeg, FFprobe: cfg.FFprobe,
	})
	a.Contrib = contributions.NewService(pool, a.Catalog, a.Consent, a.Audit, a.Media)
	a.Media.InUse = a.Contrib.MediaInReview
	a.Moderation = moderation.NewService(pool, a.Catalog, a.Identity, a.Audit)
	a.Learn = learn.NewService(pool, a.Catalog, a.Audit)
	a.Exports = exports.NewService(pool, a.Catalog, a.Archive, a.Consent, a.Media, a.Audit, exports.Options{
		Store: a.Store, DatabaseURL: cfg.DatabaseURL, PgDump: cfg.PgDump, PgRestore: cfg.PgRestore,
	})
	a.subscribe()

	workers := river.NewWorkers()
	a.Bus.RegisterWorkers(workers)
	a.Identity.RegisterWorkers(workers)
	a.Consent.RegisterWorkers(workers)
	a.Media.RegisterWorkers(workers)
	a.Exports.RegisterWorkers(workers)

	riverCfg := &river.Config{Workers: workers}
	if opts.RunJobs {
		riverCfg.Queues = map[string]river.QueueConfig{
			river.QueueDefault: {MaxWorkers: 10},
			events.Queue:       {MaxWorkers: 20},
		}
		for _, jobs := range [][]*river.PeriodicJob{a.Identity.PeriodicJobs(), a.Consent.PeriodicJobs(), a.Media.PeriodicJobs(), a.Exports.PeriodicJobs()} {
			riverCfg.PeriodicJobs = append(riverCfg.PeriodicJobs, jobs...)
		}
	}
	if a.River, err = river.NewClient(riverpgxv5.New(pool), riverCfg); err != nil {
		return nil, fmt.Errorf("river client: %w", err)
	}
	a.Bus.SetClient(a.River)
	a.Media.SetClient(a.River)
	a.Exports.SetClient(a.River)
	return a, nil
}

// subscribe registers every event handler. Handlers must be idempotent.
func (a *App) subscribe() {
	a.Bus.Subscribe("cdn.purge_item", a.purgeItem,
		events.ItemPublished, events.ItemChanged, events.ItemRemoved, events.ConsentChanged, events.ItemPurged)
	a.Bus.Subscribe("contributions.scrub_purged", a.Contrib.HandleItemPurged, events.ItemPurged)
	a.Bus.Subscribe("moderation.scrub_purged", a.Moderation.HandleItemPurged, events.ItemPurged)
	a.Bus.Subscribe("learn.scrub_purged", a.Learn.HandleItemPurged, events.ItemPurged)
	a.Bus.Subscribe("media.item_changed", a.Media.HandleItemEvent, events.ItemRemoved, events.ConsentChanged, events.ItemPurged)
	a.Bus.Subscribe("exports.withdraw", a.Exports.HandleItemEvent, events.ItemRemoved, events.ConsentChanged, events.ItemPurged)
}

// itemPaths are the URL collections for each catalog item type.
var itemPaths = map[string]string{catalog.ItemType: "/entries", catalog.ItemProverb: "/proverbs", catalog.ItemWork: "/works"}

// purgeItem clears cached copies of an item in both interface languages,
// so changes and removals reach the CDN (removal must reach every copy).
// Works appear on the web under their collection's path; events do not
// always carry the collection (e.g. after a purge), so every path is cleared.
func (a *App) purgeItem(ctx context.Context, e events.Event) error {
	path, ok := itemPaths[e.ItemType]
	if !ok {
		return nil
	}
	base, id := a.Config.PublicBaseURL, e.ItemID.String()
	webPaths := []string{path}
	if e.ItemType == catalog.ItemWork {
		webPaths = webPaths[:0]
		for _, slug := range catalog.CollectionSlugs() {
			webPaths = append(webPaths, "/"+slug)
		}
	}
	urls := []string{base + "/api/v1" + path + "/" + id, base + "/api/v1" + path + "/" + id + "/credits"}
	for _, p := range webPaths {
		urls = append(urls, base+p+"/"+id, base+"/en"+p+"/"+id)
	}
	return a.Purger.Purge(ctx, urls)
}

func (a *App) Router() http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.RealIP, httpx.Logger, middleware.Recoverer)

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	r.Get("/readyz", a.handleReady)

	r.Route("/api/v1", func(r chi.Router) {
		r.Use(a.Identity.Middleware)
		// Uploads, audio streams and export downloads set their own, longer deadlines.
		a.Media.Routes(r)
		a.Exports.Routes(r)
		r.Group(func(r chi.Router) {
			r.Use(middleware.Timeout(20 * time.Second))
			a.Identity.Routes(r)
			catalog.NewHandler(a.Catalog, a.Archive).Routes(r)
			a.Consent.Routes(r)
			a.Contrib.Routes(r)
			a.Moderation.Routes(r)
			a.Learn.Routes(r)
		})
	})
	return r
}

func (a *App) handleReady(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	status, code := map[string]string{"database": "ok"}, http.StatusOK
	if err := a.Pool.Ping(ctx); err != nil {
		status["database"], code = "unavailable", http.StatusServiceUnavailable
	}
	httpx.NoStore(w)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(status)
}

// newStore picks the media store: an S3-compatible bucket (R2) when
// configured, otherwise a local directory for development.
func newStore(cfg config.Config) (storage.Store, error) {
	if cfg.S3Bucket != "" {
		return storage.NewBucket(cfg.S3Endpoint, cfg.S3Bucket, cfg.S3AccessKey, cfg.S3SecretKey)
	}
	return storage.Disk{Dir: cfg.MediaDir}, nil
}
