package app

import (
	"context"
	"net/http"
	"testing"

	"hambaa/internal/identity"
)

// F5, F6, F26–F31: works go through the same review, linking, consent and
// removal flow as entries and proverbs.
func TestWorkFlow(t *testing.T) {
	a, srv := testApp(t)
	ctx := context.Background()
	anon := &client{t: t, base: srv.URL}
	alice := newUser(t, a, srv, "alice@example.org", "Alice", identity.RoleContributor)
	rev := newUser(t, a, srv, "rev@example.org", "Reviewer", identity.RoleReviewer)
	admin := newUser(t, a, srv, "admin@example.org", "Admin", identity.RoleAdmin)

	mana := admin.do("POST", "/api/v1/admin/entries", entryPayload("Mana", "house"), http.StatusCreated)["id"].(string)

	submit := func(work map[string]any, want int) map[string]any {
		return alice.do("POST", "/api/v1/contributions", map[string]any{
			"kind": "new_work", "work": work, "attribution": map[string]any{"mode": "named"},
		}, want)
	}
	approve := func(sub map[string]any) string {
		return rev.do("POST", "/api/v1/review/submissions/"+sub["id"].(string)+"/decision", map[string]any{"action": "approve"}, http.StatusOK)["result_id"].(string)
	}

	// Each collection's rules apply.
	submit(map[string]any{"collection": "riddle", "title": "Sample riddle text"}, http.StatusBadRequest)
	submit(map[string]any{"collection": "folktale", "title": "No story"}, http.StatusBadRequest)
	submit(map[string]any{"collection": "song", "title": "x", "body": "y", "subtype": "dance"}, http.StatusBadRequest)
	submit(map[string]any{"collection": "unknown", "title": "x", "body": "y"}, http.StatusBadRequest)

	riddle := approve(submit(map[string]any{
		"collection": "riddle", "title": "Sample riddle about a mana", "answer": "Sample answer", "region_id": "arsii",
	}, http.StatusCreated))
	tale := approve(submit(map[string]any{
		"collection": "folktale", "subtype": "fable", "title": "Sample tale",
		"body": "Sample story text. The animals met at the mana.", "region_id": "booranaa",
		"location": map[string]any{"lat": 4.5, "lon": 38.3},
	}, http.StatusCreated))

	got := anon.do("GET", "/api/v1/works/"+riddle, nil, http.StatusOK)
	if got["collection"] != "riddle" || got["answer"] != "Sample answer" || len(got["links"].([]any)) != 1 {
		t.Fatalf("riddle = %v", got)
	}
	used := anon.do("GET", "/api/v1/entries/"+mana+"/used-in", nil, http.StatusOK)["works"].([]any)
	if len(used) != 2 {
		t.Fatalf("used-in works = %v, want the riddle and the tale", used)
	}

	// F21: browse by collection and region; F20: search across collections.
	if items := anon.do("GET", "/api/v1/works?collection=folktale", nil, http.StatusOK)["items"].([]any); len(items) != 1 {
		t.Fatalf("folktales = %v", items)
	}
	if items := anon.do("GET", "/api/v1/works?collection=folktale&region=arsii", nil, http.StatusOK)["items"].([]any); len(items) != 0 {
		t.Fatalf("region filter = %v", items)
	}
	if items := anon.do("GET", "/api/v1/works?q=sample", nil, http.StatusOK)["items"].([]any); len(items) != 2 {
		t.Fatalf("search all works = %v", items)
	}
	anon.do("GET", "/api/v1/works?collection=nope", nil, http.StatusBadRequest)

	if pts := anon.do("GET", "/api/v1/map", nil, http.StatusOK)["points"].([]any); len(pts) != 1 {
		t.Fatalf("map points = %v", pts)
	}
	if d := anon.do("GET", "/api/v1/daily", nil, http.StatusOK); d["riddle"] == nil || d["entry"] == nil {
		t.Fatalf("daily = %v", d)
	}
	counts := anon.do("GET", "/api/v1/stats", nil, http.StatusOK)["counts"].(map[string]any)
	if counts["riddle"].(float64) != 1 || counts["folktale"].(float64) != 1 || counts["song"].(float64) != 0 {
		t.Fatalf("counts = %v", counts)
	}

	// F12: the same riddle again is flagged and cannot be approved.
	dup := submit(map[string]any{"collection": "riddle", "title": "sample riddle about a mana", "answer": "x"}, http.StatusCreated)
	if dup["duplicate_of"] != riddle {
		t.Fatalf("duplicate_of = %v", dup["duplicate_of"])
	}
	rev.do("POST", "/api/v1/review/submissions/"+dup["id"].(string)+"/decision", map[string]any{"action": "approve"}, http.StatusConflict)

	// F10: a correction keeps the collection.
	fix := alice.do("POST", "/api/v1/contributions", map[string]any{
		"kind": "change_work", "target_id": tale, "attribution": map[string]any{"mode": "named"},
		"work": map[string]any{"collection": "song", "title": "Sample tale", "body": "Sample story, retold.", "subtype": "legend"},
	}, http.StatusCreated)
	if rev.do("GET", "/api/v1/contributions/"+fix["id"].(string), nil, http.StatusOK)["current_work"] == nil {
		t.Fatal("reviewer should see the current work")
	}
	approve(fix)
	if v := anon.do("GET", "/api/v1/works/"+tale, nil, http.StatusOK); v["collection"] != "folktale" || v["version"].(float64) != 2 || v["location"] != nil {
		t.Fatalf("correction = %v", v)
	}

	// D5 + D8 for works.
	alice.do("POST", "/api/v1/works/"+tale+"/sharing", map[string]any{"sharing": "community"}, http.StatusNoContent)
	anon.do("GET", "/api/v1/works/"+tale, nil, http.StatusNotFound)
	alice.do("GET", "/api/v1/works/"+tale, nil, http.StatusOK)
	r := alice.do("POST", "/api/v1/works/"+riddle+"/removal-requests", map[string]any{"relation": "contributor", "reason": "consent_withdrawn"}, http.StatusCreated)
	anon.do("GET", "/api/v1/works/"+riddle, nil, http.StatusNotFound)
	if _, err := a.Pool.Exec(ctx, "UPDATE consent_removals SET purge_after = now() - interval '1 minute' WHERE id = $1", r["id"]); err != nil {
		t.Fatal(err)
	}
	if n, err := a.Consent.PurgeDue(ctx); err != nil || n != 1 {
		t.Fatalf("PurgeDue = %d, %v", n, err)
	}
	var n int
	if err := a.Pool.QueryRow(ctx, "SELECT count(*) FROM catalog_item_words WHERE item_id = $1", riddle).Scan(&n); err != nil || n != 0 {
		t.Fatalf("words left after purge: %d, %v", n, err)
	}
}
