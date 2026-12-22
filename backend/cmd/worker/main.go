// Command worker runs background jobs and event delivery. Scale it
// separately from the API by running more instances.
package main

import (
	"context"
	"log/slog"
	"os"
	"time"

	"hambaa/internal/app"
)

func main() {
	if err := run(); err != nil {
		slog.Error("worker stopped", "err", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop, cfg, pool, err := app.Bootstrap()
	defer stop()
	if err != nil {
		return err
	}
	defer pool.Close()

	a, err := app.New(cfg, pool, app.Options{RunJobs: true})
	if err != nil {
		return err
	}
	if err := a.River.Start(ctx); err != nil {
		return err
	}
	slog.Info("worker started", "env", cfg.Env)

	<-ctx.Done()
	slog.Info("worker shutting down")
	stopCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	return a.River.Stop(stopCtx)
}
