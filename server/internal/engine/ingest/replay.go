package ingest

import (
	"context"
	"errors"
	"fmt"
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
	// ErrRunNotFound means that the user has no such run.
	ErrRunNotFound = errors.New("ingest: run not found")
	// ErrNotReplayable means that the run did not fail.
	ErrNotReplayable = errors.New("ingest: run not replayable")
	// ErrAlreadyReplayed means that another request replayed the run.
	ErrAlreadyReplayed = errors.New("ingest: run already replayed")
)

// Replay asks to run again what a failed run could not do.
type Replay struct {
	UserID uuid.UUID
	RunID  uuid.UUID
	// Key makes a repeated request return the first replay; it may be empty.
	Key string
}

// Replay creates a run that reuses the steps that succeeded in the failed one,
// queues the failed node and closes the dead letter, in one transaction. The
// failed run does not change, and has one replay at most: a replay that fails
// is itself replayed.
func (s *Ingest) Replay(ctx context.Context, r Replay) (replayID uuid.UUID, err error) {
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		q := db.New(tx)
		if err := q.KeepMissingDeadLetter(ctx, db.KeepMissingDeadLetterParams{ID: pgUUID(r.RunID), UserID: pgUUID(r.UserID)}); err != nil {
			return fmt.Errorf("keep dead letter: %w", err)
		}
		letter, err := q.LockDeadLetterOfRun(ctx, db.LockDeadLetterOfRunParams{RunID: pgUUID(r.RunID), UserID: pgUUID(r.UserID)})
		if errors.Is(err, pgx.ErrNoRows) {
			return notReplayable(ctx, q, r)
		}
		if err != nil {
			return fmt.Errorf("lock dead letter: %w", err)
		}
		if letter.ReplayRunID.Valid {
			if r.Key == "" || letter.ReplayKey.String != r.Key {
				return ErrAlreadyReplayed
			}
			replayID = uuid.UUID(letter.ReplayRunID.Bytes)
			return nil
		}
		replayID = uuid.NewV7()
		if err := s.replayRun(ctx, tx, r.RunID, replayID, letter.NodeID); err != nil {
			return err
		}
		if err := q.CloseDeadLetter(ctx, db.CloseDeadLetterParams{
			ID: letter.ID, ReplayRunID: pgUUID(replayID),
			ReplayKey: pgtype.Text{String: r.Key, Valid: r.Key != ""},
		}); err != nil {
			return fmt.Errorf("close dead letter: %w", err)
		}
		return nil
	})
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("ingest: replay: %w", err)
	}
	return replayID, nil
}

// notReplayable says why a run has no dead letter.
func notReplayable(ctx context.Context, q *db.Queries, r Replay) error {
	known, err := q.UserHasRun(ctx, db.UserHasRunParams{ID: pgUUID(r.RunID), UserID: pgUUID(r.UserID)})
	switch {
	case err != nil:
		return fmt.Errorf("find run: %w", err)
	case !known:
		return ErrRunNotFound
	default:
		return ErrNotReplayable
	}
}

// replayRun inserts the replay with the steps it reuses, and queues nodeID.
func (s *Ingest) replayRun(ctx context.Context, tx pgx.Tx, original, replay uuid.UUID, nodeID string) error {
	ctx, span := otel.Tracer(tracerName).Start(ctx, "engine.run.replay",
		trace.WithAttributes(attribute.String("run_id", replay.String()), attribute.String("replay_of", original.String())))
	defer span.End()

	q, sc := db.New(tx), span.SpanContext()
	if err := q.InsertReplay(ctx, db.InsertReplayParams{
		ID: pgUUID(replay), OriginalID: pgUUID(original),
		TraceID: pgtype.Text{String: sc.TraceID().String(), Valid: sc.HasTraceID()},
	}); err != nil {
		return fmt.Errorf("insert run: %w", err)
	}
	if err := q.ReuseSteps(ctx, db.ReuseStepsParams{RunID: pgUUID(replay), OriginalID: pgUUID(original)}); err != nil {
		return fmt.Errorf("reuse steps: %w", err)
	}
	if err := s.q.EnqueueTx(ctx, tx, jobs.StepArgs{RunID: replay.String(), NodeID: nodeID}, queue.InsertOpts{Unique: true}); err != nil {
		return fmt.Errorf("enqueue: %w", err)
	}
	return nil
}
