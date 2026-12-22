package app

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"hambaa/internal/identity"
)

func newUser(t *testing.T, a *App, srv *httptest.Server, email, name string, role identity.Role) *client {
	t.Helper()
	anon := &client{t: t, base: srv.URL}
	session := anon.do("POST", "/api/v1/auth/register", map[string]string{
		"email": email, "display_name": name, "password": "a long enough password",
	}, http.StatusCreated)
	if role != identity.RoleContributor {
		if err := a.Identity.SetRole(context.Background(), email, role); err != nil {
			t.Fatal(err)
		}
	}
	return &client{t: t, base: srv.URL, token: session["token"].(string)}
}

func entryPayload(headword, definition string) map[string]any {
	return map[string]any{
		"headword": headword,
		"senses":   []map[string]any{{"definition": definition, "definition_lang": "en", "region_id": "arsii"}},
	}
}

func TestContributionReviewAndConsent(t *testing.T) {
	a, srv := testApp(t)
	ctx := context.Background()
	anon := &client{t: t, base: srv.URL}
	alice := newUser(t, a, srv, "alice@example.org", "Alice", identity.RoleContributor)
	bilal := newUser(t, a, srv, "bilal@example.org", "Bilal", identity.RoleContributor)
	chaltu := newUser(t, a, srv, "chaltu@example.org", "Chaltu", identity.RoleContributor)
	rev := newUser(t, a, srv, "rev@example.org", "Reviewer", identity.RoleReviewer)
	admin := newUser(t, a, srv, "admin@example.org", "Admin", identity.RoleAdmin)

	// F9 + F11: Alice submits on behalf of an elder who prefers to stay anonymous.
	sub := alice.do("POST", "/api/v1/contributions", map[string]any{
		"kind":        "new_entry",
		"entry":       map[string]any{"headword": "Gaarii", "sharing": "community", "senses": []map[string]any{{"definition": "good", "definition_lang": "en"}}},
		"attribution": map[string]any{"mode": "named"},
		"holder":      map[string]any{"attribution": "anonymous", "relationship": "grandmother", "consent_method": "spoken", "consent_date": "2026-12-01"},
	}, http.StatusCreated)
	subID := sub["id"].(string)
	if sub["status"] != "pending" {
		t.Fatalf("new submission status = %v", sub["status"])
	}
	if items := anon.do("GET", "/api/v1/entries?q=gaarii", nil, http.StatusOK)["items"].([]any); len(items) != 0 {
		t.Fatal("unreviewed contributions must not be public (N6)")
	}
	bilal.do("GET", "/api/v1/contributions/"+subID, nil, http.StatusNotFound)
	alice.do("POST", "/api/v1/review/submissions/"+subID+"/decision", map[string]any{"action": "approve"}, http.StatusForbidden)

	// F13: review needs a note to send back; contributor resubmits.
	rev.do("POST", "/api/v1/review/submissions/"+subID+"/decision", map[string]any{"action": "request_changes"}, http.StatusBadRequest)
	rev.do("POST", "/api/v1/review/submissions/"+subID+"/decision", map[string]any{"action": "request_changes", "note": "add the region"}, http.StatusOK)
	alice.do("PUT", "/api/v1/contributions/"+subID, map[string]any{
		"entry":       map[string]any{"headword": "Gaarii", "sharing": "community", "senses": []map[string]any{{"definition": "good, fine", "definition_lang": "en", "region_id": "arsii"}}},
		"attribution": map[string]any{"mode": "named"},
		"holder":      map[string]any{"attribution": "anonymous", "relationship": "grandmother", "consent_method": "spoken", "consent_date": "2026-12-01"},
	}, http.StatusOK)
	if queue := rev.do("GET", "/api/v1/review/submissions?status=pending", nil, http.StatusOK)["items"].([]any); len(queue) != 1 {
		t.Fatalf("pending queue = %d, want 1", len(queue))
	}

	// D5: reviewers may restrict, not widen, sharing.
	rev.do("POST", "/api/v1/review/submissions/"+subID+"/decision", map[string]any{"action": "approve", "sharing": "public"}, http.StatusBadRequest)
	approved := rev.do("POST", "/api/v1/review/submissions/"+subID+"/decision", map[string]any{"action": "approve"}, http.StatusOK)
	entryID := approved["result_id"].(string)

	anon.do("GET", "/api/v1/entries/"+entryID, nil, http.StatusNotFound)
	bilal.do("GET", "/api/v1/entries/"+entryID, nil, http.StatusOK)
	credits := bilal.do("GET", "/api/v1/entries/"+entryID+"/credits", nil, http.StatusOK)["credits"].([]any)
	if len(credits) != 2 || credits[0].(map[string]any)["name"] != nil || credits[1].(map[string]any)["name"] != "Alice" {
		t.Fatalf("credits should show an anonymous knowledge holder and Alice: %v", credits)
	}

	// Reviewers cannot approve their own work (D6).
	own := rev.do("POST", "/api/v1/contributions", map[string]any{
		"kind": "new_entry", "entry": entryPayload("Dhugaa", "truth"), "attribution": map[string]any{"mode": "anonymous"},
	}, http.StatusCreated)
	rev.do("POST", "/api/v1/review/submissions/"+own["id"].(string)+"/decision", map[string]any{"action": "approve"}, http.StatusForbidden)

	// F12: a near-duplicate is flagged, not merged; approving it is refused.
	dup := chaltu.do("POST", "/api/v1/contributions", map[string]any{
		"kind": "new_entry", "entry": entryPayload("gaari", "good"), "attribution": map[string]any{"mode": "named"},
	}, http.StatusCreated)
	if dup["duplicate_of"] != entryID {
		t.Fatalf("duplicate_of = %v, want %s", dup["duplicate_of"], entryID)
	}
	if d := rev.do("GET", "/api/v1/contributions/"+dup["id"].(string), nil, http.StatusOK)["duplicates"].([]any); len(d) == 0 {
		t.Fatal("reviewer should see likely duplicates")
	}
	rev.do("POST", "/api/v1/review/submissions/"+dup["id"].(string)+"/decision", map[string]any{"action": "reject", "note": "same word as Gaarii"}, http.StatusOK)
	same := chaltu.do("POST", "/api/v1/contributions", map[string]any{
		"kind": "new_entry", "entry": entryPayload("GAARII", "good"), "attribution": map[string]any{"mode": "named"},
	}, http.StatusCreated)
	rev.do("POST", "/api/v1/review/submissions/"+same["id"].(string)+"/decision", map[string]any{"action": "approve"}, http.StatusConflict)

	// F10: Bilal corrects the entry under a chosen name; a stale correction is refused.
	correction := map[string]any{
		"kind": "change_entry", "target_id": entryID,
		"entry": map[string]any{"headword": "Gaarii", "senses": []map[string]any{
			{"definition": "good, fine", "definition_lang": "en", "region_id": "arsii"},
			{"definition": "kan gaarii", "definition_lang": "om", "region_id": "booranaa"},
		}},
		"attribution": map[string]any{"mode": "chosen_name", "name": "B."},
	}
	fix := bilal.do("POST", "/api/v1/contributions", correction, http.StatusCreated)
	stale := chaltu.do("POST", "/api/v1/contributions", correction, http.StatusCreated)
	rev.do("POST", "/api/v1/review/submissions/"+fix["id"].(string)+"/decision", map[string]any{"action": "approve"}, http.StatusOK)
	rev.do("POST", "/api/v1/review/submissions/"+stale["id"].(string)+"/decision", map[string]any{"action": "approve"}, http.StatusConflict)

	entry := bilal.do("GET", "/api/v1/entries/"+entryID, nil, http.StatusOK)
	if entry["version"].(float64) != 2 || len(entry["senses"].([]any)) != 2 || entry["sharing"] != "community" {
		t.Fatalf("correction not applied as expected: %v", entry)
	}
	if h := rev.do("GET", "/api/v1/entries/"+entryID+"/history", nil, http.StatusOK)["revisions"].([]any); len(h) != 2 {
		t.Fatalf("history has %d revisions, want 2", len(h))
	}

	// D5 sharing: a later contributor can restrict but not widen; the original can widen.
	bilal.do("POST", "/api/v1/entries/"+entryID+"/sharing", map[string]any{"sharing": "public"}, http.StatusForbidden)
	alice.do("POST", "/api/v1/entries/"+entryID+"/sharing", map[string]any{"sharing": "public"}, http.StatusNoContent)
	anon.do("GET", "/api/v1/entries/"+entryID, nil, http.StatusOK)

	// F17: an "incorrect" request leaves the item visible until decided.
	r1 := chaltu.do("POST", "/api/v1/entries/"+entryID+"/removal-requests", map[string]any{"relation": "other", "reason": "incorrect"}, http.StatusCreated)
	anon.do("GET", "/api/v1/entries/"+entryID, nil, http.StatusOK)
	rev.do("POST", "/api/v1/review/removals/"+r1["id"].(string)+"/decision", map[string]any{"action": "reject", "note": "checked with speakers"}, http.StatusOK)

	// A sensitivity request hides it at once, everywhere readers look.
	r2 := chaltu.do("POST", "/api/v1/entries/"+entryID+"/removal-requests", map[string]any{"relation": "family", "reason": "sensitive"}, http.StatusCreated)
	anon.do("GET", "/api/v1/entries/"+entryID, nil, http.StatusNotFound)
	if items := anon.do("GET", "/api/v1/entries?q=gaarii", nil, http.StatusOK)["items"].([]any); len(items) != 0 {
		t.Fatal("hidden entry still appears in search")
	}
	rev.do("GET", "/api/v1/review/entries/"+entryID, nil, http.StatusOK)
	upheld := rev.do("POST", "/api/v1/review/removals/"+r2["id"].(string)+"/decision", map[string]any{"action": "uphold"}, http.StatusOK)
	if upheld["status"] != "hidden" || upheld["purge_after"] == nil {
		t.Fatalf("upheld removal = %v", upheld)
	}
	rev.do("POST", "/api/v1/review/removals/"+r2["id"].(string)+"/decision", map[string]any{"action": "restore", "note": "x"}, http.StatusForbidden)
	admin.do("POST", "/api/v1/review/removals/"+r2["id"].(string)+"/decision", map[string]any{"action": "restore", "note": "family agreed"}, http.StatusOK)
	anon.do("GET", "/api/v1/entries/"+entryID, nil, http.StatusOK)

	// The contributor's own request hides immediately; after 30 days it is purged.
	own2 := alice.do("POST", "/api/v1/entries/"+entryID+"/removal-requests", map[string]any{"relation": "contributor", "reason": "consent_withdrawn"}, http.StatusCreated)
	if own2["status"] != "hidden" {
		t.Fatalf("own removal status = %v", own2["status"])
	}
	anon.do("GET", "/api/v1/entries/"+entryID, nil, http.StatusNotFound)

	if _, err := a.Pool.Exec(ctx, "UPDATE consent_removals SET purge_after = now() - interval '1 minute' WHERE id = $1", own2["id"]); err != nil {
		t.Fatal(err)
	}
	if n, err := a.Consent.PurgeDue(ctx); err != nil || n != 1 {
		t.Fatalf("PurgeDue = %d, %v", n, err)
	}
	rev.do("GET", "/api/v1/review/entries/"+entryID, nil, http.StatusNotFound)

	assertCount := func(query string, want int) {
		t.Helper()
		var n int
		if err := a.Pool.QueryRow(ctx, query, entryID).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n != want {
			t.Errorf("%s: got %d, want %d", query, n, want)
		}
	}
	assertCount("SELECT count(*) FROM archive_revisions WHERE item_id = $1", 0)
	assertCount("SELECT count(*) FROM consent_credits WHERE item_id = $1", 0)
	assertCount("SELECT count(*) FROM events_log WHERE item_id = $1 AND type = 'item.purged'", 1)

	assertWorkerDeliversEvents(t, a, -1)
	assertCount("SELECT count(*) FROM contributions_submissions WHERE (result_id = $1 OR target_id = $1) AND payload <> '{}'", 0)
}
