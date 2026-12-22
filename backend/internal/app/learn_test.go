package app

import (
	"context"
	"net/http"
	"testing"

	"github.com/google/uuid"

	"hambaa/internal/events"
	"hambaa/internal/identity"
)

// F32: reviewers build paths; learners mark progress; items keep their own visibility.
func TestLearnPaths(t *testing.T) {
	a, srv := testApp(t)
	anon := &client{t: t, base: srv.URL}
	alice := newUser(t, a, srv, "alice@example.org", "Alice", identity.RoleContributor)
	rev := newUser(t, a, srv, "rev@example.org", "Reviewer", identity.RoleReviewer)

	approve := func(body map[string]any) string {
		body["attribution"] = map[string]any{"mode": "named"}
		sub := alice.do("POST", "/api/v1/contributions", body, http.StatusCreated)
		return rev.do("POST", "/api/v1/review/submissions/"+sub["id"].(string)+"/decision", map[string]any{"action": "approve"}, http.StatusOK)["result_id"].(string)
	}
	entry := approve(map[string]any{"kind": "new_entry", "entry": entryPayload("Mana", "house")})
	alice.do("POST", "/api/v1/entries/"+entry+"/sharing", map[string]any{"sharing": "public"}, http.StatusNoContent)
	riddle := approve(map[string]any{"kind": "new_work", "work": map[string]any{"collection": "riddle", "title": "Sample riddle", "answer": "Sample answer"}})
	community := approve(map[string]any{"kind": "new_proverb", "proverb": map[string]any{"text": "Sample community proverb", "meaning": "Sample meaning", "sharing": "community"}})

	path := map[string]any{"slug": "first-words", "title": "First words", "summary": "Sample path", "level": "beginner", "status": "published",
		"steps": []map[string]any{{"item_type": "entry", "item_id": entry, "note": "Start here"}, {"item_type": "work", "item_id": riddle}}}
	alice.do("POST", "/api/v1/admin/learn/paths", path, http.StatusForbidden)
	bad := map[string]any{"slug": "x", "title": "X", "level": "beginner", "status": "published",
		"steps": []map[string]any{{"item_type": "proverb", "item_id": community}}}
	rev.do("POST", "/api/v1/admin/learn/paths", bad, http.StatusBadRequest)
	p := rev.do("POST", "/api/v1/admin/learn/paths", path, http.StatusCreated)
	rev.do("POST", "/api/v1/admin/learn/paths", path, http.StatusConflict)

	got := anon.do("GET", "/api/v1/learn/paths/first-words", nil, http.StatusOK)
	items := got["items"].([]any)
	if len(items) != 2 || items[0].(map[string]any)["title"] != "Mana" || items[1].(map[string]any)["collection"] != "riddle" {
		t.Fatalf("path = %v", got)
	}
	step := items[0].(map[string]any)["id"].(string)
	anon.do("POST", "/api/v1/learn/steps/"+step+"/progress", map[string]any{"done": true}, http.StatusUnauthorized)
	alice.do("POST", "/api/v1/learn/steps/"+step+"/progress", map[string]any{"done": true}, http.StatusNoContent)
	list := alice.do("GET", "/api/v1/learn/paths", nil, http.StatusOK)["items"].([]any)
	if len(list) != 1 || list[0].(map[string]any)["done"].(float64) != 1 || list[0].(map[string]any)["steps"].(float64) != 2 {
		t.Fatalf("paths = %v", list)
	}

	// Reordering keeps progress on steps that stay.
	path["steps"] = []map[string]any{{"item_type": "work", "item_id": riddle}, {"item_type": "entry", "item_id": entry}}
	rev.do("PUT", "/api/v1/admin/learn/paths/"+p["id"].(string), path, http.StatusOK)
	got = alice.do("GET", "/api/v1/learn/paths/first-words", nil, http.StatusOK)
	items = got["items"].([]any)
	if items[1].(map[string]any)["id"] != step || items[1].(map[string]any)["done"] != true {
		t.Fatalf("after reorder = %v", got)
	}

	// An item that stops being public drops out for the public.
	alice.do("POST", "/api/v1/entries/"+entry+"/sharing", map[string]any{"sharing": "community"}, http.StatusNoContent)
	if n := len(anon.do("GET", "/api/v1/learn/paths/first-words", nil, http.StatusOK)["items"].([]any)); n != 1 {
		t.Fatalf("anon sees %d steps, want 1", n)
	}

	// Drafts are for editors only; a purged item leaves every path.
	path["status"] = "draft"
	rev.do("PUT", "/api/v1/admin/learn/paths/"+p["id"].(string), path, http.StatusOK)
	anon.do("GET", "/api/v1/learn/paths/first-words", nil, http.StatusNotFound)
	if err := a.Learn.HandleItemPurged(context.Background(), events.Event{Type: events.ItemPurged, ItemType: "work", ItemID: uuid.MustParse(riddle)}); err != nil {
		t.Fatal(err)
	}
	if n := len(rev.do("GET", "/api/v1/learn/paths/first-words", nil, http.StatusOK)["items"].([]any)); n != 1 {
		t.Fatalf("after purge %d steps, want 1", n)
	}
	rev.do("DELETE", "/api/v1/admin/learn/paths/"+p["id"].(string), nil, http.StatusNoContent)
	var n int
	if err := a.Pool.QueryRow(context.Background(), "SELECT count(*) FROM audit_log WHERE action LIKE 'learn.%'").Scan(&n); err != nil || n != 4 {
		t.Fatalf("learn audit entries = %d, %v", n, err)
	}
}
