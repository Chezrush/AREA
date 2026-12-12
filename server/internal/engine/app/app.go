// Package app wires the engine modes: api, scheduler and worker.
package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Chezrush/AREA/server/internal/platform/config"
	"github.com/Chezrush/AREA/server/internal/platform/queue"
	"github.com/Chezrush/AREA/server/internal/platform/queue/riverq"
	"github.com/Chezrush/AREA/server/internal/platform/service"
)

// Config is the engine configuration, read from ENGINE_* variables.
type Config struct {
	WorkerConcurrency int `env:"WORKER_CONCURRENCY"   envDefault:"10"`
	JobMaxAttempts    int `env:"JOB_MAX_ATTEMPTS"     envDefault:"5"`
}

// Validate refuses a configuration the engine cannot run with.
func (c Config) Validate() error {
	return queue.Config{Concurrency: c.WorkerConcurrency, DefaultMaxAttempts: c.JobMaxAttempts}.Validate()
}

// Setup prepares one engine mode for service.Main.
func Setup(ctx context.Context, rt service.Runtime) (service.Process, error) {
	cfg, err := config.Load[Config](rt.EnvPrefix)
	if err != nil {
		return service.Process{}, err
	}
	if err := cfg.Validate(); err != nil {
		return service.Process{}, err
	}
	switch rt.Mode {
	case "worker":
		return setupWorker(ctx, rt, cfg)
	default:
		return service.Process{}, nil
	}
}

func setupWorker(ctx context.Context, rt service.Runtime, cfg Config) (service.Process, error) {
	if rt.DatabaseURL == "" {
		return service.Process{}, errors.New("engine: DATABASE_URL is required in worker mode")
	}
	pool, err := pgxpool.New(ctx, rt.DatabaseURL)
	if err != nil {
		return service.Process{}, fmt.Errorf("engine: %w", err)
	}

	ws := riverq.NewWorkers()
	if ws.Len() == 0 {
		// Temporary: the first job kinds arrive with the poll job (#68) and the step job (#91).
		rt.Logger.WarnContext(ctx, "worker started without any job kind", slog.Int("concurrency", cfg.WorkerConcurrency))
		return service.Process{Run: idle, Close: pool.Close}, nil
	}

	q, err := riverq.New(pool, queue.Config{Concurrency: cfg.WorkerConcurrency, DefaultMaxAttempts: cfg.JobMaxAttempts}, ws)
	if err != nil {
		pool.Close()
		return service.Process{}, err
	}
	rt.Logger.InfoContext(ctx, "worker started", slog.Int("concurrency", cfg.WorkerConcurrency))
	return service.Process{
		Run:   func(ctx context.Context) error { return q.Run(ctx, rt.ShutdownTimeout) },
		Close: pool.Close,
	}, nil
}

func idle(ctx context.Context) error {
	<-ctx.Done()
	return nil
}
