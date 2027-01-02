// Package scheduler queues one poll job for each hook whose poll is due, and
// repeats the other work that the engine does on a clock.
package scheduler

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Chezrush/AREA/server/internal/engine/jobs"
	"github.com/Chezrush/AREA/server/internal/engine/store/db"
	"github.com/Chezrush/AREA/server/internal/platform/queue"
)

// Clock gives the current time.
type Clock interface {
	Now() time.Time
}

// TxBeginner opens transactions (a *pgxpool.Pool).
type TxBeginner interface {
	Begin(ctx context.Context) (pgx.Tx, error)
}

// Scheduler claims due hooks.
type Scheduler struct {
	db    TxBeginner
	q     queue.Enqueuer
	clock Clock
	batch int
}

// New returns a Scheduler that claims at most batch hooks per tick.
func New(database TxBeginner, q queue.Enqueuer, c Clock, batch int) *Scheduler {
	return &Scheduler{db: database, q: q, clock: c, batch: batch}
}

// Tick claims due hooks, moves their next poll one interval ahead and queues
// their poll jobs, in one short transaction that calls no third party. It
// returns how many hooks it claimed.
func (s *Scheduler) Tick(ctx context.Context) (n int, err error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("scheduler: begin: %w", err)
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, ignoreClosed(tx.Rollback(ctx)))
		}
	}()

	ids, err := db.New(tx).ClaimDueHooks(ctx, db.ClaimDueHooksParams{
		Now:   pgtype.Timestamptz{Time: s.clock.Now(), Valid: true},
		Batch: int32(s.batch), //nolint:gosec // G115: Config bounds the batch
	})
	if err != nil {
		return 0, fmt.Errorf("scheduler: claim: %w", err)
	}
	for _, id := range ids {
		args := jobs.PollArgs{HookID: uuid.UUID(id.Bytes).String()}
		// One attempt: the next due time is the retry, and a retrying job
		// would hold the unique key of its hook.
		if err := s.q.EnqueueTx(ctx, tx, args, queue.InsertOpts{Unique: true, MaxAttempts: 1, Queue: jobs.PollQueue}); err != nil {
			return 0, fmt.Errorf("scheduler: enqueue: %w", err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("scheduler: commit: %w", err)
	}
	return len(ids), nil
}

// Run ticks every interval until ctx is done.
func (s *Scheduler) Run(ctx context.Context, interval time.Duration, logger *slog.Logger) {
	Repeat(ctx, interval, s.batch, s.Tick, logger)
}

// Repeat calls tick every interval until ctx is done. A tick that handles a
// full batch is called again at once; one that fails is logged and called again
// at the next interval.
func Repeat(ctx context.Context, interval time.Duration, batch int, tick func(context.Context) (int, error), logger *slog.Logger) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		n, err := tick(ctx)
		if err != nil && ctx.Err() == nil {
			logger.ErrorContext(ctx, "scheduler tick failed", slog.Any("error", err))
		}
		if err == nil && n == batch {
			continue
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func ignoreClosed(err error) error {
	if errors.Is(err, pgx.ErrTxClosed) {
		return nil
	}
	return err
}
