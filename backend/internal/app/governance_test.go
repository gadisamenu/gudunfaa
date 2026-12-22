package app

import (
	"net/http"
	"testing"

	"hambaa/internal/identity"
)

// F19 moderation, F8 regions, F14 public history, F20 search across collections.
func TestGovernance(t *testing.T) {
	a, srv := testApp(t)
	anon := &client{t: t, base: srv.URL}
	alice := newUser(t, a, srv, "alice@example.org", "Alice", identity.RoleContributor)
	bilal := newUser(t, a, srv, "bilal@example.org", "Bilal", identity.RoleContributor)
	rev := newUser(t, a, srv, "rev@example.org", "Reviewer", identity.RoleReviewer)
	admin := newUser(t, a, srv, "admin@example.org", "Admin", identity.RoleAdmin)

	sub := alice.do("POST", "/api/v1/contributions", map[string]any{
		"kind": "new_entry", "entry": entryPayload("Mana", "house"), "attribution": map[string]any{"mode": "named"},
	}, http.StatusCreated)
	id := rev.do("POST", "/api/v1/review/submissions/"+sub["id"].(string)+"/decision", map[string]any{"action": "approve"}, http.StatusOK)["result_id"].(string)

	// F14: public history shows versions and credited names, not old text.
	v := anon.do("GET", "/api/v1/entries/"+id+"/versions", nil, http.StatusOK)["versions"].([]any)
	if len(v) != 1 || v[0].(map[string]any)["by"] != "Alice" || v[0].(map[string]any)["data"] != nil {
		t.Fatalf("versions = %v", v)
	}

	// F20: one search across collections.
	all := anon.do("GET", "/api/v1/search?q=mana", nil, http.StatusOK)
	if len(all["entries"].([]any)) != 1 || all["works"] == nil || all["proverbs"] == nil {
		t.Fatalf("search all = %v", all)
	}

	// F19: a report is raised, seen and handled by an admin only.
	bilal.do("POST", "/api/v1/reports", map[string]any{"item_type": "entry", "item_id": id, "reason": "nope"}, http.StatusBadRequest)
	rep := bilal.do("POST", "/api/v1/reports", map[string]any{"item_type": "entry", "item_id": id, "reason": "wrong", "details": "Sample detail"}, http.StatusCreated)
	bilal.do("POST", "/api/v1/reports", map[string]any{"item_type": "entry", "item_id": id, "reason": "wrong"}, http.StatusConflict)
	anon.do("POST", "/api/v1/reports", map[string]any{"item_type": "entry", "item_id": id, "reason": "wrong"}, http.StatusUnauthorized)
	rev.do("GET", "/api/v1/admin/reports", nil, http.StatusForbidden)
	list := admin.do("GET", "/api/v1/admin/reports", nil, http.StatusOK)
	if list["open"].(float64) != 1 || list["items"].([]any)[0].(map[string]any)["item_title"] != "Mana" {
		t.Fatalf("reports = %v", list)
	}
	admin.do("POST", "/api/v1/admin/reports/"+rep["id"].(string)+"/decision", map[string]any{"action": "resolve"}, http.StatusBadRequest)
	admin.do("POST", "/api/v1/admin/reports/"+rep["id"].(string)+"/decision", map[string]any{"action": "resolve", "note": "Fixed the meaning."}, http.StatusNoContent)
	admin.do("POST", "/api/v1/admin/reports/"+rep["id"].(string)+"/decision", map[string]any{"action": "dismiss", "note": "x"}, http.StatusConflict)

	// F19: blocking ends the account's sessions; admins cannot block themselves.
	users := admin.do("GET", "/api/v1/admin/users?q=bilal", nil, http.StatusOK)["items"].([]any)
	if len(users) != 1 {
		t.Fatalf("users = %v", users)
	}
	bilalID := users[0].(map[string]any)["id"].(string)
	adminID := admin.do("GET", "/api/v1/me", nil, http.StatusOK)["id"].(string)
	admin.do("POST", "/api/v1/admin/users/"+bilalID+"/status", map[string]any{"status": "blocked"}, http.StatusBadRequest)
	admin.do("POST", "/api/v1/admin/users/"+bilalID+"/status", map[string]any{"status": "blocked", "reason": "Sample reason"}, http.StatusNoContent)
	bilal.do("GET", "/api/v1/me", nil, http.StatusUnauthorized)
	admin.do("POST", "/api/v1/admin/users/"+adminID+"/status", map[string]any{"status": "blocked", "reason": "x"}, http.StatusForbidden)
	admin.do("POST", "/api/v1/admin/users/"+bilalID+"/role", map[string]any{"role": "reviewer"}, http.StatusNoContent)

	// F8: admins add and rename regions.
	admin.do("POST", "/api/v1/admin/regions", map[string]any{"id": "Bad Id", "name_om": "x", "name_en": "x"}, http.StatusBadRequest)
	admin.do("POST", "/api/v1/admin/regions", map[string]any{"id": "sample-region", "name_om": "Sample OM", "name_en": "Sample EN", "sort": 500}, http.StatusNoContent)
	admin.do("POST", "/api/v1/admin/regions", map[string]any{"id": "sample-region", "name_om": "x", "name_en": "x"}, http.StatusConflict)
	admin.do("PUT", "/api/v1/admin/regions/sample-region", map[string]any{"name_om": "Sample OM 2", "name_en": "Sample EN 2", "sort": 500}, http.StatusNoContent)
	rev.do("POST", "/api/v1/admin/regions", map[string]any{"id": "other-region", "name_om": "x", "name_en": "x"}, http.StatusForbidden)
	found := false
	for _, r := range anon.do("GET", "/api/v1/regions", nil, http.StatusOK)["regions"].([]any) {
		found = found || r.(map[string]any)["name_en"] == "Sample EN 2"
	}
	if !found {
		t.Fatal("renamed region not listed")
	}

	// Every moderator action is in the audit log, newest first.
	entries := admin.do("GET", "/api/v1/admin/audit", nil, http.StatusOK)["items"].([]any)
	var actions []string
	for _, e := range entries {
		actions = append(actions, e.(map[string]any)["action"].(string))
	}
	want := []string{"region.updated", "region.created", "account.role_changed", "account.blocked", "report.resolve", "review.approve"}
	if len(actions) != len(want) {
		t.Fatalf("audit actions = %v, want %v", actions, want)
	}
	for i := range want {
		if actions[i] != want[i] {
			t.Fatalf("audit actions = %v, want %v", actions, want)
		}
	}
	if e := entries[len(entries)-1].(map[string]any); e["item_title"] != "Mana" || e["actor_name"] != "Reviewer" {
		t.Fatalf("review audit entry = %v", e)
	}
	rev.do("GET", "/api/v1/admin/audit", nil, http.StatusForbidden)

	counts := rev.do("GET", "/api/v1/review/submissions/counts", nil, http.StatusOK)["counts"].(map[string]any)
	if counts["approved"].(float64) != 1 || counts["pending"].(float64) != 0 {
		t.Fatalf("submission counts = %v", counts)
	}
	rev.do("GET", "/api/v1/review/removals/counts", nil, http.StatusOK)
}
