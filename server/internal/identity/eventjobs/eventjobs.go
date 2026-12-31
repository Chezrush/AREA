// Package eventjobs carries the identity events of authkit on the work queue (ADR 0027).
package eventjobs

import (
	"context"
	"fmt"
	"log/slog"
	"uuid"

	"github.com/jackc/pgx/v5"

	"github.com/Chezrush/AREA/server/internal/platform/queue"
)

// Args names the event that a job handles; the event itself stays in the outbox.
type Args struct {
	EventID uuid.UUID `json:"event_id"`
}

// Kind names the job in the queue.
func (Args) Kind() string { return "identity_event" }

// Queue gives authkit the work queue.
type Queue struct {
	enqueuer queue.Enqueuer
}

// NewQueue returns the queue of the events.
func NewQueue(enqueuer queue.Enqueuer) Queue {
	return Queue{enqueuer: enqueuer}
}

// EnqueueTx adds the job of an event, which exists only if tx commits.
func (q Queue) EnqueueTx(ctx context.Context, tx pgx.Tx, eventID uuid.UUID) error {
	if err := q.enqueuer.EnqueueTx(ctx, tx, Args{EventID: eventID}, queue.InsertOpts{}); err != nil {
		return fmt.Errorf("eventjobs: %w", err)
	}
	return nil
}

// Handler does what an event asks for.
type Handler interface {
	Handle(ctx context.Context, eventID uuid.UUID) error
}

// Worker runs the jobs of the events.
type Worker struct {
	handler Handler
	logger  *slog.Logger
}

// NewWorker returns a worker on handler.
func NewWorker(handler Handler, logger *slog.Logger) *Worker {
	return &Worker{handler: handler, logger: logger}
}

// Work handles the event of job; an error has the queue retry it. Each failure is logged, the last
// one as an error: nothing tries the event again after it. The log names no one: the errors of the
// mailer never name the recipient.
func (w *Worker) Work(ctx context.Context, job *queue.Job[Args]) error {
	err := w.handler.Handle(ctx, job.Args.EventID)
	if err == nil {
		return nil
	}
	attrs := []slog.Attr{
		slog.String("event_id", job.Args.EventID.String()), slog.Int("attempt", job.Attempt),
		slog.Int("max_attempts", job.MaxAttempts), slog.Any("error", err),
	}
	if job.Attempt >= job.MaxAttempts {
		w.logger.LogAttrs(ctx, slog.LevelError, "identity event given up", attrs...)
	} else {
		w.logger.LogAttrs(ctx, slog.LevelWarn, "identity event failed, it will be tried again", attrs...)
	}
	return err
}
