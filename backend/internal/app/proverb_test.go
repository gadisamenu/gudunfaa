package app

import (
	"context"
	"net/http"
	"testing"

	"hambaa/internal/identity"
)

// F4 + F7: a proverb goes through review, links its words to the
// dictionary, and shares the consent and removal rules of entries.
func TestProverbFlow(t *testing.T) {
	a, srv := testApp(t)
	ctx := context.Background()
	anon := &client{t: t, base: srv.URL}
	alice := newUser(t, a, srv, "alice@example.org", "Alice", identity.RoleContributor)
	bilal := newUser(t, a, srv, "bilal@example.org", "Bilal", identity.RoleContributor)
	rev := newUser(t, a, srv, "rev@example.org", "Reviewer", identity.RoleReviewer)
	admin := newUser(t, a, srv, "admin@example.org", "Admin", identity.RoleAdmin)

	mana := admin.do("POST", "/api/v1/admin/entries", entryPayload("Mana", "house"), http.StatusCreated)["id"].(string)
	bishaan := admin.do("POST", "/api/v1/admin/entries", entryPayload("Bishaan", "water"), http.StatusCreated)["id"].(string)

	proverb := map[string]any{
		"text":         "Bishaan  dhugan  manni  hin dhabu",
		"meaning":      "A home is never without water.",
		"meaning_lang": "en",
		"usage":        "Said when welcoming guests.",
		"region_id":    "arsii",
		"words":        []string{"Mana"},
	}
	sub := alice.do("POST", "/api/v1/contributions", map[string]any{
		"kind": "new_proverb", "proverb": proverb, "attribution": map[string]any{"mode": "named"},
	}, http.StatusCreated)
	if sub["item_type"] != "proverb" || sub["title"] != "Bishaan dhugan manni hin dhabu" {
		t.Fatalf("submission = %v", sub)
	}
	if items := anon.do("GET", "/api/v1/proverbs?q=dhugan", nil, http.StatusOK)["items"].([]any); len(items) != 0 {
		t.Fatal("unreviewed proverbs must not be public (N6)")
	}
	alice.do("POST", "/api/v1/contributions", map[string]any{"kind": "new_proverb", "attribution": map[string]any{"mode": "named"}}, http.StatusBadRequest)

	id := rev.do("POST", "/api/v1/review/submissions/"+sub["id"].(string)+"/decision", map[string]any{"action": "approve"}, http.StatusOK)["result_id"].(string)

	got := anon.do("GET", "/api/v1/proverbs/"+id, nil, http.StatusOK)
	linked := map[string]bool{}
	for _, l := range got["links"].([]any) {
		linked[l.(map[string]any)["entry_id"].(string)] = true
	}
	if !linked[mana] || !linked[bishaan] || len(linked) != 2 {
		t.Fatalf("links = %v, want Mana (named word) and Bishaan (in the text)", got["links"])
	}
	if w := got["words"].([]any); len(w) != 1 || w[0] != "mana" {
		t.Fatalf("explicit words = %v", w)
	}
	if used := anon.do("GET", "/api/v1/entries/"+mana+"/used-in", nil, http.StatusOK)["proverbs"].([]any); len(used) != 1 {
		t.Fatalf("entry should list the proverb that uses it, got %v", used)
	}
	if items := anon.do("GET", "/api/v1/proverbs?q=manni", nil, http.StatusOK)["items"].([]any); len(items) != 1 {
		t.Fatalf("search inside the proverb = %v", items)
	}
	if items := anon.do("GET", "/api/v1/proverbs", nil, http.StatusOK)["items"].([]any); len(items) != 1 {
		t.Fatalf("browse = %v", items)
	}
	if c := anon.do("GET", "/api/v1/proverbs/"+id+"/credits", nil, http.StatusOK)["credits"].([]any); len(c) != 1 {
		t.Fatalf("credits = %v", c)
	}

	// F12: the same proverb again is flagged and cannot be approved.
	dup := bilal.do("POST", "/api/v1/contributions", map[string]any{
		"kind": "new_proverb", "proverb": map[string]any{"text": "bishaan dhugan manni hin dhabu", "meaning": "same"},
		"attribution": map[string]any{"mode": "named"},
	}, http.StatusCreated)
	if dup["duplicate_of"] != id {
		t.Fatalf("duplicate_of = %v, want %s", dup["duplicate_of"], id)
	}
	rev.do("POST", "/api/v1/review/submissions/"+dup["id"].(string)+"/decision", map[string]any{"action": "approve"}, http.StatusConflict)

	// F10: a correction makes version 2; the reviewer sees the current version.
	fix := bilal.do("POST", "/api/v1/contributions", map[string]any{
		"kind": "change_proverb", "target_id": id, "attribution": map[string]any{"mode": "named"},
		"proverb": map[string]any{"text": "Bishaan dhugan manni hin dhabu", "meaning": "Mana bishaan hin dhabu.", "meaning_lang": "om"},
	}, http.StatusCreated)
	if rev.do("GET", "/api/v1/contributions/"+fix["id"].(string), nil, http.StatusOK)["current_proverb"] == nil {
		t.Fatal("reviewer should see the current proverb")
	}
	rev.do("POST", "/api/v1/review/submissions/"+fix["id"].(string)+"/decision", map[string]any{"action": "approve"}, http.StatusOK)
	if v := anon.do("GET", "/api/v1/proverbs/"+id, nil, http.StatusOK); v["version"].(float64) != 2 || v["meaning_lang"] != "om" {
		t.Fatalf("correction not applied: %v", v)
	}
	if h := rev.do("GET", "/api/v1/proverbs/"+id+"/history", nil, http.StatusOK)["revisions"].([]any); len(h) != 2 {
		t.Fatalf("history has %d revisions, want 2", len(h))
	}

	// D5: sharing rules apply to proverbs too.
	bilal.do("POST", "/api/v1/proverbs/"+id+"/sharing", map[string]any{"sharing": "community"}, http.StatusNoContent)
	anon.do("GET", "/api/v1/proverbs/"+id, nil, http.StatusNotFound)
	bilal.do("POST", "/api/v1/proverbs/"+id+"/sharing", map[string]any{"sharing": "public"}, http.StatusForbidden)
	alice.do("POST", "/api/v1/proverbs/"+id+"/sharing", map[string]any{"sharing": "public"}, http.StatusNoContent)

	// D8: the contributor's request hides it at once, and the purge removes everything.
	r := alice.do("POST", "/api/v1/proverbs/"+id+"/removal-requests", map[string]any{"relation": "contributor", "reason": "consent_withdrawn"}, http.StatusCreated)
	anon.do("GET", "/api/v1/proverbs/"+id, nil, http.StatusNotFound)
	if used := anon.do("GET", "/api/v1/entries/"+mana+"/used-in", nil, http.StatusOK)["proverbs"].([]any); len(used) != 0 {
		t.Fatal("hidden proverb still listed on the entry")
	}
	rev.do("GET", "/api/v1/review/proverbs/"+id, nil, http.StatusOK)
	queue := rev.do("GET", "/api/v1/review/removals?status=hidden", nil, http.StatusOK)["items"].([]any)
	if len(queue) != 1 || queue[0].(map[string]any)["item_type"] != "proverb" || queue[0].(map[string]any)["headword"] == "" {
		t.Fatalf("removal queue = %v", queue)
	}
	if _, err := a.Pool.Exec(ctx, "UPDATE consent_removals SET purge_after = now() - interval '1 minute' WHERE id = $1", r["id"]); err != nil {
		t.Fatal(err)
	}
	if n, err := a.Consent.PurgeDue(ctx); err != nil || n != 1 {
		t.Fatalf("PurgeDue = %d, %v", n, err)
	}
	rev.do("GET", "/api/v1/review/proverbs/"+id, nil, http.StatusNotFound)
	for _, q := range []string{
		"SELECT count(*) FROM catalog_item_words WHERE item_id = $1",
		"SELECT count(*) FROM archive_revisions WHERE item_id = $1",
		"SELECT count(*) FROM consent_credits WHERE item_id = $1",
	} {
		var n int
		if err := a.Pool.QueryRow(ctx, q, id).Scan(&n); err != nil || n != 0 {
			t.Errorf("%s = %d, %v; want 0", q, n, err)
		}
	}
}
