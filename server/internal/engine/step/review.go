package step

import (
	"context"
	"fmt"
	"log/slog"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Chezrush/AREA/server/internal/engine/remote"
	"github.com/Chezrush/AREA/server/internal/engine/store/db"
)

// review is a value that waits for the answer of the user.
type review struct {
	value    string
	settings remote.ReviewSettings
}

// suspend opens the review and leaves the run waiting for its answer. No job is
// queued: the wait holds no worker, and nothing after the node can run.
func (w *Worker) suspend(ctx context.Context, runID uuid.UUID, nodeID string, attempt int, started time.Time, res result, v remote.Version) error {
	next, _ := nextNode(v, nodeID, remote.Next)
	var expiresAt time.Time
	err := w.inRunTx(ctx, runID, nodeID, attempt, func(_ pgx.Tx, q *db.Queries, now pgtype.Timestamptz) error {
		if err := w.saveStep(ctx, q, runID, nodeID, attempt, "running", started, now, res); err != nil {
			return err
		}
		at := now.Time.Add(res.review.settings.Delay)
		err := q.OpenReview(ctx, db.OpenReviewParams{
			ID:         pgUUID(uuid.NewV7()),
			NodeID:     nodeID,
			NextNodeID: next,
			Value:      res.review.value,
			OnTimeout:  string(res.review.settings.OnTimeout),
			ExpiresAt:  pgtype.Timestamptz{Time: at, Valid: true},
			Now:        now,
			RunID:      pgUUID(runID),
		})
		if err != nil {
			return fmt.Errorf("step: open review: %w", err)
		}
		if err := q.SuspendRun(ctx, db.SuspendRunParams{Now: now, ID: pgUUID(runID)}); err != nil {
			return fmt.Errorf("step: suspend run: %w", err)
		}
		expiresAt = at
		return nil
	})
	if err == nil && !expiresAt.IsZero() {
		w.logger.InfoContext(ctx, "run waits for a review", slog.String("run_id", runID.String()),
			slog.String("node_id", nodeID), slog.Time("expires_at", expiresAt))
	}
	return err
}
