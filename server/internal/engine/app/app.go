// Package app wires the engine modes: api, scheduler and worker.
package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	"github.com/Chezrush/AREA/server/internal/engine/grpcapi"
	"github.com/Chezrush/AREA/server/internal/engine/hooks"
	"github.com/Chezrush/AREA/server/internal/engine/ingest"
	"github.com/Chezrush/AREA/server/internal/engine/runs"
	"github.com/Chezrush/AREA/server/internal/engine/scheduler"
	"github.com/Chezrush/AREA/server/internal/platform/clock"
	"github.com/Chezrush/AREA/server/internal/platform/config"
	"github.com/Chezrush/AREA/server/internal/platform/queue"
	"github.com/Chezrush/AREA/server/internal/platform/queue/riverq"
	"github.com/Chezrush/AREA/server/internal/platform/service"
)

// Config is the engine configuration, read from ENGINE_* variables.
type Config struct {
	WorkerConcurrency int           `env:"WORKER_CONCURRENCY"   envDefault:"10"`
	JobMaxAttempts    int           `env:"JOB_MAX_ATTEMPTS"     envDefault:"5"`
	PollInterval      time.Duration `env:"POLL_INTERVAL"        envDefault:"1m"`
	SchedulerTick     time.Duration `env:"SCHEDULER_TICK"       envDefault:"5s"`
	SchedulerBatch    int           `env:"SCHEDULER_BATCH"      envDefault:"100"`
}

// Validate refuses a configuration the engine cannot run with.
func (c Config) Validate() error {
	if c.PollInterval < time.Second {
		return errors.New("engine: POLL_INTERVAL must be at least 1s")
	}
	if c.SchedulerTick < 100*time.Millisecond {
		return errors.New("engine: SCHEDULER_TICK must be at least 100ms")
	}
	if c.SchedulerBatch < 1 || c.SchedulerBatch > 10000 {
		return errors.New("engine: SCHEDULER_BATCH must be between 1 and 10000")
	}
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
	case "api":
		return setupAPI(ctx, rt, cfg)
	case "scheduler":
		return setupScheduler(ctx, rt, cfg)
	default:
		return service.Process{}, nil
	}
}

// setupAPI serves EngineService; its queue only enqueues.
func setupAPI(ctx context.Context, rt service.Runtime, cfg Config) (service.Process, error) {
	pool, err := openPool(ctx, rt)
	if err != nil {
		return service.Process{}, err
	}
	q, err := riverq.New(pool, queue.Config{Concurrency: cfg.WorkerConcurrency, DefaultMaxAttempts: cfg.JobMaxAttempts}, nil)
	if err != nil {
		pool.Close()
		return service.Process{}, err
	}
	enginev1.RegisterEngineServiceServer(rt.GRPC, grpcapi.New(ingest.New(pool, q), hooks.New(pool, clock.System{}, cfg.PollInterval), runs.New(pool), rt.Logger))
	return service.Process{Close: pool.Close}, nil
}

// setupScheduler queues the polls of due hooks; its queue only enqueues.
func setupScheduler(ctx context.Context, rt service.Runtime, cfg Config) (service.Process, error) {
	pool, err := openPool(ctx, rt)
	if err != nil {
		return service.Process{}, err
	}
	q, err := riverq.New(pool, queue.Config{Concurrency: cfg.WorkerConcurrency, DefaultMaxAttempts: cfg.JobMaxAttempts}, nil)
	if err != nil {
		pool.Close()
		return service.Process{}, err
	}
	s := scheduler.New(pool, q, clock.System{}, cfg.SchedulerBatch)
	rt.Logger.InfoContext(ctx, "scheduler started", slog.Duration("tick", cfg.SchedulerTick), slog.Int("batch", cfg.SchedulerBatch))
	return service.Process{
		Run:   func(ctx context.Context) error { return s.Run(ctx, cfg.SchedulerTick, rt.Logger) },
		Close: pool.Close,
	}, nil
}

func openPool(ctx context.Context, rt service.Runtime) (*pgxpool.Pool, error) {
	if rt.DatabaseURL == "" {
		return nil, fmt.Errorf("engine: DATABASE_URL is required in %s mode", rt.Mode)
	}
	pool, err := pgxpool.New(ctx, rt.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("engine: %w", err)
	}
	return pool, nil
}

func setupWorker(ctx context.Context, rt service.Runtime, cfg Config) (service.Process, error) {
	pool, err := openPool(ctx, rt)
	if err != nil {
		return service.Process{}, err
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
