// Package cursor encodes keyset-pagination positions (S5) as opaque strings.
package cursor

import (
	"encoding/base64"
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"hambaa/internal/platform/apperr"
)

type position struct {
	At time.Time `json:"t"`
	ID uuid.UUID `json:"i"`
}

func Encode(at time.Time, id uuid.UUID) string {
	raw, _ := json.Marshal(position{At: at, ID: id})
	return base64.RawURLEncoding.EncodeToString(raw)
}

// Decode returns the zero position for an empty cursor, i.e. the first page.
func Decode(s string) (time.Time, uuid.UUID, error) {
	if s == "" {
		return time.Time{}, uuid.Nil, nil
	}
	var p position
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil || json.Unmarshal(raw, &p) != nil {
		return time.Time{}, uuid.Nil, apperr.Invalidf("invalid_cursor", "cursor is not valid")
	}
	return p.At, p.ID, nil
}
