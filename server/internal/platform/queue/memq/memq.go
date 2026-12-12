// Package memq is an in-memory queue for tests: same uniqueness, attempts and
// Cancel rules as River, but no database (tx is ignored), one job at a time,
// and no delays.
package memq

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"sync"

	"github.com/jackc/pgx/v5"

	"github.com/Chezrush/AREA/server/internal/platform/queue"
)

type entry struct {
	id          int64
	kind        string
	args        queue.JobArgs
	key         string // empty when not unique
	attempt     int
	maxAttempts int
}

// Discarded is a job that failed for good.
type Discarded struct {
	ID       int64
	Kind     string
	Attempts int
	Err      error
}

// Queue is the in-memory queue. Create it with New.
type Queue struct {
	cfg     queue.Config
	workers map[string]func(context.Context, *entry) error

	mu        sync.Mutex
	nextID    int64
	pending   []*entry // oldest first
	running   string   // key of the job being run
	discarded []Discarded
}

var _ queue.Enqueuer = (*Queue)(nil)

// New returns an empty queue.
func New(cfg queue.Config) (*Queue, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &Queue{cfg: cfg, workers: map[string]func(context.Context, *entry) error{}}, nil
}

// AddWorker registers w for kind T.Kind(); T must not be a pointer type.
func AddWorker[T queue.JobArgs](q *Queue, w queue.Worker[T]) {
	var zero T
	q.workers[zero.Kind()] = func(ctx context.Context, e *entry) error {
		args, ok := e.args.(T)
		if !ok {
			return queue.Cancel(fmt.Errorf("memq: job %d has args %T, want %T", e.id, e.args, zero))
		}
		return w.Work(ctx, &queue.Job[T]{ID: e.id, Attempt: e.attempt, MaxAttempts: e.maxAttempts, Args: args})
	}
}

func jobKey(args queue.JobArgs) (string, error) {
	b, err := json.Marshal(args)
	if err != nil {
		return "", fmt.Errorf("memq: encode %s args: %w", args.Kind(), err)
	}
	return args.Kind() + ":" + string(b), nil
}

// EnqueueTx adds a job at the end of the queue. tx is ignored.
func (q *Queue) EnqueueTx(_ context.Context, _ pgx.Tx, args queue.JobArgs, opts queue.InsertOpts) error {
	key, err := jobKey(args)
	if err != nil {
		return err
	}
	q.mu.Lock()
	defer q.mu.Unlock()
	if opts.Unique {
		if q.running == key || slices.ContainsFunc(q.pending, func(e *entry) bool { return e.key == key }) {
			return nil
		}
	} else {
		key = ""
	}
	maxAttempts := opts.MaxAttempts
	if maxAttempts == 0 {
		maxAttempts = q.cfg.DefaultMaxAttempts
	}
	q.nextID++
	q.pending = append(q.pending, &entry{id: q.nextID, kind: args.Kind(), args: args, key: key, maxAttempts: maxAttempts})
	return nil
}

// Drain runs jobs, retries included, until none is waiting.
func (q *Queue) Drain(ctx context.Context) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		e, ok := q.next()
		if !ok {
			return nil
		}
		work, ok := q.workers[e.kind]
		if !ok {
			q.finish(e, nil)
			return fmt.Errorf("memq: no worker for kind %q", e.kind)
		}
		e.attempt++
		// The worker runs without the lock: it may enqueue follow-up jobs.
		q.finish(e, work(ctx, e))
	}
}

func (q *Queue) next() (*entry, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.pending) == 0 {
		return nil, false
	}
	e := q.pending[0]
	q.pending = q.pending[1:]
	q.running = e.key
	return e, true
}

func (q *Queue) finish(e *entry, err error) {
	q.mu.Lock()
	defer q.mu.Unlock()
	q.running = ""
	switch {
	case err == nil:
	case queue.IsCancel(err) || e.attempt >= e.maxAttempts:
		q.discarded = append(q.discarded, Discarded{ID: e.id, Kind: e.kind, Attempts: e.attempt, Err: err})
	default:
		q.pending = append(q.pending, e)
	}
}

// Pending returns how many jobs are waiting.
func (q *Queue) Pending() int {
	q.mu.Lock()
	defer q.mu.Unlock()
	return len(q.pending)
}

// Discarded returns the jobs that failed for good.
func (q *Queue) Discarded() []Discarded {
	q.mu.Lock()
	defer q.mu.Unlock()
	return append([]Discarded(nil), q.discarded...)
}
