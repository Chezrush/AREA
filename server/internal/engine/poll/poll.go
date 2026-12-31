// Package poll runs the engine.poll job: it asks connector for the new
// occurrences of one hook and stores them with the cursor that follows them.
package poll

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Chezrush/AREA/server/internal/engine/ingest"
	"github.com/Chezrush/AREA/server/internal/engine/jobs"
	"github.com/Chezrush/AREA/server/internal/engine/remote"
	"github.com/Chezrush/AREA/server/internal/engine/store/db"
	"github.com/Chezrush/AREA/server/internal/platform/queue"
)

var errCursorMoved = errors.New("poll: cursor moved meanwhile")

// Clock gives the current time.
type Clock interface {
	Now() time.Time
}

// TxBeginner opens transactions and runs queries (a *pgxpool.Pool).
type TxBeginner interface {
	db.DBTX
	Begin(ctx context.Context) (pgx.Tx, error)
}

// Worker handles engine.poll jobs.
type Worker struct {
	db        TxBeginner
	connector remote.Connector
	ingest    *ingest.Ingest
	clock     Clock
	logger    *slog.Logger
	// maxConflicts bounds how often one job polls again after another writer
	// moved the cursor.
	maxConflicts int
}

// New returns the poll worker; maxConflicts is at least 1.
func New(database TxBeginner, c remote.Connector, in *ingest.Ingest, clk Clock, logger *slog.Logger, maxConflicts int) *Worker {
	return &Worker{db: database, connector: c, ingest: in, clock: clk, logger: logger, maxConflicts: max(maxConflicts, 1)}
}

// Work polls one hook. The scheduler gives the job one attempt: its next due
// time is the retry. A cursor moved meanwhile makes it read the hook and poll
// again.
func (w *Worker) Work(ctx context.Context, job *queue.Job[jobs.PollArgs]) error {
	hookID, err := uuid.Parse(job.Args.HookID)
	if err != nil {
		return queue.Cancel(fmt.Errorf("poll: hook id: %w", err))
	}
	for attempt := 1; ; attempt++ {
		err := w.pollOnce(ctx, hookID)
		if !errors.Is(err, errCursorMoved) || attempt >= w.maxConflicts {
			return err
		}
	}
}

// pollOnce calls Poll outside any transaction, then stores the events and the
// new cursor together, only if nobody moved the cursor in between.
func (w *Worker) pollOnce(ctx context.Context, hookID uuid.UUID) error {
	q := db.New(w.db)
	h, err := q.GetHookForPoll(ctx, pgUUID(hookID))
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && !h.Enabled) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("poll: load hook: %w", err)
	}
	var params map[string]any
	if err := json.Unmarshal(h.Params, &params); err != nil {
		return queue.Cancel(fmt.Errorf("poll: params: %w", err))
	}

	res, err := w.connector.Poll(ctx, remote.PollRequest{
		UserID:       uuid.UUID(h.UserID.Bytes),
		ConnectionID: optionalUUID(h.ConnectionID),
		ProviderID:   h.ProviderID,
		TriggerID:    h.TriggerID,
		Params:       params,
		Cursor:       h.Cursor,
	})
	if err != nil {
		return w.failed(ctx, q, hookID, h.CursorVersion, err)
	}
	if len(res.NextCursor) == 0 {
		return queue.Cancel(errors.New("poll: connector returned no cursor"))
	}
	return w.store(ctx, hookID, h, res)
}

// failed decides what becomes of a poll that failed.
func (w *Worker) failed(ctx context.Context, q *db.Queries, hookID uuid.UUID, cursorVersion int64, err error) error {
	// Waiting an interval after a failure of the old trigger would miss events of the new one.
	if current, loadErr := q.GetHookForPoll(ctx, pgUUID(hookID)); loadErr == nil && current.CursorVersion != cursorVersion {
		return errCursorMoved
	}
	if retry, _ := remote.Transient(err); retry {
		return fmt.Errorf("poll: %w", err)
	}
	w.logger.WarnContext(ctx, "poll refused", slog.String("hook_id", hookID.String()), slog.Any("error", err))
	return queue.Cancel(fmt.Errorf("poll: %w", err))
}

// store saves the events and the new cursor in one transaction, if the cursor is
// still the one that was polled.
func (w *Worker) store(ctx context.Context, hookID uuid.UUID, h db.GetHookForPollRow, res remote.PollResult) (err error) {
	tx, err := w.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("poll: begin: %w", err)
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, ignoreClosed(tx.Rollback(ctx)))
		}
	}()
	row, err := db.New(tx).AdvanceCursor(ctx, db.AdvanceCursorParams{
		Cursor:        res.NextCursor,
		HasMore:       res.HasMore,
		Now:           pgtype.Timestamptz{Time: w.clock.Now(), Valid: true},
		ID:            pgUUID(hookID),
		CursorVersion: h.CursorVersion,
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return errCursorMoved
	}
	if err != nil {
		return fmt.Errorf("poll: advance cursor: %w", err)
	}

	// Without a cursor this poll only set the baseline: past occurrences
	// never start a run.
	if len(h.Cursor) > 0 {
		hook := ingest.Hook{
			ID:                hookID,
			UserID:            uuid.UUID(row.UserID.Bytes),
			WorkflowID:        uuid.UUID(row.WorkflowID.Bytes),
			WorkflowVersionID: uuid.UUID(row.WorkflowVersionID.Bytes),
			TriggerNodeID:     row.TriggerNodeID,
		}
		if _, err = w.ingest.StoreEvents(ctx, tx, hook, res.Events); err != nil {
			return err
		}
	}
	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("poll: commit: %w", err)
	}
	return nil
}

func optionalUUID(u pgtype.UUID) uuid.UUID {
	if !u.Valid {
		return uuid.UUID{}
	}
	return uuid.UUID(u.Bytes)
}

func pgUUID(u uuid.UUID) pgtype.UUID {
	return pgtype.UUID{Bytes: u, Valid: true}
}

func ignoreClosed(err error) error {
	if errors.Is(err, pgx.ErrTxClosed) {
		return nil
	}
	return err
}
