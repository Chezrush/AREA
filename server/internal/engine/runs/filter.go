package runs

import (
	"context"
	"fmt"
	"slices"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Chezrush/AREA/server/internal/engine/store/db"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// MaxWorkflows is how many workflows one filter may name.
const MaxWorkflows = 1000

// Group is a set of runs that the clients filter on.
type Group int

// Groups.
const (
	// Everything is every run.
	Everything Group = iota
	// Attention is the runs that wait for their user: a review, or a connection
	// to make again.
	Attention
	// Review is the runs that a review stopped or ended.
	Review
)

var (
	reviewStatuses = []string{"suspended", "rejected", "expired"}
	// attentionCodes are the failures that the user can repair.
	attentionCodes = []string{string(apperr.ConnectionNeedsReauth), string(apperr.ConnectionNotFound)}
)

// Selection is the part of a filter that List and Count share.
type Selection struct {
	WorkflowID  uuid.UUID   // zero: every workflow
	WorkflowIDs []uuid.UUID // empty: every workflow
	From        time.Time   // included; zero: since the first run
	To          time.Time   // excluded; zero: until the last run
}

func (s Selection) check() error {
	if !s.From.IsZero() && !s.To.IsZero() && s.From.After(s.To) {
		return &PeriodError{Field: "from", Message: "after the end of the period"}
	}
	return nil
}

func (s Selection) workflows() []pgtype.UUID {
	if len(s.WorkflowIDs) == 0 {
		return nil
	}
	ids := make([]pgtype.UUID, len(s.WorkflowIDs))
	for i, id := range s.WorkflowIDs {
		ids[i] = pgUUID(id)
	}
	return ids
}

// statuses gives the states that f lets through: nil for all of them, empty when
// its states and its group exclude each other.
func (f Filter) statuses() []string {
	switch {
	case f.Group != Review:
		return f.Statuses
	case f.Statuses == nil:
		return reviewStatuses
	}
	both := []string{}
	for _, s := range f.Statuses {
		if slices.Contains(reviewStatuses, s) {
			both = append(both, s)
		}
	}
	return both
}

// StatusCounts counts runs by status and by group.
type StatusCounts struct {
	Total     int64
	Queued    int64
	Running   int64
	Retrying  int64
	Suspended int64
	Succeeded int64
	Failed    int64
	Rejected  int64
	Expired   int64
	Attention int64
	Review    int64
}

// Count counts the runs of the user that List lists for the same selection.
func (s *Store) Count(ctx context.Context, userID uuid.UUID, sel Selection) (StatusCounts, error) {
	if err := sel.check(); err != nil {
		return StatusCounts{}, err
	}
	row, err := db.New(s.db).CountRuns(ctx, db.CountRunsParams{
		UserID:         pgUUID(userID),
		WorkflowID:     optionalUUID(sel.WorkflowID),
		WorkflowIds:    sel.workflows(),
		CreatedFrom:    optionalTimestamp(sel.From),
		CreatedBefore:  optionalTimestamp(sel.To),
		AttentionCodes: attentionCodes,
	})
	if err != nil {
		return StatusCounts{}, fmt.Errorf("runs: count: %w", err)
	}
	return StatusCounts{
		Total: row.Total, Queued: row.Queued, Running: row.Running, Retrying: row.Retrying, Suspended: row.Suspended,
		Succeeded: row.Succeeded, Failed: row.Failed, Rejected: row.Rejected, Expired: row.Expired,
		Attention: row.Attention, Review: row.Suspended + row.Rejected + row.Expired,
	}, nil
}

func optionalUUID(id uuid.UUID) pgtype.UUID {
	return pgtype.UUID{Bytes: id, Valid: id != uuid.UUID{}}
}

func optionalTimestamp(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t, Valid: !t.IsZero()}
}
