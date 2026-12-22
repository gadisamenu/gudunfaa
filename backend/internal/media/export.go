package media

import (
	"context"
	"io"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"hambaa/internal/media/mediadb"
	"hambaa/internal/platform/storage"
)

// Export and import of recordings (F25).

// FileRecord is a recording's full record, including consent (D7).
type FileRecord struct {
	ID            uuid.UUID  `json:"id"`
	ItemType      *string    `json:"item_type"`
	ItemID        *uuid.UUID `json:"item_id"`
	UploadedBy    uuid.UUID  `json:"uploaded_by"`
	Status        string     `json:"status"`
	OriginalKey   string     `json:"original_key"`
	OriginalType  string     `json:"original_type"`
	OriginalBytes int64      `json:"original_bytes"`
	Key           *string    `json:"key"`
	Bytes         *int64     `json:"bytes"`
	DurationMs    *int32     `json:"duration_ms"`
	Error         *string    `json:"error,omitempty"`
	Title         *string    `json:"title"`
	SpeakerName   *string    `json:"speaker_name"`
	SpeakerMode   string     `json:"speaker_mode"`
	RegionID      *string    `json:"region_id"`
	ConsentMethod string     `json:"consent_method"`
	ConsentDate   *time.Time `json:"consent_date"`
	CreatedAt     time.Time  `json:"created_at"`
	AttachedAt    *time.Time `json:"attached_at"`
}

func (s *Service) ExportItem(ctx context.Context, itemType string, itemID uuid.UUID) ([]FileRecord, error) {
	rows, err := s.q.ListItemMediaForExport(ctx, mediadb.ListItemMediaForExportParams{ItemType: &itemType, ItemID: &itemID})
	if err != nil {
		return nil, err
	}
	out := make([]FileRecord, len(rows))
	for i, m := range rows {
		out[i] = FileRecord(m)
	}
	return out, nil
}

// PublicRecording is what an open-data export says about a recording.
type PublicRecording struct {
	File       string  `json:"file"`
	Title      *string `json:"title,omitempty"`
	Speaker    *string `json:"speaker,omitempty"`
	RegionID   *string `json:"region_id,omitempty"`
	DurationMs *int32  `json:"duration_ms,omitempty"`
}

func Public(m FileRecord) PublicRecording {
	p := PublicRecording{File: "media/" + m.ID.String() + ".m4a", Title: m.Title, RegionID: m.RegionID, DurationMs: m.DurationMs}
	if m.SpeakerMode == "named" {
		p.Speaker = m.SpeakerName
	}
	return p
}

func (s *Service) OpenKey(ctx context.Context, key string) (storage.Object, error) {
	return s.store.Open(ctx, key)
}

// ImportTx restores a recording's record and stores its file.
func (s *Service) ImportTx(ctx context.Context, tx pgx.Tx, m FileRecord, playable, original io.Reader) error {
	if m.Key != nil && playable != nil {
		if err := s.store.Put(ctx, *m.Key, playable, -1, "audio/mp4"); err != nil {
			return err
		}
	}
	if original != nil {
		if err := s.store.Put(ctx, m.OriginalKey, original, -1, m.OriginalType); err != nil {
			return err
		}
	}
	return s.q.WithTx(tx).ImportMedia(ctx, mediadb.ImportMediaParams{
		ID: m.ID, ItemType: m.ItemType, ItemID: m.ItemID, UploadedBy: m.UploadedBy, Status: m.Status,
		OriginalKey: m.OriginalKey, OriginalType: m.OriginalType, OriginalBytes: m.OriginalBytes, Key: m.Key, Bytes: m.Bytes,
		DurationMs: m.DurationMs, Error: m.Error, Title: m.Title, SpeakerName: m.SpeakerName, SpeakerMode: m.SpeakerMode,
		RegionID: m.RegionID, ConsentMethod: m.ConsentMethod, ConsentDate: m.ConsentDate, CreatedAt: m.CreatedAt, AttachedAt: m.AttachedAt,
	})
}
