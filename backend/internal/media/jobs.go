package media

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"

	"hambaa/internal/media/mediadb"
	"hambaa/internal/platform/db"
)

const maxAttempts = 5

// SetClient gives the service the job queue it inserts processing jobs into.
func (s *Service) SetClient(c *river.Client[pgx.Tx]) { s.river = c }

type processArgs struct {
	ID uuid.UUID `json:"id"`
}

func (processArgs) Kind() string { return "media_process" }

type processWorker struct {
	river.WorkerDefaults[processArgs]
	svc *Service
}

func (w *processWorker) Timeout(*river.Job[processArgs]) time.Duration { return 45 * time.Minute }

func (w *processWorker) Work(ctx context.Context, job *river.Job[processArgs]) error {
	err := w.svc.Process(ctx, job.Args.ID)
	var bad badFile
	if errors.As(err, &bad) || (err != nil && job.Attempt >= maxAttempts) {
		msg := "the recording could not be processed"
		if errors.As(err, &bad) {
			msg = string(bad)
		}
		slog.WarnContext(ctx, "media processing failed", "id", job.Args.ID, "err", err)
		return w.svc.q.MarkMediaFailed(ctx, mediadb.MarkMediaFailedParams{ID: job.Args.ID, Error: &msg})
	}
	return err
}

type cleanArgs struct{}

func (cleanArgs) Kind() string { return "media_clean_stale" }

type cleanWorker struct {
	river.WorkerDefaults[cleanArgs]
	svc *Service
}

func (w *cleanWorker) Work(ctx context.Context, _ *river.Job[cleanArgs]) error {
	_, err := w.svc.CleanStale(ctx)
	return err
}

func (s *Service) RegisterWorkers(w *river.Workers) {
	river.AddWorker(w, &processWorker{svc: s})
	river.AddWorker(w, &cleanWorker{svc: s})
}

func (s *Service) PeriodicJobs() []*river.PeriodicJob {
	return []*river.PeriodicJob{
		river.NewPeriodicJob(river.PeriodicInterval(6*time.Hour), func() (river.JobArgs, *river.InsertOpts) {
			return cleanArgs{}, nil
		}, nil),
	}
}

// badFile is a problem with the upload itself; retrying will not help.
type badFile string

func (b badFile) Error() string { return string(b) }

// Containers ffprobe may report for phone and recorder files. Anything else
// is refused before ffmpeg decodes it.
var allowedFormats = map[string]bool{
	"mp3": true, "wav": true, "ogg": true, "flac": true, "aac": true, "amr": true,
	"mov": true, "mp4": true, "m4a": true, "3gp": true, "matroska": true, "webm": true, "aiff": true,
}

type probe struct {
	Format struct {
		FormatName string `json:"format_name"`
		Duration   string `json:"duration"`
	} `json:"format"`
	Streams []struct {
		CodecType string `json:"codec_type"`
	} `json:"streams"`
}

// Process converts an upload into the playable file: mono AAC at 48 kbps,
// metadata removed (phone recordings can carry location), moov atom first
// so playback starts before the download finishes.
func (s *Service) Process(ctx context.Context, id uuid.UUID) error {
	m, err := s.q.GetMedia(ctx, id)
	if db.IsNoRows(err) {
		return nil
	}
	if err != nil || m.Status != "processing" {
		return err
	}
	dir, err := os.MkdirTemp("", "media-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	in, out := filepath.Join(dir, "in"), filepath.Join(dir, "out.m4a")

	src, err := s.store.Open(ctx, m.OriginalKey)
	if err != nil {
		return fmt.Errorf("open original: %w", err)
	}
	f, err := os.Create(in)
	if err == nil {
		_, err = io.Copy(f, src)
		if cerr := f.Close(); err == nil {
			err = cerr
		}
	}
	src.Close()
	if err != nil {
		return err
	}

	raw, err := s.run(ctx, s.ffprobe, "-v", "error", "-show_entries", "format=format_name,duration:stream=codec_type", "-of", "json", in)
	if err != nil {
		return badFile("the file is not a recording we can read")
	}
	var p probe
	if json.Unmarshal(raw, &p) != nil {
		return badFile("the file is not a recording we can read")
	}
	known, audio := false, false
	for _, name := range strings.Split(p.Format.FormatName, ",") {
		known = known || allowedFormats[name]
	}
	for _, st := range p.Streams {
		audio = audio || st.CodecType == "audio"
	}
	if !known || !audio {
		return badFile("the file is not an audio recording in a known format")
	}
	secs, _ := strconv.ParseFloat(p.Format.Duration, 64)
	if secs <= 0 || math.IsNaN(secs) || secs > MaxDuration.Seconds() {
		return badFile("a recording must be between 1 second and 3 hours long")
	}

	if _, err := s.run(ctx, s.ffmpeg, "-nostdin", "-hide_banner", "-loglevel", "error", "-y", "-i", in,
		"-vn", "-sn", "-dn", "-map_metadata", "-1", "-ac", "1", "-ar", "24000",
		"-c:a", "aac", "-b:a", "48k", "-movflags", "+faststart", "-f", "mp4", out); err != nil {
		return badFile("the recording could not be converted")
	}
	info, err := os.Stat(out)
	if err != nil {
		return err
	}
	of, err := os.Open(out)
	if err != nil {
		return err
	}
	defer of.Close()
	key := "audio/" + id.String() + ".m4a"
	if err := s.store.Put(ctx, key, of, info.Size(), "audio/mp4"); err != nil {
		return err
	}
	size, ms := info.Size(), int32(secs*1000)
	return s.q.MarkMediaReady(ctx, mediadb.MarkMediaReadyParams{ID: id, Key: &key, Bytes: &size, DurationMs: &ms})
}

func (s *Service) run(ctx context.Context, name string, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("%s: %w: %s", filepath.Base(name), err, strings.TrimSpace(stderr.String()))
	}
	return stdout.Bytes(), nil
}
