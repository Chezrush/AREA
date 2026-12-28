// Package queue is the only way to reach the work queue (contract § 1.7).
// Implementations: riverq (River, ADR 0010) and memq (tests). Delivery is at
// least once, so handlers must be idempotent.
package queue

import (
	"context"
	"errors"
	"fmt"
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
	// Queue is a name of Config.Queues; empty is the default queue.
	Queue string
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
	// Concurrency is the number of jobs of the default queue run at once.
	Concurrency        int
	DefaultMaxAttempts int
	// Queues gives each other queue its own concurrency, so none can starve another.
	Queues map[string]int
	// JobTimeout cancels the context of a longer job; zero keeps the default of the implementation.
	JobTimeout time.Duration
	// RescueAfter frees the jobs of a dead worker; below JobTimeout, a live job would run twice.
	RescueAfter time.Duration
}

// Validate refuses a configuration that cannot run.
func (c Config) Validate() error {
	if c.Concurrency < 1 {
		return errors.New("queue: concurrency must be at least 1")
	}
	if c.DefaultMaxAttempts < 1 {
		return errors.New("queue: default max attempts must be at least 1")
	}
	for name, concurrency := range c.Queues {
		if name == "" || concurrency < 1 {
			return fmt.Errorf("queue: queue %q needs a name and a concurrency of at least 1", name)
		}
	}
	if c.JobTimeout < 0 || c.RescueAfter < 0 {
		return errors.New("queue: job timeout and rescue delay must not be negative")
	}
	if c.RescueAfter > 0 && (c.JobTimeout == 0 || c.RescueAfter <= c.JobTimeout) {
		return errors.New("queue: rescue delay must be above a job timeout that is set")
	}
	return nil
}

// Job states a queue reports. StateRetryScheduled is a delayed job whose args say it is a later
// attempt ("attempt" above 1): a retry asked by the handler. StateRetryable is a job whose handler
// returned an error and that the queue will run again.
const (
	StateAvailable      = "available"
	StatePending        = "pending"
	StateRunning        = "running"
	StateScheduled      = "scheduled"
	StateRetryScheduled = "retry_scheduled"
	StateRetryable      = "retryable"
	StateCancelled      = "cancelled"
	StateDiscarded      = "discarded"
)

// States lists every state of JobStat. Completed jobs are not counted.
func States() []string {
	return []string{
		StateAvailable, StatePending, StateRunning, StateScheduled, StateRetryScheduled,
		StateRetryable, StateCancelled, StateDiscarded,
	}
}

// JobStat counts the jobs of one kind in one state.
type JobStat struct {
	Kind  string
	State string
	Count int64
	// OldestAge is how long the oldest job has been due, for StateAvailable only.
	OldestAge time.Duration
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
