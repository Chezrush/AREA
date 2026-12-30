// Package ingest records the occurrences of a hook. Push (RecordEvents) and
// poll share it, so there is one deduplication rule.
package ingest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/Chezrush/AREA/server/internal/engine/jobs"
	"github.com/Chezrush/AREA/server/internal/engine/store/db"
	"github.com/Chezrush/AREA/server/internal/platform/queue"
)

var (
	// ErrHookNotFound means no hook has this id.
	ErrHookNotFound = errors.New("ingest: hook not found")
	// ErrInvalidEvent means an event has no external id.
	ErrInvalidEvent = errors.New("ingest: event without external id")
)

const tracerName = "github.com/Chezrush/AREA/server/internal/engine/ingest"

// Event is one occurrence seen at the provider.
type Event struct {
	ExternalID string
	OccurredAt time.Time
	Outputs    map[string]any
}

// Status is what happened to one event.
type Status int

// Event statuses.
const (
	Created Status = iota + 1
	Duplicate
	Ignored
)

// Result is the outcome of one event, in request order.
type Result struct {
	ExternalID string
	Status     Status
	RunID      uuid.UUID // set when Created
}

// Hook is what a run copies from its hook.
type Hook struct {
	ID                uuid.UUID
	UserID            uuid.UUID
	WorkflowID        uuid.UUID
	WorkflowVersionID uuid.UUID
	TriggerNodeID     string
}

// TxBeginner opens transactions (a *pgxpool.Pool).
type TxBeginner interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}

// Ingest stores events and starts their runs.
type Ingest struct {
	db TxBeginner
	q  queue.Enqueuer
}

// New returns an Ingest.
func New(database TxBeginner, q queue.Enqueuer) *Ingest {
	return &Ingest{db: database, q: q}
}

// Record is the push path: in one transaction it loads the hook and stores
// the events. A disabled hook stores nothing and reports every event Ignored.
func (s *Ingest) Record(ctx context.Context, hookID uuid.UUID, events []Event) (results []Result, err error) {
	for _, e := range events {
		if e.ExternalID == "" {
			return nil, ErrInvalidEvent
		}
	}
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("ingest: begin: %w", err)
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, ignoreClosed(tx.Rollback(ctx)))
		}
	}()

	row, err := db.New(tx).GetHookForEvents(ctx, pgUUID(hookID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrHookNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("ingest: load hook: %w", err)
	}
	if !row.Enabled {
		results = make([]Result, len(events))
		for i, e := range events {
			results[i] = Result{ExternalID: e.ExternalID, Status: Ignored}
		}
		if err := tx.Commit(ctx); err != nil {
			return nil, fmt.Errorf("ingest: commit: %w", err)
		}
		return results, nil
	}

	hook := Hook{
		ID:                hookID,
		UserID:            uuid.UUID(row.UserID.Bytes),
		WorkflowID:        uuid.UUID(row.WorkflowID.Bytes),
		WorkflowVersionID: uuid.UUID(row.WorkflowVersionID.Bytes),
		TriggerNodeID:     row.TriggerNodeID,
	}
	if results, err = s.StoreEvents(ctx, tx, hook, events); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("ingest: commit: %w", err)
	}
	return results, nil
}

// StoreEvents records the events of hook inside tx. Each event not seen
// before gets a run and its first step job; a seen one is a Duplicate. The
// caller commits, so nothing exists unless everything does.
func (s *Ingest) StoreEvents(ctx context.Context, tx pgx.Tx, hook Hook, events []Event) ([]Result, error) {
	q := db.New(tx)
	results := make([]Result, len(events))
	for i, e := range events {
		results[i] = Result{ExternalID: e.ExternalID, Status: Duplicate}
		outputs, err := json.Marshal(nonNil(e.Outputs))
		if err != nil {
			return nil, fmt.Errorf("ingest: outputs of %q: %w", e.ExternalID, err)
		}

		eventID, err := q.InsertHookEvent(ctx, db.InsertHookEventParams{
			ID:         pgUUID(uuid.NewV7()),
			HookID:     pgUUID(hook.ID),
			ExternalID: e.ExternalID,
			OccurredAt: pgtype.Timestamptz{Time: e.OccurredAt, Valid: true},
			Outputs:    outputs,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			continue
		}
		if err != nil {
			return nil, fmt.Errorf("ingest: insert event: %w", err)
		}

		runID := uuid.NewV7()
		if err := s.startRun(ctx, tx, hook, runID, eventID, outputs); err != nil {
			return nil, err
		}
		results[i] = Result{ExternalID: e.ExternalID, Status: Created, RunID: runID}
	}
	return results, nil
}

// startRun inserts the run of one event and queues its first step. The span gives the run its
// trace: that of the caller, or a new one, which the queue then carries from step to step.
func (s *Ingest) startRun(ctx context.Context, tx pgx.Tx, hook Hook, runID uuid.UUID, eventID pgtype.UUID, outputs []byte) error {
	ctx, span := otel.Tracer(tracerName).Start(ctx, "engine.run.start",
		trace.WithAttributes(attribute.String("run_id", runID.String())))
	defer span.End()

	sc := span.SpanContext()
	err := db.New(tx).InsertRun(ctx, db.InsertRunParams{
		ID:                pgUUID(runID),
		WorkflowID:        pgUUID(hook.WorkflowID),
		WorkflowVersionID: pgUUID(hook.WorkflowVersionID),
		UserID:            pgUUID(hook.UserID),
		HookEventID:       eventID,
		TriggerOutputs:    outputs,
		TraceID:           pgtype.Text{String: sc.TraceID().String(), Valid: sc.HasTraceID()},
	})
	if err != nil {
		return fmt.Errorf("ingest: insert run: %w", err)
	}
	args := jobs.StepArgs{RunID: runID.String(), NodeID: hook.TriggerNodeID}
	if err := s.q.EnqueueTx(ctx, tx, args, queue.InsertOpts{Unique: true}); err != nil {
		return fmt.Errorf("ingest: enqueue: %w", err)
	}
	return nil
}

func pgUUID(u uuid.UUID) pgtype.UUID {
	return pgtype.UUID{Bytes: u, Valid: true}
}

func nonNil(m map[string]any) map[string]any {
	if m == nil {
		return map[string]any{}
	}
	return m
}

func ignoreClosed(err error) error {
	if errors.Is(err, pgx.ErrTxClosed) {
		return nil
	}
	return err
}
