// Package media stores and plays audio recordings (module M5, F3). An upload
// is kept as the original (never served) and converted by the worker into a
// small mono AAC file that starts playing before it has fully downloaded,
// for slow connections (D11: under 200 KB per 30 s).
package media

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"hambaa/internal/catalog"
	"hambaa/internal/events"
	"hambaa/internal/identity"
	"hambaa/internal/media/mediadb"
	"hambaa/internal/platform/apperr"
	"hambaa/internal/platform/cdn"
	"hambaa/internal/platform/db"
	"hambaa/internal/platform/storage"
)

const (
	MaxUploadBytes = 200 << 20
	MaxPerItem     = 10
	MaxDuration    = 3 * time.Hour
	// Uploads not attached to an approved item, nor waiting in review, are
	// dropped after this long.
	staleAfter = 30 * 24 * time.Hour
)

type Service struct {
	pool    *pgxpool.Pool
	q       *mediadb.Queries
	store   storage.Store
	catalog *catalog.Service
	purger  cdn.Purger
	baseURL string
	ffmpeg  string
	ffprobe string
	river   *river.Client[pgx.Tx]
	// InUse reports which unattached uploads a pending contribution still needs.
	InUse func(ctx context.Context, ids []uuid.UUID) (map[uuid.UUID]bool, error)
}

type Options struct {
	Store   storage.Store
	Purger  cdn.Purger
	BaseURL string
	FFmpeg  string
	FFprobe string
}

func NewService(pool *pgxpool.Pool, cat *catalog.Service, o Options) *Service {
	return &Service{
		pool: pool, q: mediadb.New(pool), store: o.Store, catalog: cat, purger: o.Purger,
		baseURL: o.BaseURL, ffmpeg: o.FFmpeg, ffprobe: o.FFprobe,
	}
}

// UploadInput describes a recording: who is speaking and their consent (D7).
type UploadInput struct {
	Title         string `json:"title"`
	SpeakerMode   string `json:"speaker_mode"` // named | anonymous
	SpeakerName   string `json:"speaker_name"`
	RegionID      string `json:"region_id"`
	ConsentMethod string `json:"consent_method"` // self | spoken | written | recorded
	ConsentDate   string `json:"consent_date"`   // YYYY-MM-DD, required unless self
}

type Recording struct {
	ID         uuid.UUID       `json:"id"`
	Status     string          `json:"status"`
	Title      *string         `json:"title,omitempty"`
	Speaker    *string         `json:"speaker,omitempty"`
	Region     *catalog.Region `json:"region,omitempty"`
	DurationMs *int32          `json:"duration_ms,omitempty"`
	Bytes      *int64          `json:"bytes,omitempty"`
	// Reviewer and uploader view only.
	ConsentMethod string  `json:"consent_method,omitempty"`
	ConsentDate   *string `json:"consent_date,omitempty"`
	Error         *string `json:"error,omitempty"`
}

func optional(s string) *string {
	if s = strings.TrimSpace(s); s == "" {
		return nil
	}
	return &s
}

func (s *Service) validate(ctx context.Context, in *UploadInput) (*time.Time, error) {
	if utf8.RuneCountInString(in.Title) > 200 {
		return nil, apperr.Invalidf("invalid_title", "the title must be at most 200 characters")
	}
	switch in.SpeakerMode {
	case "anonymous":
		in.SpeakerName = ""
	case "named":
		if n := utf8.RuneCountInString(strings.TrimSpace(in.SpeakerName)); n < 1 || n > 80 {
			return nil, apperr.Invalidf("invalid_speaker", "the speaker's name must be 1 to 80 characters")
		}
	default:
		return nil, apperr.Invalidf("invalid_speaker_mode", "speaker must be named or anonymous")
	}
	if in.RegionID != "" {
		_, regions, err := s.catalog.Regions(ctx)
		if err != nil {
			return nil, err
		}
		if _, ok := regions[in.RegionID]; !ok {
			return nil, apperr.Invalidf("unknown_region", "unknown region %q", in.RegionID)
		}
	}
	switch in.ConsentMethod {
	case "self":
		return nil, nil
	case "spoken", "written", "recorded":
	default:
		return nil, apperr.Invalidf("invalid_consent_method", "consent must be self, spoken, written or recorded")
	}
	d, err := time.Parse(time.DateOnly, in.ConsentDate)
	if err != nil || d.After(time.Now().Add(24*time.Hour)) {
		return nil, apperr.Invalidf("invalid_consent_date", "give the date consent was given")
	}
	return &d, nil
}

