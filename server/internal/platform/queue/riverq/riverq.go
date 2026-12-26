// Package riverq implements queue with River on PostgreSQL (ADR 0010). It is
// the only package allowed to import River.
package riverq

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"
	"github.com/riverqueue/river/rivertype"
	"go.opentelemetry.io/otel/codes"

	"github.com/Chezrush/AREA/server/internal/platform/queue"
)

// Workers collects the handlers of a worker process.
type Workers struct {
	w *river.Workers
	n int
}

// Len is the number of job kinds registered.
func (ws *Workers) Len() int { return ws.n }

// NewWorkers returns an empty set of handlers.
func NewWorkers() *Workers {
	return &Workers{w: river.NewWorkers()}
}

// AddWorker registers w for kind T.Kind(); T must not be a pointer type.
func AddWorker[T queue.JobArgs](ws *Workers, w queue.Worker[T]) {
	river.AddWorker(ws.w, &adapter[T]{w: w})
	ws.n++
}

type adapter[T queue.JobArgs] struct {
	river.WorkerDefaults[T]
	w queue.Worker[T]
}

func (a *adapter[T]) Work(ctx context.Context, job *river.Job[T]) error {
	ctx, span := startJobSpan(ctx, job.Kind, job.Attempt, job.Metadata)
	defer span.End()
	err := a.w.Work(ctx, &queue.Job[T]{ID: job.ID, Attempt: job.Attempt, MaxAttempts: job.MaxAttempts, Args: job.Args})
	if err != nil {
		// The message may quote a third party, so only the fact is traced.
		span.SetStatus(codes.Error, "job failed")
	}
	if queue.IsCancel(err) {
		return river.JobCancel(err)
	}
	return err
}

// Queue is the River queue. Without workers it only enqueues (api, scheduler).
type Queue struct {
	client *river.Client[pgx.Tx]
	pool   *pgxpool.Pool
}

var _ queue.Enqueuer = (*Queue)(nil)

// New returns a queue on pool. ws is nil for a process that only enqueues.
func New(pool *pgxpool.Pool, cfg queue.Config, ws *Workers) (*Queue, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	rc := &river.Config{
		MaxAttempts:          cfg.DefaultMaxAttempts,
		JobTimeout:           cfg.JobTimeout,
		RescueStuckJobsAfter: cfg.RescueAfter,
	}
	if ws != nil {
		rc.Workers = ws.w
		rc.Queues = map[string]river.QueueConfig{river.QueueDefault: {MaxWorkers: cfg.Concurrency}}
		for name, concurrency := range cfg.Queues {
			rc.Queues[name] = river.QueueConfig{MaxWorkers: concurrency}
		}
	}
	client, err := river.NewClient(riverpgxv5.New(pool), rc)
	if err != nil {
		return nil, fmt.Errorf("riverq: %w", err)
	}
	return &Queue{client: client, pool: pool}, nil
}

// EnqueueTx adds a job that exists only if tx commits. The job keeps the trace of ctx, which its
// execution continues.
func (q *Queue) EnqueueTx(ctx context.Context, tx pgx.Tx, args queue.JobArgs, opts queue.InsertOpts) error {
	riverOpts := insertOpts(opts)
	metadata, err := traceMetadata(ctx)
	if err != nil {
		return fmt.Errorf("riverq: enqueue %s: %w", args.Kind(), err)
	}
	riverOpts.Metadata = metadata
	if _, err := q.client.InsertTx(ctx, tx, args, riverOpts); err != nil {
		return fmt.Errorf("riverq: enqueue %s: %w", args.Kind(), err)
	}
	return nil
}

// uniqueStates are River's default unique states without completed, so a
// finished poll does not block the next poll of the same hook.
var uniqueStates = []rivertype.JobState{
	rivertype.JobStateAvailable,
	rivertype.JobStatePending,
	rivertype.JobStateRetryable,
	rivertype.JobStateRunning,
	rivertype.JobStateScheduled,
}

func insertOpts(opts queue.InsertOpts) *river.InsertOpts {
	riverOpts := &river.InsertOpts{
		ScheduledAt: opts.ScheduledAt,
		MaxAttempts: opts.MaxAttempts,
		Queue:       opts.Queue,
	}
	if opts.Unique {
		riverOpts.UniqueOpts = river.UniqueOpts{ByArgs: true, ByState: uniqueStates}
	}
	return riverOpts
}

// Run works jobs until ctx is done, then stops: in-flight jobs get up to
// shutdownTimeout to finish before their contexts are cancelled.
func (q *Queue) Run(ctx context.Context, shutdownTimeout time.Duration) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	// Cancelling River's start context would cancel in-flight jobs immediately.
	runCtx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	defer cancel()
	if err := q.client.Start(runCtx); err != nil {
		return fmt.Errorf("riverq: start: %w", err)
	}
	<-ctx.Done()

	stopCtx, stopCancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer stopCancel()
	if err := q.client.Stop(stopCtx); err != nil {
		if cancelErr := q.client.StopAndCancel(context.WithoutCancel(ctx)); cancelErr != nil {
			return fmt.Errorf("riverq: cancel: %w", cancelErr)
		}
		return fmt.Errorf("riverq: stop: %w", err)
	}
	return nil
}
