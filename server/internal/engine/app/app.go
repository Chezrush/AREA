// Package app wires the engine modes: api, scheduler and worker.
package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool" //nolint:depguard // this package is the composition root of the engine

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/engine/grpcapi" //nolint:depguard // this package is the composition root of the engine
	"github.com/Chezrush/AREA/server/internal/engine/hooks"
	"github.com/Chezrush/AREA/server/internal/engine/ingest"
	"github.com/Chezrush/AREA/server/internal/engine/jobs"
	"github.com/Chezrush/AREA/server/internal/engine/metrics"
	"github.com/Chezrush/AREA/server/internal/engine/poll"
	"github.com/Chezrush/AREA/server/internal/engine/remote"
	"github.com/Chezrush/AREA/server/internal/engine/runs"
	"github.com/Chezrush/AREA/server/internal/engine/scheduler"
	"github.com/Chezrush/AREA/server/internal/engine/step"
	"github.com/Chezrush/AREA/server/internal/engine/store/db" //nolint:depguard // this package is the composition root of the engine
	"github.com/Chezrush/AREA/server/internal/platform/clock"
	"github.com/Chezrush/AREA/server/internal/platform/config"
	"github.com/Chezrush/AREA/server/internal/platform/grpcx"
	"github.com/Chezrush/AREA/server/internal/platform/queue"
	"github.com/Chezrush/AREA/server/internal/platform/queue/riverq"
	"github.com/Chezrush/AREA/server/internal/platform/service"
)

// Config is the engine configuration, read from ENGINE_* variables.
type Config struct {
	WorkerConcurrency   int           `env:"WORKER_CONCURRENCY"   envDefault:"10"`
	PollConcurrency     int           `env:"POLL_CONCURRENCY"     envDefault:"10"`
	JobMaxAttempts      int           `env:"JOB_MAX_ATTEMPTS"     envDefault:"5"`
	PollInterval        time.Duration `env:"POLL_INTERVAL"        envDefault:"1m"`
	SchedulerTick       time.Duration `env:"SCHEDULER_TICK"       envDefault:"5s"`
	SchedulerBatch      int           `env:"SCHEDULER_BATCH"      envDefault:"100"`
	ConnectorAddr       string        `env:"CONNECTOR_ADDR"       envDefault:"connector:50051"`
	ConnectorTimeout    time.Duration `env:"CONNECTOR_TIMEOUT"    envDefault:"30s"`
	PollConflictRetries int           `env:"POLL_CONFLICT_RETRIES" envDefault:"3"`
	WorkflowAddr        string        `env:"WORKFLOW_ADDR"        envDefault:"workflow:50051"`
	WorkflowTimeout     time.Duration `env:"WORKFLOW_TIMEOUT"     envDefault:"5s"`
	StepMaxAttempts     int           `env:"STEP_MAX_ATTEMPTS"    envDefault:"3"`
	StepRetryDelay      time.Duration `env:"STEP_RETRY_DELAY"     envDefault:"30s"`
	StepRetryFactor     float64       `env:"STEP_RETRY_FACTOR"    envDefault:"2"`
	StepRetryMaxDelay   time.Duration `env:"STEP_RETRY_MAX_DELAY" envDefault:"10m"`
	MetricsAddr         string        `env:"METRICS_ADDR"         envDefault:":9464"`
	MetricsCacheTTL     time.Duration `env:"METRICS_CACHE_TTL"    envDefault:"10s"`
}

// Validate refuses a configuration the engine cannot run with.
func (c Config) Validate() error {
	for _, rule := range []struct {
		holds   bool
		refusal string
	}{
		{c.PollInterval >= time.Second, "engine: POLL_INTERVAL must be at least 1s"},
		{c.SchedulerTick >= 100*time.Millisecond, "engine: SCHEDULER_TICK must be at least 100ms"},
		{c.SchedulerBatch >= 1 && c.SchedulerBatch <= 10000, "engine: SCHEDULER_BATCH must be between 1 and 10000"},
		{c.ConnectorTimeout > 0, "engine: CONNECTOR_TIMEOUT must be positive"},
		{c.StepMaxAttempts >= 1 && c.StepMaxAttempts <= 20, "engine: STEP_MAX_ATTEMPTS must be between 1 and 20"},
		{c.StepRetryDelay > 0 && c.StepRetryMaxDelay >= c.StepRetryDelay, "engine: STEP_RETRY_DELAY must be positive and at most STEP_RETRY_MAX_DELAY"},
		// Kept negated: the positive form would also refuse NaN, which is accepted today.
		{!(c.StepRetryFactor < 1 || c.StepRetryFactor > 10), "engine: STEP_RETRY_FACTOR must be between 1 and 10"},
		{c.WorkflowTimeout > 0, "engine: WORKFLOW_TIMEOUT must be positive"},
		{c.PollConflictRetries >= 1 && c.PollConflictRetries <= 10, "engine: POLL_CONFLICT_RETRIES must be between 1 and 10"},
		{c.MetricsAddr != "", "engine: METRICS_ADDR is required"},
		{c.MetricsCacheTTL >= 0, "engine: METRICS_CACHE_TTL must not be negative"},
		{c.PollConcurrency >= 1, "engine: POLL_CONCURRENCY must be at least 1"},
	} {
		if !rule.holds {
			return errors.New(rule.refusal)
		}
	}
	return c.queue().Validate()
}

const (
	// jobTimeoutMargin is the time a job has for its database work, on top of its longest calls.
	jobTimeoutMargin = 15 * time.Second
	// rescueMargin lets a job cancelled at its timeout record its result before it counts as lost.
	rescueMargin = time.Minute
)

