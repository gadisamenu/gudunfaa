package identity

import (
	"context"
	"log/slog"
	"time"

	"github.com/riverqueue/river"
)

type cleanupSessionsArgs struct{}

func (cleanupSessionsArgs) Kind() string { return "identity_cleanup_sessions" }

type cleanupSessionsWorker struct {
	river.WorkerDefaults[cleanupSessionsArgs]
	svc *Service
}

func (w *cleanupSessionsWorker) Work(ctx context.Context, _ *river.Job[cleanupSessionsArgs]) error {
	n, err := w.svc.DeleteExpiredSessions(ctx)
	if err == nil && n > 0 {
		slog.InfoContext(ctx, "expired sessions deleted", "count", n)
	}
	return err
}

func (s *Service) RegisterWorkers(w *river.Workers) {
	river.AddWorker(w, &cleanupSessionsWorker{svc: s})
}

func (s *Service) PeriodicJobs() []*river.PeriodicJob {
	return []*river.PeriodicJob{
		river.NewPeriodicJob(river.PeriodicInterval(time.Hour), func() (river.JobArgs, *river.InsertOpts) {
			return cleanupSessionsArgs{}, nil
		}, nil),
	}
}
