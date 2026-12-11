// Package queue is the only way to reach the work queue (contract § 1.7).
// Implementations: riverq (River, ADR 0010) and memq (tests). Delivery is at
// least once, so handlers must be idempotent.
package queue

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

// JobArgs is a job payload, stored as JSON. Kind names its handler.
type JobArgs interface {
	Kind() string
}

// InsertOpts tunes one enqueue; the zero value runs now, once, not unique.
type InsertOpts struct {
	// Unique keeps one unfinished job per kind and args (running included).
	Unique bool
	// ScheduledAt delays the job; zero means now.
	ScheduledAt time.Time
	// MaxAttempts overrides Config.DefaultMaxAttempts when not zero.
	MaxAttempts int
}

// Enqueuer adds jobs to the queue.
type Enqueuer interface {
	// EnqueueTx adds a job that exists only if tx commits.
	EnqueueTx(ctx context.Context, tx pgx.Tx, args JobArgs, opts InsertOpts) error
}

// Job is one run of a job.
type Job[T JobArgs] struct {
	ID          int64
	Attempt     int // from 1
	MaxAttempts int
	Args        T
}

// Worker handles one kind of job. An error retries the job, unless it is
// wrapped with Cancel.
type Worker[T JobArgs] interface {
	Work(ctx context.Context, job *Job[T]) error
}

// Config is shared by every implementation.
type Config struct {
	Concurrency        int
	DefaultMaxAttempts int
}

// Validate refuses a configuration that cannot run.
func (c Config) Validate() error {
	if c.Concurrency < 1 {
		return errors.New("queue: concurrency must be at least 1")
	}
	if c.DefaultMaxAttempts < 1 {
		return errors.New("queue: default max attempts must be at least 1")
	}
	return nil
}

type cancelError struct{ err error }

func (e *cancelError) Error() string { return "permanent: " + e.err.Error() }

func (e *cancelError) Unwrap() error { return e.err }

// Cancel marks err as permanent: the job is not retried.
func Cancel(err error) error {
	if err == nil {
		return nil
	}
	return &cancelError{err: err}
}

// IsCancel reports whether err was wrapped with Cancel.
func IsCancel(err error) bool {
	var c *cancelError
	return errors.As(err, &c)
}