// queue derives the job timeout from the calls of the longest job, so that it never cuts one short.
func (c Config) queue() queue.Config {
	poll := time.Duration(c.PollConflictRetries) * c.ConnectorTimeout
	timeout := max(poll, c.WorkflowTimeout+c.ConnectorTimeout) + jobTimeoutMargin
	return queue.Config{
		Concurrency:        c.WorkerConcurrency,
		DefaultMaxAttempts: c.JobMaxAttempts,
		Queues:             map[string]int{jobs.PollQueue: c.PollConcurrency},
		JobTimeout:         timeout,
		RescueAfter:        timeout + rescueMargin,
	}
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

// setupAPI serves EngineService and the run and queue metrics; its queue only enqueues. The metrics are
// served here because this mode is the one that reads the history.
func setupAPI(ctx context.Context, rt service.Runtime, cfg Config) (service.Process, error) {
	pool, err := openPool(ctx, rt)
	if err != nil {
		return service.Process{}, err
	}
	q, err := riverq.New(pool, cfg.queue(), nil)
	if err != nil {
		pool.Close()
		return service.Process{}, err
	}
	kinds := []string{jobs.StepArgs{}.Kind(), jobs.PollArgs{}.Kind()}
	collector := metrics.New(db.New(pool), q, kinds, clock.System{}, cfg.MetricsCacheTTL, rt.Logger)
	metricsSrv, err := metrics.Listen(ctx, cfg.MetricsAddr, collector.Handler(), rt.Logger)
	if err != nil {
		pool.Close()
		return service.Process{}, err
	}
	enginev1.RegisterEngineServiceServer(rt.GRPC, grpcapi.New(ingest.New(pool, q), hooks.New(pool, clock.System{}, cfg.PollInterval), runs.New(pool, clock.System{}),
		step.NewReviews(pool, q, clock.System{}, rt.Logger), rt.Logger))
	rt.Logger.InfoContext(ctx, "run metrics served", slog.String("metrics_addr", metricsSrv.Addr()))
	return service.Process{
		Run: func(ctx context.Context) error { return metricsSrv.Run(ctx, rt.ShutdownTimeout) },
		Close: func() {
			_ = metricsSrv.Close()
			pool.Close()
		},
	}, nil
}

// setupScheduler queues the polls of due hooks and ends the reviews past their deadline; its queue only
// enqueues.
func setupScheduler(ctx context.Context, rt service.Runtime, cfg Config) (service.Process, error) {
	pool, err := openPool(ctx, rt)
	if err != nil {
		return service.Process{}, err
	}
	q, err := riverq.New(pool, cfg.queue(), nil)
	if err != nil {
		pool.Close()
		return service.Process{}, err
	}
	s := scheduler.New(pool, q, clock.System{}, cfg.SchedulerBatch)
	reviews := step.NewReviews(pool, q, clock.System{}, rt.Logger)
	expire := func(ctx context.Context) (int, error) { return reviews.Expire(ctx, cfg.SchedulerBatch) }
	rt.Logger.InfoContext(ctx, "scheduler started", slog.Duration("tick", cfg.SchedulerTick), slog.Int("batch", cfg.SchedulerBatch))
	return service.Process{
		Run: func(ctx context.Context) error {
			// Side by side, so that neither waits for the other.
			var loops sync.WaitGroup
			loops.Go(func() { s.Run(ctx, cfg.SchedulerTick, rt.Logger) })
			loops.Go(func() { scheduler.Repeat(ctx, cfg.SchedulerTick, cfg.SchedulerBatch, expire, rt.Logger) })
			loops.Wait()
			return nil
		},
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
	qcfg := cfg.queue()
	// The client that works jobs is built from its workers, so the jobs they
	// enqueue (the steps of a run) go through an insert-only client.
	enqueuer, err := riverq.New(pool, qcfg, nil)
	if err != nil {
		pool.Close()
		return service.Process{}, err
	}
	conn, err := grpcx.NewClient(cfg.ConnectorAddr)
	if err != nil {
		pool.Close()
		return service.Process{}, err
	}
	wconn, err := grpcx.NewClient(cfg.WorkflowAddr)
	if err != nil {
		_ = conn.Close()
		pool.Close()
		return service.Process{}, err
	}
	closeAll := func() {
		_ = conn.Close()
		_ = wconn.Close()
		pool.Close()
	}
	connector := remote.NewGRPCConnector(connectorv1.NewConnectorServiceClient(conn), cfg.ConnectorTimeout)
	workflows := remote.NewGRPCWorkflows(workflowv1.NewWorkflowServiceClient(wconn), cfg.WorkflowTimeout)

	ws := riverq.NewWorkers()
	riverq.AddWorker(ws, poll.New(pool, connector, ingest.New(pool, enqueuer), clock.System{}, rt.Logger, cfg.PollConflictRetries))
	riverq.AddWorker(ws, step.New(pool, enqueuer, connector, workflows, step.Retry{
		MaxAttempts: cfg.StepMaxAttempts,
		Delay:       cfg.StepRetryDelay,
		Factor:      cfg.StepRetryFactor,
		MaxDelay:    cfg.StepRetryMaxDelay,
	}, clock.System{}, rt.Logger))
	q, err := riverq.New(pool, qcfg, ws)
	if err != nil {
		closeAll()
		return service.Process{}, err
	}
	rt.Logger.InfoContext(ctx, "worker started", slog.Int("concurrency", cfg.WorkerConcurrency),
		slog.Int("poll_concurrency", cfg.PollConcurrency), slog.Duration("job_timeout", qcfg.JobTimeout),
		slog.Duration("rescue_after", qcfg.RescueAfter), slog.Int("job_kinds", ws.Len()))
	return service.Process{
		Run:   func(ctx context.Context) error { return q.Run(ctx, rt.ShutdownTimeout) },
		Close: closeAll,
	}, nil
}
