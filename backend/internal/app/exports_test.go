package app

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/google/uuid"

	"hambaa/internal/events"
	"hambaa/internal/identity"
	"hambaa/internal/platform/config"
	"hambaa/migrations"
)

func tarFiles(t *testing.T, raw []byte) map[string][]byte {
	t.Helper()
	gz, err := gzip.NewReader(bytes.NewReader(raw))
	if err != nil {
		t.Fatal(err)
	}
	tr := tar.NewReader(gz)
	out := map[string][]byte{}
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			return out
		}
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(tr)
		out[h.Name] = b
	}
}

// F25: a full export loads into a fresh site; a public export holds public
// items only and is withdrawn when one of them is removed. F24: a backup is
// written and reads back.
func TestExportImportAndBackup(t *testing.T) {
	a, srv := testApp(t)
	ctx := context.Background()
	alice := newUser(t, a, srv, "alice@example.org", "Alice", identity.RoleContributor)
	rev := newUser(t, a, srv, "rev@example.org", "Reviewer", identity.RoleReviewer)

	approve := func(body map[string]any) string {
		body["attribution"] = map[string]any{"mode": "named"}
		sub := alice.do("POST", "/api/v1/contributions", body, http.StatusCreated)
		return rev.do("POST", "/api/v1/review/submissions/"+sub["id"].(string)+"/decision", map[string]any{"action": "approve"}, http.StatusOK)["result_id"].(string)
	}
	entry := approve(map[string]any{"kind": "new_entry", "entry": entryPayload("Mana", "house")})
	hidden := approve(map[string]any{"kind": "new_proverb", "proverb": map[string]any{"text": "Sample community proverb", "meaning": "Sample meaning", "sharing": "community"}})
	riddle := approve(map[string]any{"kind": "new_work", "work": map[string]any{"collection": "riddle", "title": "Sample riddle", "answer": "Sample answer", "region_id": "gujii"}})
	approve(map[string]any{"kind": "change_entry", "target_id": entry, "entry": entryPayload("Mana", "house, home")})
	alice.do("POST", "/api/v1/entries/"+entry+"/sharing", map[string]any{"sharing": "public"}, http.StatusNoContent)

	var full, public bytes.Buffer
	if _, err := a.Exports.WriteExport(ctx, &full, "full"); err != nil {
		t.Fatal(err)
	}
	counts, err := a.Exports.WriteExport(ctx, &public, "public")
	if err != nil {
		t.Fatal(err)
	}
	if counts["entry"] != 1 || counts["riddle"] != 1 || counts["proverb"] != 0 {
		t.Fatalf("public counts = %v (community items must stay out)", counts)
	}
	pub := tarFiles(t, public.Bytes())
	for _, name := range []string{"manifest.json", "README.md", "regions.json", "items.jsonl"} {
		if _, ok := pub[name]; !ok {
			t.Fatalf("public export lacks %s", name)
		}
	}
	if strings.Contains(string(pub["items.jsonl"]), "Sample community proverb") || strings.Contains(string(pub["items.jsonl"]), "contributor_id") {
		t.Fatal("public export leaks community content or account ids")
	}

	// Load the full export into a new, empty site.
	resetDatabase(t, a.Pool)
	if err := migrations.Up(ctx, a.Pool); err != nil {
		t.Fatal(err)
	}
	b, err := New(config.Config{PublicBaseURL: "http://test", MediaDir: t.TempDir()}, a.Pool, Options{})
	if err != nil {
		t.Fatal(err)
	}
	srv2 := httptest.NewServer(b.Router())
	defer srv2.Close()
	anon2 := &client{t: t, base: srv2.URL}
	got, err := b.Exports.Import(ctx, bytes.NewReader(full.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	if got["entry"] != 1 || got["proverb"] != 1 || got["riddle"] != 1 {
		t.Fatalf("imported = %v", got)
	}
	if _, err := b.Exports.Import(ctx, bytes.NewReader(full.Bytes())); err == nil {
		t.Fatal("import must refuse a non-empty archive")
	}
	e := anon2.do("GET", "/api/v1/entries/"+entry, nil, http.StatusOK)
	if e["version"].(float64) != 2 || e["senses"].([]any)[0].(map[string]any)["definition"] != "house, home" {
		t.Fatalf("imported entry = %v", e)
	}
	if c := anon2.do("GET", "/api/v1/entries/"+entry+"/credits", nil, http.StatusOK)["credits"].([]any); len(c) != 1 {
		t.Fatalf("imported credits = %v", c)
	}
	if v := anon2.do("GET", "/api/v1/entries/"+entry+"/versions", nil, http.StatusOK)["versions"].([]any); len(v) != 2 {
		t.Fatalf("imported history = %v", v)
	}
	anon2.do("GET", "/api/v1/proverbs/"+hidden, nil, http.StatusNotFound)
	if w := anon2.do("GET", "/api/v1/works/"+riddle, nil, http.StatusOK); w["answer"] != "Sample answer" {
		t.Fatalf("imported riddle = %v", w)
	}

	// A removal withdraws public exports and queues a fresh one.
	run, err := b.Exports.Start(ctx, nil, "export", "public")
	if err != nil {
		t.Fatal(err)
	}
	if err := b.Exports.Perform(ctx, run.ID); err != nil {
		t.Fatal(err)
	}
	if err := b.Exports.HandleItemEvent(ctx, events.Event{Type: events.ItemRemoved, ItemType: "entry", ItemID: uuid.MustParse(entry)}); err != nil {
		t.Fatal(err)
	}
	runs, err := b.Exports.List(ctx, "export")
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 2 || runs[0].Status != "running" || runs[1].Status != "withdrawn" {
		t.Fatalf("export runs after removal = %+v", runs)
	}

	// F24 needs pg_dump; point HAMBAA_TEST_PG_DUMP at it (it may be "docker exec -i <container> pg_dump").
	dump, restore := os.Getenv("HAMBAA_TEST_PG_DUMP"), os.Getenv("HAMBAA_TEST_PG_RESTORE")
	if dump == "" {
		t.Log("backup not tested: HAMBAA_TEST_PG_DUMP not set")
		return
	}
	c, err := New(config.Config{PublicBaseURL: "http://test", MediaDir: t.TempDir(), DatabaseURL: os.Getenv("HAMBAA_TEST_DATABASE_URL"), PgDump: dump, PgRestore: restore}, a.Pool, Options{})
	if err != nil {
		t.Fatal(err)
	}
	bk, err := c.Exports.Start(ctx, nil, "backup", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Exports.Perform(ctx, bk.ID); err != nil {
		t.Fatal(err)
	}
	list, _ := c.Exports.List(ctx, "backup")
	if len(list) != 1 || list[0].Status != "done" || *list[0].Bytes == 0 || (restore != "" && !list[0].Verified) {
		t.Fatalf("backup = %+v", list)
	}
}
