package step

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

	"github.com/Chezrush/AREA/server/internal/engine/jobs"
	"github.com/Chezrush/AREA/server/internal/engine/store/db"
	"github.com/Chezrush/AREA/server/internal/platform/queue"
)

var (
	// ErrReviewNotFound means the user has no such review.
	ErrReviewNotFound = errors.New("step: review not found")
	// ErrReviewDecided means the review already has the other decision.
	ErrReviewDecided = errors.New("step: review already decided")
	// ErrReviewExpired means the answer comes after the deadline.
	ErrReviewExpired = errors.New("step: review expired")
)

// Reviews answers the reviews that suspend a run.
type Reviews struct {
	db     TxBeginner
	q      queue.Enqueuer
	clock  Clock
	logger *slog.Logger
}

// NewReviews returns the service that answers reviews. q only enqueues.
func NewReviews(database TxBeginner, q queue.Enqueuer, clk Clock, logger *slog.Logger) *Reviews {
	return &Reviews{db: database, q: q, clock: clk, logger: logger}
}

// Answer is what the user says of the value of a review.
type Answer struct {
	UserID   uuid.UUID
	ReviewID uuid.UUID
	Approve  bool
	// EditedValue replaces the value of an approval; nil keeps it.
	EditedValue *string
}

func (a Answer) status() string {
	if a.Approve {
		return "approved"
	}
	return "rejected"
}

// Decide records the answer and moves the run on in one transaction: an
// approval queues the next step, a refusal ends the run. The same decision
// again changes nothing.
func (r *Reviews) Decide(ctx context.Context, a Answer) error {
	now := r.clock.Now()
	var runID pgtype.UUID
	var recorded bool
	var done *db.FinishRunRow // set when the answer ends the run
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		q := db.New(tx)
		var err error
		runID, err = q.FindReviewRun(ctx, db.FindReviewRunParams{ID: pgUUID(a.ReviewID), UserID: pgUUID(a.UserID)})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrReviewNotFound
		}
		if err != nil {
			return fmt.Errorf("find review: %w", err)
		}
		if _, err := q.LockRun(ctx, runID); err != nil {
			return fmt.Errorf("lock run: %w", err)
		}
		review, err := q.GetReviewToDecide(ctx, pgUUID(a.ReviewID))
		if err != nil {
			return fmt.Errorf("read review: %w", err)
		}
		switch {
		case review.Status == a.status():
			return nil
		case review.Status == "expired", review.Status == "pending" && !now.Before(review.ExpiresAt.Time):
			return ErrReviewExpired
		case review.Status != "pending":
			return ErrReviewDecided
		}
		recorded = true
		if err := publish(ctx, q, runID, review, a, now); err != nil {
			return err
		}
		if a.Approve {
			return r.resume(ctx, tx, runID, review.NextNodeID)
		}
		row, err := q.FinishRun(ctx, db.FinishRunParams{ID: runID, Status: "rejected", Now: pgtype.Timestamptz{Time: now, Valid: true}})
		if err != nil {
			return fmt.Errorf("finish run: %w", err)
		}
		done = &row
		return nil
	})
	if err != nil {
		return fmt.Errorf("step: decide review: %w", err)
	}
	if !recorded {
		return nil
	}
	run := uuid.UUID(runID.Bytes)
	r.logger.InfoContext(ctx, "review decided", slog.String("run_id", run.String()), slog.String("review_id", a.ReviewID.String()),
		slog.String("decision", a.status()), slog.Bool("edited", a.EditedValue != nil))
	if done != nil {
		logFinished(ctx, r.logger, run, "rejected", now.Sub(done.CreatedAt.Time), done.TraceID)
	}
	return nil
}

// publish writes the answer in the review and in its step. It comes before the
// end of the run, which then refuses any change.
func publish(ctx context.Context, q *db.Queries, runID pgtype.UUID, review db.GetReviewToDecideRow, a Answer, at time.Time) error {
	now := pgtype.Timestamptz{Time: at, Valid: true}
	published := map[string]any{"decision": a.status(), "decided_by": "user", "decided_at": at.UTC().Format(time.RFC3339)}
	var edited pgtype.Text
	if a.Approve {
		published["value"] = review.Value
		if a.EditedValue != nil {
			edited = pgtype.Text{String: *a.EditedValue, Valid: true}
			published["value"] = *a.EditedValue
		}
	}
	outputs, err := json.Marshal(published)
	if err != nil {
		return fmt.Errorf("outputs: %w", err)
	}
	if err := q.DecideReview(ctx, db.DecideReviewParams{ID: pgUUID(a.ReviewID), Status: a.status(), Now: now, EditedValue: edited}); err != nil {
		return fmt.Errorf("store the answer: %w", err)
	}
	if err := one(q.FinishReviewStep(ctx, db.FinishReviewStepParams{RunID: runID, NodeID: review.NodeID, Outputs: outputs, Now: now})); err != nil {
		return fmt.Errorf("finish step: %w", err)
	}
	return nil
}

// resume queues the step after the review.
func (r *Reviews) resume(ctx context.Context, tx pgx.Tx, runID pgtype.UUID, nodeID string) error {
	if err := one(db.New(tx).ResumeRun(ctx, runID)); err != nil {
		return fmt.Errorf("resume run: %w", err)
	}
	next := jobs.StepArgs{RunID: uuid.UUID(runID.Bytes).String(), NodeID: nodeID}
	if err := r.q.EnqueueTx(ctx, tx, next, queue.InsertOpts{Unique: true}); err != nil {
		return fmt.Errorf("queue the next step: %w", err)
	}
	return nil
}

// one refuses an update that did not change its row.
func one(changed int64, err error) error {
	if err == nil && changed != 1 {
		return errors.New("the run does not wait for this review")
	}
	return err
}
