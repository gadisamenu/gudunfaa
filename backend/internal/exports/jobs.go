package exports

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/riverqueue/river"
)

type runArgs struct {
	ID uuid.UUID `json:"id"`
}

func (runArgs) Kind() string { return "exports_run" }

type runWorker struct {
	river.WorkerDefaults[runArgs]
	svc *Service
}

func (w *runWorker) Timeout(*river.Job[runArgs]) time.Duration { return 2 * time.Hour }

func (w *runWorker) Work(ctx context.Context, job *river.Job[runArgs]) error {
	return w.svc.Perform(ctx, job.Args.ID)
}

// scheduleArgs starts a scheduled backup or export.
type scheduleArgs struct {
	What  string `json:"what"` // backup | export
	Scope string `json:"scope,omitempty"`
}

func (scheduleArgs) Kind() string { return "exports_schedule" }

type scheduleWorker struct {
	river.WorkerDefaults[scheduleArgs]
	svc *Service
}

func (w *scheduleWorker) Work(ctx context.Context, job *river.Job[scheduleArgs]) error {
	_, err := w.svc.Start(ctx, nil, job.Args.What, job.Args.Scope)
	return err
}

func (s *Service) RegisterWorkers(w *river.Workers) {
	river.AddWorker(w, &runWorker{svc: s})
	river.AddWorker(w, &scheduleWorker{svc: s})
}

// PeriodicJobs: a database backup every day (F24); a public open-data
// export and a full export every week (F25), so a recent copy of the
// content in an open format always exists.
func (s *Service) PeriodicJobs() []*river.PeriodicJob {
	every := func(d time.Duration, args scheduleArgs) *river.PeriodicJob {
		return river.NewPeriodicJob(river.PeriodicInterval(d), func() (river.JobArgs, *river.InsertOpts) {
			return args, nil
		}, nil)
	}
	return []*river.PeriodicJob{
		every(24*time.Hour, scheduleArgs{What: "backup"}),
		every(7*24*time.Hour, scheduleArgs{What: "export", Scope: "public"}),
		every(7*24*time.Hour, scheduleArgs{What: "export", Scope: "full"}),
	}
}
