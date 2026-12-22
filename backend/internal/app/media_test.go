package app

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/google/uuid"

	"hambaa/internal/events"
	"hambaa/internal/identity"
)

func upload(t *testing.T, c *client, file string, fields map[string]string, want int) map[string]any {
	t.Helper()
	var body bytes.Buffer
	w := multipart.NewWriter(&body)
	for k, v := range fields {
		_ = w.WriteField(k, v)
	}
	h := make(map[string][]string)
	h["Content-Disposition"] = []string{`form-data; name="file"; filename="` + filepath.Base(file) + `"`}
	h["Content-Type"] = []string{"audio/wav"}
	part, _ := w.CreatePart(h)
	raw, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	_, _ = part.Write(raw)
	_ = w.Close()
	req, _ := http.NewRequest("POST", c.base+"/api/v1/media", &body)
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+c.token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	out, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != want {
		t.Fatalf("upload: status %d, want %d: %s", resp.StatusCode, want, out)
	}
	m := map[string]any{}
	_ = json.Unmarshal(out, &m)
	return m
}

// F3 + F6: a folktale told only in audio is uploaded, converted, reviewed,
// played with range requests, and deleted with its item.
func TestMediaFlow(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed")
	}
	a, srv := testApp(t)
	ctx := context.Background()
	anon := &client{t: t, base: srv.URL}
	alice := newUser(t, a, srv, "alice@example.org", "Alice", identity.RoleContributor)
	bilal := newUser(t, a, srv, "bilal@example.org", "Bilal", identity.RoleContributor)
	rev := newUser(t, a, srv, "rev@example.org", "Reviewer", identity.RoleReviewer)

	dir := t.TempDir()
	wav := filepath.Join(dir, "tone.wav")
	if out, err := exec.Command("ffmpeg", "-loglevel", "error", "-f", "lavfi", "-i", "sine=frequency=440:duration=30", "-ac", "2", wav).CombinedOutput(); err != nil {
		t.Fatalf("make test audio: %v %s", err, out)
	}
	notAudio := filepath.Join(dir, "notes.wav")
	_ = os.WriteFile(notAudio, []byte("plain text, not a recording"), 0o600)

	meta := map[string]string{"speaker_mode": "named", "speaker_name": "Sample Speaker", "region_id": "gujii", "consent_method": "recorded", "consent_date": "2026-12-01"}
	upload(t, alice, wav, map[string]string{"speaker_mode": "named", "consent_method": "self"}, http.StatusBadRequest)
	upload(t, alice, wav, map[string]string{"speaker_mode": "anonymous", "consent_method": "spoken"}, http.StatusBadRequest)
	rec := upload(t, alice, wav, meta, http.StatusCreated)
	bad := upload(t, alice, notAudio, meta, http.StatusCreated)
	if rec["status"] != "processing" {
		t.Fatalf("upload = %v", rec)
	}
	recID, badID := uuid.MustParse(rec["id"].(string)), uuid.MustParse(bad["id"].(string))
	if err := a.Media.Process(ctx, badID); err == nil {
		t.Fatal("a text file must not be accepted as audio")
	}
	if err := a.Media.Process(ctx, recID); err != nil {
		t.Fatal(err)
	}
	got := alice.do("GET", "/api/v1/media/"+recID.String(), nil, http.StatusOK)
	if got["status"] != "ready" || got["bytes"].(float64) > 200*1024 || got["consent_method"] != "recorded" {
		t.Fatalf("processed = %v (D11: under 200 KB per 30 s)", got)
	}
	bilal.do("GET", "/api/v1/media/"+recID.String(), nil, http.StatusNotFound)

	// Someone else cannot use Alice's upload; Alice can, without written text.
	bilal.do("POST", "/api/v1/contributions", map[string]any{
		"kind": "new_work", "media": []string{recID.String()}, "attribution": map[string]any{"mode": "named"},
		"work": map[string]any{"collection": "folktale", "title": "Sample audio tale"},
	}, http.StatusBadRequest)
	alice.do("POST", "/api/v1/contributions", map[string]any{
		"kind": "new_work", "attribution": map[string]any{"mode": "named"},
		"work": map[string]any{"collection": "folktale", "title": "Sample audio tale", "audio": true},
	}, http.StatusBadRequest)
	sub := alice.do("POST", "/api/v1/contributions", map[string]any{
		"kind": "new_work", "media": []string{recID.String()}, "attribution": map[string]any{"mode": "named"},
		"work": map[string]any{"collection": "folktale", "title": "Sample audio tale"},
	}, http.StatusCreated)
	rev.do("GET", "/api/v1/media/"+recID.String(), nil, http.StatusOK)
	tale := rev.do("POST", "/api/v1/review/submissions/"+sub["id"].(string)+"/decision", map[string]any{"action": "approve"}, http.StatusOK)["result_id"].(string)

	items := anon.do("GET", "/api/v1/works/"+tale+"/media", nil, http.StatusOK)["items"].([]any)
	if len(items) != 1 || items[0].(map[string]any)["speaker"] != "Sample Speaker" || items[0].(map[string]any)["consent_method"] != nil {
		t.Fatalf("public recordings = %v", items)
	}
	req, _ := http.NewRequest("GET", srv.URL+"/api/v1/media/"+recID.String()+"/audio", nil)
	req.Header.Set("Range", "bytes=0-99")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusPartialContent || len(body) != 100 || resp.Header.Get("Content-Type") != "audio/mp4" {
		t.Fatalf("range request: %d, %d bytes, %s", resp.StatusCode, len(body), resp.Header.Get("Content-Type"))
	}

	// D8: purging the item removes the recordings and their files.
	if err := a.Media.HandleItemEvent(ctx, events.Event{Type: events.ItemPurged, ItemType: "work", ItemID: uuid.MustParse(tale)}); err != nil {
		t.Fatal(err)
	}
	anon.do("GET", "/api/v1/media/"+recID.String()+"/audio", nil, http.StatusNotFound)
	left, _ := filepath.Glob(filepath.Join(a.Config.MediaDir, "*", recID.String()+"*"))
	if len(left) != 0 {
		t.Fatalf("files left after purge: %v", left)
	}
}
