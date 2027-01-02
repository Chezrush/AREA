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

// Reviews ends the reviews that suspend a run, by an answer or at their deadline.
type Reviews struct {
	db     TxBeginner
	q      queue.Enqueuer
	clock  Clock
	logger *slog.Logger
}

// NewReviews returns the service that ends reviews. q only enqueues.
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

// outcome is how a review ends; without a status, nothing changes.
type outcome struct {
	status   string  // approved, rejected or expired
	edited   *string // what the user put in place of the value
	timedOut bool    // nobody answered
}

func (o outcome) decidedBy() string {
	if o.timedOut {
		return "timeout"
	}
	return "user"
}

// Decide records the answer of the user. The same decision again changes
// nothing.
func (r *Reviews) Decide(ctx context.Context, a Answer) error {
	now := r.clock.Now()
	err := r.settle(ctx, a.UserID, a.ReviewID, now, func(review db.GetReviewToDecideRow) (outcome, error) {
		switch {
		case review.Status == a.status():
			return outcome{}, nil
		case review.Status == "expired", review.Status == "pending" && !now.Before(review.ExpiresAt.Time):
			return outcome{}, ErrReviewExpired
		case review.Status != "pending":
			return outcome{}, ErrReviewDecided
		}
		return outcome{status: a.status(), edited: a.EditedValue}, nil
	})
	if err != nil {
		return fmt.Errorf("step: decide review: %w", err)
	}
	return nil
}

// Expire ends at most batch reviews past their deadline, as their node says,
// and returns how many were due. One that fails does not hold the others.
func (r *Reviews) Expire(ctx context.Context, batch int) (int, error) {
	now := r.clock.Now()
	due, err := db.New(r.db).DueReviews(ctx, db.DueReviewsParams{
		Now:   pgtype.Timestamptz{Time: now, Valid: true},
		Batch: int32(batch), //nolint:gosec // G115: Config bounds the batch
	})
	if err != nil {
		return 0, fmt.Errorf("step: due reviews: %w", err)
	}
	var errs []error
	for _, d := range due {
		id := uuid.UUID(d.ID.Bytes)
		err := r.settle(ctx, uuid.UUID(d.UserID.Bytes), id, now, func(review db.GetReviewToDecideRow) (outcome, error) {
			if review.Status != "pending" {
				return outcome{}, nil // answered, or ended by another scheduler, meanwhile
			}
			return outcome{status: review.OnTimeout, timedOut: true}, nil
		})
		if err != nil {
			errs = append(errs, fmt.Errorf("step: expire review %s: %w", id, err))
		}
	}
	return len(due), errors.Join(errs...)
}

// settle ends a review as judge says and moves its run on in one transaction:
// an approval queues the next step, anything else ends the run. judge reads
// the review while its run is locked.
func (r *Reviews) settle(ctx context.Context, userID, reviewID uuid.UUID, now time.Time, judge func(db.GetReviewToDecideRow) (outcome, error)) error {
	var runID pgtype.UUID
	var end outcome
	var done *db.FinishRunRow // set when the run ends
	err := pgx.BeginFunc(ctx, r.db, func(tx pgx.Tx) error {
		q := db.New(tx)
		var err error
		runID, err = q.FindReviewRun(ctx, db.FindReviewRunParams{ID: pgUUID(reviewID), UserID: pgUUID(userID)})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrReviewNotFound
		}
		if err != nil {
			return fmt.Errorf("find review: %w", err)
		}
		if _, err := q.LockRun(ctx, runID); err != nil {
			return fmt.Errorf("lock run: %w", err)
		}
		review, err := q.GetReviewToDecide(ctx, pgUUID(reviewID))
		if err != nil {
			return fmt.Errorf("read review: %w", err)
		}
		if end, err = judge(review); err != nil || end.status == "" {
			return err
		}
		if err := publish(ctx, q, runID, reviewID, review, end, now); err != nil {
			return err
		}
		if end.status == "approved" {
			return r.resume(ctx, tx, runID, review.NextNodeID)
		}
		row, err := q.FinishRun(ctx, db.FinishRunParams{ID: runID, Status: end.status, Now: pgtype.Timestamptz{Time: now, Valid: true}})
		if err != nil {
			return fmt.Errorf("finish run: %w", err)
		}
		done = &row
		return nil
	})
	if err != nil {
		return fmt.Errorf("end the review: %w", err)
	}
	if end.status == "" {
		return nil
	}
	run := uuid.UUID(runID.Bytes)
	r.logger.InfoContext(ctx, "review decided", slog.String("run_id", run.String()), slog.String("review_id", reviewID.String()),
		slog.String("decision", end.status), slog.String("by", end.decidedBy()), slog.Bool("edited", end.edited != nil))
	if done != nil {
		logFinished(ctx, r.logger, run, end.status, now.Sub(done.CreatedAt.Time), done.TraceID)
	}
	return nil
}

// publish writes the outcome in the review and in its step. It comes before
// the end of the run, which then refuses any change.
func publish(ctx context.Context, q *db.Queries, runID pgtype.UUID, reviewID uuid.UUID, review db.GetReviewToDecideRow, end outcome, at time.Time) error {
	now := pgtype.Timestamptz{Time: at, Valid: true}
	published := map[string]any{"decision": end.status, "decided_by": end.decidedBy(), "decided_at": at.UTC().Format(time.RFC3339)}
	var edited pgtype.Text
	if end.status == "approved" {
		published["value"] = review.Value
		if end.edited != nil {
			edited = pgtype.Text{String: *end.edited, Valid: true}
			published["value"] = *end.edited
		}
	}
	outputs, err := json.Marshal(published)
	if err != nil {
		return fmt.Errorf("outputs: %w", err)
	}
	err = q.DecideReview(ctx, db.DecideReviewParams{
		ID: pgUUID(reviewID), Status: end.status, Now: now, EditedValue: edited, TimedOut: end.timedOut,
	})
	if err != nil {
		return fmt.Errorf("store the decision: %w", err)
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