// Upload stores a recording and queues its conversion. It belongs to the
// uploader until a contribution that names it is approved.
func (s *Service) Upload(ctx context.Context, user *identity.User, r io.Reader, size int64, contentType string, in UploadInput) (Recording, error) {
	contentType = strings.ToLower(strings.TrimSpace(strings.SplitN(contentType, ";", 2)[0]))
	if size <= 0 || size > MaxUploadBytes {
		return Recording{}, apperr.Invalidf("invalid_file", "a recording must be under %d MB", MaxUploadBytes>>20)
	}
	if !strings.HasPrefix(contentType, "audio/") && !strings.HasPrefix(contentType, "video/") && contentType != "application/ogg" && contentType != "application/octet-stream" {
		return Recording{}, apperr.Invalidf("invalid_file", "the file must be an audio recording")
	}
	consentDate, err := s.validate(ctx, &in)
	if err != nil {
		return Recording{}, err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return Recording{}, err
	}
	key := "originals/" + id.String()
	if err := s.store.Put(ctx, key, io.LimitReader(r, MaxUploadBytes), size, contentType); err != nil {
		return Recording{}, fmt.Errorf("media: store upload: %w", err)
	}
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		err := s.q.WithTx(tx).InsertMedia(ctx, mediadb.InsertMediaParams{
			ID: id, UploadedBy: user.ID, OriginalKey: key, OriginalType: contentType, OriginalBytes: size,
			Title: optional(in.Title), SpeakerName: optional(in.SpeakerName), SpeakerMode: in.SpeakerMode,
			RegionID: optional(in.RegionID), ConsentMethod: in.ConsentMethod, ConsentDate: consentDate,
		})
		if err != nil {
			return err
		}
		_, err = s.river.InsertTx(ctx, tx, processArgs{ID: id}, &river.InsertOpts{MaxAttempts: maxAttempts})
		return err
	})
	if err != nil {
		_ = s.store.Delete(context.WithoutCancel(ctx), key)
		return Recording{}, err
	}
	return s.Get(ctx, user, id)
}

func (s *Service) toRecording(ctx context.Context, m mediadb.MediaFile, private bool) Recording {
	r := Recording{ID: m.ID, Status: m.Status, Title: m.Title, DurationMs: m.DurationMs, Bytes: m.Bytes}
	if m.SpeakerMode == "named" {
		r.Speaker = m.SpeakerName
	}
	if m.RegionID != nil {
		if _, regions, err := s.catalog.Regions(ctx); err == nil {
			if reg, ok := regions[*m.RegionID]; ok {
				r.Region = &reg
			}
		}
	}
	if private {
		r.ConsentMethod, r.Error = m.ConsentMethod, m.Error
		if m.ConsentDate != nil {
			d := m.ConsentDate.Format(time.DateOnly)
			r.ConsentDate = &d
		}
	}
	return r
}

// canRead decides who may hear a recording: anyone who can see its item,
// or, before it is attached, the uploader and reviewers.
func (s *Service) canRead(ctx context.Context, viewer *identity.User, m mediadb.MediaFile) (bool, bool, error) {
	private := viewer != nil && (viewer.ID == m.UploadedBy || viewer.Role.AtLeast(identity.RoleReviewer))
	if m.ItemType == nil || m.ItemID == nil {
		return private, private, nil
	}
	visible, err := s.catalog.IsVisible(ctx, viewer, *m.ItemType, *m.ItemID)
	return visible, private, err
}

