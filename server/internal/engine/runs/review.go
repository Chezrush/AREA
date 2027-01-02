package runs

import (
	"context"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Chezrush/AREA/server/internal/engine/store/db"
)

// ErrNoReview means the user has no review with this id.
var ErrNoReview = errors.New("runs: review not found")

// maxListedValue is the length of a value in Reviews, in characters.
const maxListedValue = 1000

// HumanReview is a run stopped at a review node until its user answers.
type HumanReview struct {
	ID                uuid.UUID
	RunID             uuid.UUID
	WorkflowID        uuid.UUID
	WorkflowVersionID uuid.UUID
	NodeID            string
	Status            string
	Value             string
	EditedValue       string // what the user approved in its place, empty if unchanged
	Truncated         bool   // Value or EditedValue was cut, by Reviews only
	OnTimeout         string // what happens at ExpiresAt without an answer
	CreatedAt         time.Time
	ExpiresAt         time.Time
	DecidedAt         *time.Time // nil while it waits
	TimedOut          bool       // decided at the deadline, without an answer
}

// Reviews returns a page of the user's reviews and the cursor of the next one,
// empty on the last: those that wait, the first deadline first, or those
// decided, the latest first. limit is 1 to MaxLimit.
func (s *Store) Reviews(ctx context.Context, userID uuid.UUID, limit int, after string, decided bool) ([]HumanReview, string, error) {
	params := db.ListPendingReviewsParams{
		UserID:    pgUUID(userID),
		MaxLength: maxListedValue,
		RowLimit:  int32(limit + 1), //nolint:gosec // G115: the caller bounds limit
	}
	if after != "" {
		c, err := decodeCursor(after)
		if err != nil {
			return nil, "", err
		}
		params.AfterAt = pgtype.Timestamptz{Time: c.CreatedAt, Valid: true}
		params.AfterID = pgUUID(c.ID)
	}
	list, err := readReviews(ctx, db.New(s.db), params, decided)
	if err != nil {
		return nil, "", fmt.Errorf("runs: list reviews: %w", err)
	}
	if len(list) <= limit {
		return list, "", nil
	}
	list = list[:limit]
	last := list[limit-1]
	at := last.ExpiresAt
	if decided {
		at = *last.DecidedAt
	}
	return list, encodeCursor(cursor{CreatedAt: at, ID: last.ID}), nil
}

func readReviews(ctx context.Context, q *db.Queries, params db.ListPendingReviewsParams, decided bool) ([]HumanReview, error) {
	list := []HumanReview{}
	if decided {
		rows, err := q.ListDecidedReviews(ctx, db.ListDecidedReviewsParams(params))
		for _, r := range rows {
			list = append(list, toReview(db.GetReviewRow(r)))
		}
		return list, err
	}
	rows, err := q.ListPendingReviews(ctx, params)
	for _, r := range rows {
		list = append(list, toReview(db.GetReviewRow(r)))
	}
	return list, err
}

// Review returns one review of the user with its whole value. Another user's is
// ErrNoReview.
func (s *Store) Review(ctx context.Context, userID, id uuid.UUID) (HumanReview, error) {
	r, err := db.New(s.db).GetReview(ctx, db.GetReviewParams{ID: pgUUID(id), UserID: pgUUID(userID)})
	if errors.Is(err, pgx.ErrNoRows) {
		return HumanReview{}, ErrNoReview
	}
	if err != nil {
		return HumanReview{}, fmt.Errorf("runs: get review: %w", err)
	}
	return toReview(r), nil
}

func toReview(r db.GetReviewRow) HumanReview {
	return HumanReview{
		ID: uuid.UUID(r.ID.Bytes), RunID: uuid.UUID(r.RunID.Bytes),
		WorkflowID: uuid.UUID(r.WorkflowID.Bytes), WorkflowVersionID: uuid.UUID(r.WorkflowVersionID.Bytes),
		NodeID: r.NodeID, Status: r.Status, Value: r.Value, EditedValue: r.EditedValue, Truncated: r.ValueTruncated, OnTimeout: r.OnTimeout,
		CreatedAt: r.CreatedAt.Time, ExpiresAt: r.ExpiresAt.Time, DecidedAt: optionalTime(r.DecidedAt), TimedOut: r.TimedOut,
	}
}
