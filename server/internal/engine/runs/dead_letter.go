package runs

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Chezrush/AREA/server/internal/engine/store/db"
)

// ErrNoDeadLetter means the user has no dead letter with this id.
var ErrNoDeadLetter = errors.New("runs: dead letter not found")

// DeadLetter is a run that failed, and the step that failed it.
type DeadLetter struct {
	ID                uuid.UUID
	RunID             uuid.UUID
	WorkflowID        uuid.UUID
	WorkflowVersionID uuid.UUID
	NodeID            string
	Attempts          int
	ErrorCode         string // of the last attempt
	Failure           *Failure
	CreatedAt         time.Time
	ReplayRunID       *uuid.UUID // nil until the run is replayed
	ReplayedAt        *time.Time
	Inputs            map[string]any // set by DeadLetter only
}

// DeadLetters returns a page of the user's dead letters, newest first, and the
// cursor of the next one, empty on the last. limit is 1 to MaxLimit; replayed
// keeps those already replayed, or the others, and nil keeps both.
func (s *Store) DeadLetters(ctx context.Context, userID uuid.UUID, limit int, after string, replayed *bool) ([]DeadLetter, string, error) {
	params := db.ListDeadLettersParams{
		UserID:   pgUUID(userID),
		RowLimit: int32(limit + 1), //nolint:gosec // G115: the caller bounds limit
	}
	if replayed != nil {
		params.Replayed = pgtype.Bool{Bool: *replayed, Valid: true}
	}
	if after != "" {
		c, err := decodeCursor(after)
		if err != nil {
			return nil, "", err
		}
		params.AfterCreatedAt = pgtype.Timestamptz{Time: c.CreatedAt, Valid: true}
		params.AfterID = pgUUID(c.ID)
	}
	rows, err := db.New(s.db).ListDeadLetters(ctx, params)
	if err != nil {
		return nil, "", fmt.Errorf("runs: list dead letters: %w", err)
	}
	next := ""
	if len(rows) > limit {
		rows = rows[:limit]
		last := rows[len(rows)-1]
		next = encodeCursor(cursor{CreatedAt: last.CreatedAt.Time, ID: uuid.UUID(last.ID.Bytes)})
	}
	list := make([]DeadLetter, len(rows))
	for i, r := range rows {
		list[i] = toDeadLetter(r)
	}
	return list, next, nil
}

// DeadLetter returns one dead letter of the user. Another user's is
// ErrNoDeadLetter.
func (s *Store) DeadLetter(ctx context.Context, userID, id uuid.UUID) (DeadLetter, error) {
	r, err := db.New(s.db).GetDeadLetter(ctx, db.GetDeadLetterParams{ID: pgUUID(id), UserID: pgUUID(userID)})
	if errors.Is(err, pgx.ErrNoRows) {
		return DeadLetter{}, ErrNoDeadLetter
	}
	if err != nil {
		return DeadLetter{}, fmt.Errorf("runs: get dead letter: %w", err)
	}
	letter := toDeadLetter(db.ListDeadLettersRow{
		ID: r.ID, RunID: r.RunID, WorkflowID: r.WorkflowID, WorkflowVersionID: r.WorkflowVersionID, NodeID: r.NodeID,
		CreatedAt: r.CreatedAt, Attempt: r.Attempt, ErrorCode: r.ErrorCode,
		ProviderStatus: r.ProviderStatus, ProviderReason: r.ProviderReason, RetryAfterSeconds: r.RetryAfterSeconds,
		ReplayRunID: r.ReplayRunID, ReplayedAt: r.ReplayedAt,
	})
	if err := json.Unmarshal(r.Inputs, &letter.Inputs); err != nil {
		return DeadLetter{}, fmt.Errorf("runs: inputs of dead letter %s: %w", id, err)
	}
	return letter, nil
}

func toDeadLetter(r db.ListDeadLettersRow) DeadLetter {
	return DeadLetter{
		ID: uuid.UUID(r.ID.Bytes), RunID: uuid.UUID(r.RunID.Bytes),
		WorkflowID: uuid.UUID(r.WorkflowID.Bytes), WorkflowVersionID: uuid.UUID(r.WorkflowVersionID.Bytes),
		NodeID: r.NodeID, Attempts: int(r.Attempt), ErrorCode: r.ErrorCode.String,
		Failure: toFailure(r.ProviderStatus, r.ProviderReason, r.RetryAfterSeconds), CreatedAt: r.CreatedAt.Time,
		ReplayRunID: optionalID(r.ReplayRunID), ReplayedAt: optionalTime(r.ReplayedAt),
	}
}