func (s *Service) Get(ctx context.Context, viewer *identity.User, id uuid.UUID) (Recording, error) {
	m, err := s.q.GetMedia(ctx, id)
	if db.IsNoRows(err) {
		return Recording{}, apperr.NotFoundf("recording not found")
	}
	if err != nil {
		return Recording{}, err
	}
	ok, private, err := s.canRead(ctx, viewer, m)
	if err != nil {
		return Recording{}, err
	}
	if !ok {
		return Recording{}, apperr.NotFoundf("recording not found")
	}
	return s.toRecording(ctx, m, private), nil
}

// ForItem lists the ready recordings of an item the viewer can see.
func (s *Service) ForItem(ctx context.Context, viewer *identity.User, itemType string, itemID uuid.UUID) ([]Recording, error) {
	visible, err := s.catalog.IsVisible(ctx, viewer, itemType, itemID)
	if err != nil {
		return nil, err
	}
	if !visible {
		return nil, apperr.NotFoundf("not found")
	}
	rows, err := s.q.ListItemMedia(ctx, mediadb.ListItemMediaParams{ItemType: &itemType, ItemID: &itemID})
	if err != nil {
		return nil, err
	}
	private := viewer != nil && viewer.Role.AtLeast(identity.RoleReviewer)
	out := make([]Recording, len(rows))
	for i, m := range rows {
		out[i] = s.toRecording(ctx, m, private)
	}
	return out, nil
}

// CheckUsable confirms a contribution may name these uploads.
func (s *Service) CheckUsable(ctx context.Context, user *identity.User, ids []uuid.UUID) error {
	if len(ids) > MaxPerItem {
		return apperr.Invalidf("too_many_recordings", "at most %d recordings at a time", MaxPerItem)
	}
	seen := map[uuid.UUID]bool{}
	for _, id := range ids {
		if seen[id] {
			return apperr.Invalidf("duplicate_recording", "a recording is listed twice")
		}
		seen[id] = true
		m, err := s.q.GetMedia(ctx, id)
		if db.IsNoRows(err) || (err == nil && m.UploadedBy != user.ID) {
			return apperr.Invalidf("unknown_recording", "a recording was not found")
		}
		if err != nil {
			return err
		}
		if m.ItemID != nil {
			return apperr.Invalidf("recording_used", "a recording is already part of the archive")
		}
		if m.Status == "failed" {
			return apperr.Invalidf("recording_failed", "a recording could not be processed; upload it again")
		}
	}
	return nil
}

// AttachTx joins approved uploads to their item, in the approval's transaction.
func (s *Service) AttachTx(ctx context.Context, tx pgx.Tx, owner uuid.UUID, ids []uuid.UUID, itemType string, itemID uuid.UUID) error {
	q := s.q.WithTx(tx)
	existing, err := q.CountItemMedia(ctx, mediadb.CountItemMediaParams{ItemType: &itemType, ItemID: &itemID})
	if err != nil {
		return err
	}
	if int(existing)+len(ids) > MaxPerItem {
		return apperr.Invalidf("too_many_recordings", "an item can have at most %d recordings", MaxPerItem)
	}
	for _, id := range ids {
		m, err := q.GetMediaForUpdate(ctx, id)
		if db.IsNoRows(err) || (err == nil && (m.UploadedBy != owner || m.ItemID != nil)) {
			return apperr.New(apperr.Conflict, "recording_unavailable", "a recording in this contribution is no longer available")
		}
		if err != nil {
			return err
		}
		if m.Status == "failed" {
			return apperr.New(apperr.Conflict, "recording_failed", "a recording in this contribution could not be processed")
		}
		if err := q.AttachMedia(ctx, mediadb.AttachMediaParams{ID: id, ItemType: &itemType, ItemID: &itemID}); err != nil {
			return err
		}
	}
	return nil
}

