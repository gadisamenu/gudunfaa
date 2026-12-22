package app

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/jackc/pgx/v5/pgxpool"

	"hambaa/internal/platform/config"
	"hambaa/internal/platform/db"
)

// Bootstrap loads config, sets up JSON logging and opens the database pool.
// The returned context is cancelled on SIGINT or SIGTERM.
func Bootstrap() (context.Context, context.CancelFunc, config.Config, *pgxpool.Pool, error) {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)

	cfg, err := config.Load()
	if err != nil {
		return ctx, stop, cfg, nil, err
	}
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: cfg.LogLevel})))

	pool, err := db.Open(ctx, cfg.DatabaseURL, cfg.DBMaxConns)
	if err != nil {
		return ctx, stop, cfg, nil, fmt.Errorf("database: %w", err)
	}
	return ctx, stop, cfg, pool, nil
}
