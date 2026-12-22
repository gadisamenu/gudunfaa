// Package httpx holds JSON helpers, error mapping, cache headers and middleware.
package httpx

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5/middleware"

	"hambaa/internal/platform/apperr"
)

const maxBodyBytes = 1 << 20

func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func Decode(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return apperr.Invalidf("invalid_json", "request body is not valid JSON: %v", err)
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return apperr.Invalidf("invalid_json", "request body must contain a single JSON object")
	}
	return nil
}

var statusByKind = map[apperr.Kind]int{
	apperr.Invalid:      http.StatusBadRequest,
	apperr.Unauthorized: http.StatusUnauthorized,
	apperr.Forbidden:    http.StatusForbidden,
	apperr.NotFound:     http.StatusNotFound,
	apperr.Conflict:     http.StatusConflict,
	apperr.RateLimited:  http.StatusTooManyRequests,
}

type errorBody struct {
	Error struct {
		Code    string         `json:"code"`
		Message string         `json:"message"`
		Details map[string]any `json:"details,omitempty"`
	} `json:"error"`
}

// WriteError sends known errors as-is and hides internal ones behind a 500.
func WriteError(w http.ResponseWriter, r *http.Request, err error) {
	NoStore(w)
	var body errorBody
	var ae *apperr.Error
	if errors.As(err, &ae) {
		body.Error.Code, body.Error.Message, body.Error.Details = ae.Code, ae.Message, ae.Details
		WriteJSON(w, statusByKind[ae.Kind], body)
		return
	}
	slog.ErrorContext(r.Context(), "request failed", "err", err, "path", r.URL.Path, "request_id", middleware.GetReqID(r.Context()))
	body.Error.Code, body.Error.Message = "internal", "something went wrong"
	WriteJSON(w, http.StatusInternalServerError, body)
}

// CachePublic lets the CDN keep a response for sMaxAge seconds (S1).
// Only use it for content every visitor may see.
func CachePublic(w http.ResponseWriter, sMaxAge int) {
	w.Header().Set("Cache-Control", fmt.Sprintf("public, max-age=60, s-maxage=%d, stale-while-revalidate=60", sMaxAge))
}

func NoStore(w http.ResponseWriter) {
	w.Header().Set("Cache-Control", "private, no-store")
}

func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ww := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		next.ServeHTTP(ww, r)
		slog.InfoContext(r.Context(), "http",
			"method", r.Method,
			"path", r.URL.Path,
			"status", ww.Status(),
			"bytes", ww.BytesWritten(),
			"duration_ms", time.Since(start).Milliseconds(),
			"request_id", middleware.GetReqID(r.Context()),
		)
	})
}