// HasMedia reports whether an item has recordings, e.g. so a folktale told
// only in audio needs no written text (F6).
func (s *Service) HasMedia(ctx context.Context, itemType string, itemID uuid.UUID) (bool, error) {
	n, err := s.q.CountItemMedia(ctx, mediadb.CountItemMediaParams{ItemType: &itemType, ItemID: &itemID})
	return n > 0, err
}

// Open returns the playable file for a recording the viewer may hear.
func (s *Service) Open(ctx context.Context, viewer *identity.User, id uuid.UUID) (storage.Object, bool, error) {
	m, err := s.q.GetMedia(ctx, id)
	if db.IsNoRows(err) {
		return nil, false, apperr.NotFoundf("recording not found")
	}
	if err != nil {
		return nil, false, err
	}
	ok, _, err := s.canRead(ctx, viewer, m)
	if err != nil {
		return nil, false, err
	}
	if !ok || m.Status != "ready" || m.Key == nil {
		return nil, false, apperr.NotFoundf("recording not found")
	}
	obj, err := s.store.Open(ctx, *m.Key)
	if errors.Is(err, storage.ErrNotFound) {
		return nil, false, apperr.NotFoundf("recording not found")
	}
	public := m.ItemID != nil && viewer == nil
	return obj, public, err
}

// HandleItemEvent clears cached copies of an item's recordings when it is
// hidden, restricted or purged, and deletes the files after a purge (D8).
func (s *Service) HandleItemEvent(ctx context.Context, e events.Event) error {
	itemType, itemID := e.ItemType, e.ItemID
	var ids []uuid.UUID
	var keys []string
	if e.Type == events.ItemPurged {
		rows, err := s.q.DeleteItemMedia(ctx, mediadb.DeleteItemMediaParams{ItemType: &itemType, ItemID: &itemID})
		if err != nil {
			return err
		}
		for _, r := range rows {
			ids, keys = append(ids, r.ID), append(keys, r.OriginalKey)
			if r.Key != nil {
				keys = append(keys, *r.Key)
			}
		}
	} else {
		rows, err := s.q.ListItemMedia(ctx, mediadb.ListItemMediaParams{ItemType: &itemType, ItemID: &itemID})
		if err != nil {
			return err
		}
		for _, r := range rows {
			ids = append(ids, r.ID)
		}
	}
	if len(ids) > 0 {
		urls := make([]string, 0, len(ids)*2)
		for _, id := range ids {
			urls = append(urls, s.baseURL+"/media/"+id.String(), s.baseURL+"/api/v1/media/"+id.String()+"/audio")
		}
		if err := s.purger.Purge(ctx, urls); err != nil {
			return err
		}
	}
	for _, k := range keys {
		if err := s.store.Delete(ctx, k); err != nil {
			return err
		}
	}
	return nil
}

// CleanStale deletes uploads that never became part of an item and that no
// contribution in review still names.
func (s *Service) CleanStale(ctx context.Context) (int, error) {
	rows, err := s.q.ListStaleUploads(ctx, time.Now().Add(-staleAfter))
	if err != nil || len(rows) == 0 {
		return 0, err
	}
	ids := make([]uuid.UUID, len(rows))
	for i, r := range rows {
		ids[i] = r.ID
	}
	inUse := map[uuid.UUID]bool{}
	if s.InUse != nil {
		if inUse, err = s.InUse(ctx, ids); err != nil {
			return 0, err
		}
	}
	n := 0
	for _, r := range rows {
		if inUse[r.ID] {
			continue
		}
		deleted, err := s.q.DeleteUnattachedMedia(ctx, r.ID)
		if err != nil {
			return n, err
		}
		if deleted == 0 {
			continue // attached meanwhile
		}
		_ = s.store.Delete(ctx, r.OriginalKey)
		if r.Key != nil {
			_ = s.store.Delete(ctx, *r.Key)
		}
		n++
	}
	if n > 0 {
		slog.InfoContext(ctx, "stale uploads deleted", "count", n)
	}
	return n, nil
}
