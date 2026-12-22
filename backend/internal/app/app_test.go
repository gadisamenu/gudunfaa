package app

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"hambaa/internal/platform/config"
	"hambaa/internal/platform/db"
	"hambaa/migrations"
)

// Integration tests need a disposable database, e.g.
// HAMBAA_TEST_DATABASE_URL=postgres://hambaa:hambaa@localhost:5432/hambaa_test?sslmode=disable
func testApp(t *testing.T) (*App, *httptest.Server) {
	t.Helper()
	url := os.Getenv("HAMBAA_TEST_DATABASE_URL")
	if url == "" {
		t.Skip("HAMBAA_TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := db.Open(ctx, url, 5)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	resetDatabase(t, pool)
	if err := migrations.Up(ctx, pool); err != nil {
		t.Fatal(err)
	}

	a, err := New(config.Config{PublicBaseURL: "http://test", MediaDir: t.TempDir(), FFmpeg: "ffmpeg", FFprobe: "ffprobe"}, pool, Options{})
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(a.Router())
	t.Cleanup(srv.Close)
	return a, srv
}

// resetDatabase refuses to touch anything but a *_test database.
func resetDatabase(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	var name string
	if err := pool.QueryRow(context.Background(), "SELECT current_database()").Scan(&name); err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(name, "_test") {
		t.Fatalf("refusing to reset database %q: name must end in _test", name)
	}
	if _, err := pool.Exec(context.Background(), "DROP SCHEMA public CASCADE; CREATE SCHEMA public"); err != nil {
		t.Fatal(err)
	}
	// Drop connections whose cached statements point at the old tables.
	pool.Reset()
}

type client struct {
	t     *testing.T
	base  string
	token string
}

func (c *client) do(method, path string, body any, wantStatus int) map[string]any {
	c.t.Helper()
	var buf io.Reader
	if body != nil {
		raw, _ := json.Marshal(body)
		buf = bytes.NewReader(raw)
	}
	req, _ := http.NewRequest(method, c.base+path, buf)
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		c.t.Fatal(err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != wantStatus {
		c.t.Fatalf("%s %s: status %d, want %d: %s", method, path, resp.StatusCode, wantStatus, raw)
	}
	out := map[string]any{}
	if len(raw) > 0 {
		_ = json.Unmarshal(raw, &out)
	}
	out["_cache"] = resp.Header.Get("Cache-Control")
	return out
}

func TestDictionaryFlow(t *testing.T) {
	a, srv := testApp(t)
	ctx := context.Background()
	anon := &client{t: t, base: srv.URL}

	anon.do("POST", "/api/v1/auth/register", map[string]string{
		"email": "Admin@Example.org", "display_name": "Admin", "password": "correct horse battery",
	}, http.StatusCreated)
	anon.do("POST", "/api/v1/auth/register", map[string]string{
		"email": "admin@example.org", "display_name": "Again", "password": "correct horse battery",
	}, http.StatusConflict)
	anon.do("POST", "/api/v1/auth/login", map[string]string{"email": "admin@example.org", "password": "wrong password!"}, http.StatusUnauthorized)

	if err := a.Identity.SetRole(ctx, "admin@example.org", "admin"); err != nil {
		t.Fatal(err)
	}
	login := anon.do("POST", "/api/v1/auth/login", map[string]string{"email": "admin@example.org", "password": "correct horse battery"}, http.StatusOK)
	admin := &client{t: t, base: srv.URL, token: login["token"].(string)}

	if me := admin.do("GET", "/api/v1/me", nil, http.StatusOK); me["role"] != "admin" {
		t.Fatalf("me role = %v", me["role"])
	}
	anon.do("POST", "/api/v1/admin/entries", map[string]any{}, http.StatusUnauthorized)

	created := admin.do("POST", "/api/v1/admin/entries", map[string]any{
		"headword": "Beekaa",
		"sharing":  "public",
		"senses": []map[string]any{{
			"definition": "nama waan baay'ee beeku", "definition_lang": "om", "region_id": "shawaa",
			"examples": []map[string]any{{"text": "Inni nama beekaa dha.", "translation": "He is a wise person."}},
		}, {
			"definition": "wise, knowledgeable", "definition_lang": "en",
		}},
		"variants": []map[string]any{{"form": "beka", "kind": "spelling"}},
	}, http.StatusCreated)
	id := created["id"].(string)

	dup := admin.do("POST", "/api/v1/admin/entries", map[string]any{
		"headword": "beekaa", "senses": []map[string]any{{"definition": "x", "definition_lang": "en"}},
	}, http.StatusConflict)
	if details := dup["error"].(map[string]any)["details"].(map[string]any); details["existing_id"] != id {
		t.Fatalf("duplicate should point to existing entry, got %v", details)
	}

	admin.do("POST", "/api/v1/admin/entries", map[string]any{
		"headword": "Iccitii", "sharing": "community",
		"senses": []map[string]any{{"definition": "community-only word", "definition_lang": "en"}},
	}, http.StatusCreated)

	entry := anon.do("GET", "/api/v1/entries/"+id, nil, http.StatusOK)
	if len(entry["senses"].([]any)) != 2 || !strings.Contains(entry["_cache"].(string), "s-maxage") {
		t.Fatalf("unexpected public entry: %v", entry)
	}
	if signed := admin.do("GET", "/api/v1/entries/"+id, nil, http.StatusOK); !strings.Contains(signed["_cache"].(string), "no-store") {
		t.Fatalf("signed-in responses must not be cached publicly: %v", signed["_cache"])
	}

	for _, q := range []string{"beekaa", "beka", "BEEK", "bekaa"} {
		res := anon.do("GET", "/api/v1/entries?q="+q, nil, http.StatusOK)
		items := res["items"].([]any)
		if len(items) == 0 || items[0].(map[string]any)["id"] != id {
			t.Errorf("search %q did not find beekaa first: %v", q, items)
		}
	}

	if items := anon.do("GET", "/api/v1/entries", nil, http.StatusOK)["items"].([]any); len(items) != 1 {
		t.Errorf("anonymous browse should hide community entries, got %d", len(items))
	}
	if items := admin.do("GET", "/api/v1/entries", nil, http.StatusOK)["items"].([]any); len(items) != 2 {
		t.Errorf("admin browse should see both entries, got %d", len(items))
	}

	history := admin.do("GET", "/api/v1/entries/"+id+"/history", nil, http.StatusOK)
	if len(history["revisions"].([]any)) != 1 {
		t.Errorf("expected one revision, got %v", history)
	}

	var logged, queued int
	_ = a.Pool.QueryRow(ctx, "SELECT count(*) FROM events_log WHERE type = 'item.published'").Scan(&logged)
	_ = a.Pool.QueryRow(ctx, "SELECT count(*) FROM river_job WHERE kind = 'event_delivery'").Scan(&queued)
	if logged != 2 || queued != 2 {
		t.Errorf("events: logged=%d queued=%d, want 2 and 2", logged, queued)
	}

	assertWorkerDeliversEvents(t, a, 2)

	admin.do("POST", "/api/v1/auth/logout", nil, http.StatusNoContent)
	admin.do("GET", "/api/v1/me", nil, http.StatusUnauthorized)
}

// assertWorkerDeliversEvents runs a worker, waits for queued deliveries to
// complete and checks the number of CDN purges (-1 skips the check).
func assertWorkerDeliversEvents(t *testing.T, a *App, wantPurges int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	purger := &recordingPurger{}
	worker, err := New(a.Config, a.Pool, Options{RunJobs: true})
	if err != nil {
		t.Fatal(err)
	}
	worker.Purger = purger
	if err := worker.River.Start(ctx); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = worker.River.Stop(context.Background()) }()

	for {
		var pending int
		_ = a.Pool.QueryRow(ctx, "SELECT count(*) FROM river_job WHERE kind = 'event_delivery' AND state <> 'completed'").Scan(&pending)
		if pending == 0 {
			break
		}
		select {
		case <-ctx.Done():
			t.Fatalf("event deliveries still pending: %d", pending)
		case <-time.After(100 * time.Millisecond):
		}
	}
	if n := purger.count(); wantPurges >= 0 && n != wantPurges {
		t.Errorf("expected %d purges, got %d", wantPurges, n)
	}
}

type recordingPurger struct {
	mu   sync.Mutex
	urls [][]string
}

func (p *recordingPurger) Purge(_ context.Context, urls []string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.urls = append(p.urls, urls)
	return nil
}

func (p *recordingPurger) count() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.urls)
}
