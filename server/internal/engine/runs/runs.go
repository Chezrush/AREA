// Package runs reads the run history of a user.
package runs

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Chezrush/AREA/server/internal/engine/store/db"
)

var (
	// ErrNotFound means the user has no run with this id.
	ErrNotFound = errors.New("runs: not found")
	// ErrInvalidCursor means the cursor was not made by List.
	ErrInvalidCursor = errors.New("runs: invalid cursor")
)

// Page bounds.
const (
	DefaultLimit = 20
	MaxLimit     = 100
)

// Run is one execution of a workflow version.
type Run struct {
	ID                uuid.UUID
	WorkflowID        uuid.UUID
	WorkflowVersionID uuid.UUID
	Status            string
	TriggerOutputs    map[string]any
	ErrorCode         string
	FailedNodeID      string // empty when no step failed
	CreatedAt         time.Time
	StartedAt         *time.Time
	FinishedAt        *time.Time
	NextRetryAt       *time.Time // set while the run is retrying
	LastNodeID        string     // last node that recorded a result; empty before the first
	ReplayOf          *uuid.UUID // the failed run that this one replays
	ReplayRunID       *uuid.UUID // the run that replays this one; set by Get only
	Steps             []Step     // set by Get only
}

// Step is one node executed in a run.
type Step struct {
	NodeID     string
	Status     string
	Attempt    int
	Inputs     map[string]any
	Outputs    map[string]any
	ErrorCode  string
	StartedAt  *time.Time
	FinishedAt *time.Time
	// SkippedReason is set on a skipped step only.
	SkippedReason string
	Attempts      []Attempt // empty for a step never retried
	Reused        bool      // done by the run that this one replays, not by this one
	Failure       *Failure  // what the provider answered; nil without a failure of its own
}

// Attempt is one try of a step that was retried.
type Attempt struct {
	Number    int
	StartedAt time.Time
	ErrorCode string // empty when it succeeded
}

// Failure is the answer of a provider to a failed step.
type Failure struct {
	Status     int // 0 when it did not answer
	Reason     string
	RetryAfter time.Duration // 0 when it asked for no wait
}

// Filter selects one page of runs.
type Filter struct {
	Selection
	Statuses []string // nil: every status
	Group    Group
	Limit    int    // 1 to MaxLimit
	Cursor   string // from a previous page; empty for the first
}

// Clock gives the current time.
type Clock interface {
	Now() time.Time
}

// Store reads runs.
type Store struct {
	db    db.DBTX
	clock Clock
}

// New returns a Store.
func New(database db.DBTX, clock Clock) *Store {
	return &Store{db: database, clock: clock}
}

// List returns the user's runs, newest first, and the cursor of the next
// page, empty on the last one.
func (s *Store) List(ctx context.Context, userID uuid.UUID, f Filter) ([]Run, string, error) {
	if err := f.check(); err != nil {
		return nil, "", err
	}
	params := db.ListRunsParams{
		UserID:         pgUUID(userID),
		WorkflowID:     optionalUUID(f.WorkflowID),
		WorkflowIds:    f.workflows(),
		Statuses:       f.statuses(),
		Attention:      f.Group == Attention,
		AttentionCodes: attentionCodes,
		CreatedFrom:    optionalTimestamp(f.From),
		CreatedBefore:  optionalTimestamp(f.To),
		RowLimit:       int32(f.Limit + 1), //nolint:gosec // G115: the caller bounds Limit
	}
	if f.Cursor != "" {
		c, err := decodeCursor(f.Cursor)
		if err != nil {
			return nil, "", err
		}
		params.AfterCreatedAt = pgtype.Timestamptz{Time: c.CreatedAt, Valid: true}
		params.AfterID = pgUUID(c.ID)
	}

	rows, err := db.New(s.db).ListRuns(ctx, params)
	if err != nil {
		return nil, "", fmt.Errorf("runs: list: %w", err)
	}
	next := ""
	if len(rows) > f.Limit {
		rows = rows[:f.Limit]
		last := rows[len(rows)-1]
		next = encodeCursor(cursor{CreatedAt: last.CreatedAt.Time, ID: uuid.UUID(last.ID.Bytes)})
	}

	list := make([]Run, len(rows))
	for i, r := range rows {
		run, err := toRun(db.GetRunRow(r))
		if err != nil {
			return nil, "", err
		}
		list[i] = run
	}
	return list, next, nil
}

// Get returns one run of the user with its steps, in execution order. Another
// user's run is ErrNotFound.
func (s *Store) Get(ctx context.Context, userID, runID uuid.UUID) (Run, error) {
	q := db.New(s.db)
	row, err := q.GetRun(ctx, db.GetRunParams{ID: pgUUID(runID), UserID: pgUUID(userID)})
	if errors.Is(err, pgx.ErrNoRows) {
		return Run{}, ErrNotFound
	}
	if err != nil {
		return Run{}, fmt.Errorf("runs: get: %w", err)
	}
	run, err := toRun(row)
	if err != nil {
		return Run{}, err
	}

	replay, err := q.GetReplay(ctx, row.ID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return Run{}, fmt.Errorf("runs: replay: %w", err)
	}
	run.ReplayRunID = optionalID(replay)

	steps, err := q.ListRunSteps(ctx, row.ID)
	if err != nil {
		return Run{}, fmt.Errorf("runs: steps: %w", err)
	}
	attempts, err := readAttempts(ctx, q, row.ID)
	if err != nil {
		return Run{}, err
	}
	run.Steps = make([]Step, len(steps))
	for i, st := range steps {
		step := Step{
			NodeID:     st.NodeID,
			Status:     st.Status,
			Attempt:    int(st.Attempt),
			ErrorCode:  st.ErrorCode.String,
			StartedAt:  optionalTime(st.StartedAt),
			FinishedAt: optionalTime(st.FinishedAt),

			SkippedReason: st.SkippedReason.String,
			Attempts:      attempts[st.NodeID],
			Reused:        st.Reused,
			Failure:       toFailure(st.ProviderStatus, st.ProviderReason, st.RetryAfterSeconds),
		}
		if err := json.Unmarshal(st.Inputs, &step.Inputs); err != nil {
			return Run{}, fmt.Errorf("runs: inputs of %s: %w", st.NodeID, err)
		}
		if err := json.Unmarshal(st.Outputs, &step.Outputs); err != nil {
			return Run{}, fmt.Errorf("runs: outputs of %s: %w", st.NodeID, err)
		}
		run.Steps[i] = step
	}
	return run, nil
}

// readAttempts reads those of the steps that were retried, by node.
func readAttempts(ctx context.Context, q *db.Queries, runID pgtype.UUID) (map[string][]Attempt, error) {
	rows, err := q.ListRunStepAttempts(ctx, runID)
	if err != nil {
		return nil, fmt.Errorf("runs: attempts: %w", err)
	}
	attempts := map[string][]Attempt{}
	for _, r := range rows {
		attempts[r.NodeID] = append(attempts[r.NodeID], Attempt{
			Number: int(r.Attempt), StartedAt: r.StartedAt.Time, ErrorCode: r.ErrorCode.String,
		})
	}
	return attempts, nil
}

// toFailure is nil for a step that recorded no answer of a provider.
func toFailure(status pgtype.Int4, reason pgtype.Text, retryAfter pgtype.Int4) *Failure {
	if !status.Valid && !reason.Valid && !retryAfter.Valid {
		return nil
	}
	return &Failure{Status: int(status.Int32), Reason: reason.String, RetryAfter: time.Duration(retryAfter.Int32) * time.Second}
}

func toRun(r db.GetRunRow) (Run, error) {
	run := Run{
		ID:                uuid.UUID(r.ID.Bytes),
		WorkflowID:        uuid.UUID(r.WorkflowID.Bytes),
		WorkflowVersionID: uuid.UUID(r.WorkflowVersionID.Bytes),
		Status:            r.Status,
		ErrorCode:         r.ErrorCode.String,
		FailedNodeID:      r.FailedNodeID,
		LastNodeID:        r.LastNodeID,
		CreatedAt:         r.CreatedAt.Time,
		StartedAt:         optionalTime(r.StartedAt),
		FinishedAt:        optionalTime(r.FinishedAt),
		ReplayOf:          optionalID(r.ReplayOf),
	}
	// An earlier version of the worker leaves the date when the run goes on.
	if r.Status == "retrying" {
		run.NextRetryAt = optionalTime(r.NextRetryAt)
	}
	if err := json.Unmarshal(r.TriggerOutputs, &run.TriggerOutputs); err != nil {
		return Run{}, fmt.Errorf("runs: trigger outputs of %s: %w", run.ID, err)
	}
	return run, nil
}

// cursor is the last run of a page. It is opaque to clients.
type cursor struct {
	CreatedAt time.Time `json:"t"`
	ID        uuid.UUID `json:"id"`
}

func encodeCursor(c cursor) string {
	raw, _ := json.Marshal(c) //nolint:errchkjson // a time and a UUID always marshal
	return base64.RawURLEncoding.EncodeToString(raw)
}

func decodeCursor(s string) (cursor, error) {
	raw, err := base64.RawURLEncoding.DecodeString(s)
	if err != nil {
		return cursor{}, ErrInvalidCursor
	}
	var c cursor
	if err := json.Unmarshal(raw, &c); err != nil || c.CreatedAt.IsZero() || c.ID == (uuid.UUID{}) {
		return cursor{}, ErrInvalidCursor
	}
	return c, nil
}

func optionalID(id pgtype.UUID) *uuid.UUID {
	if !id.Valid {
		return nil
	}
	u := uuid.UUID(id.Bytes)
	return &u
}

func optionalTime(t pgtype.Timestamptz) *time.Time {
	if !t.Valid {
		return nil
	}
	return &t.Time
}

func pgUUID(u uuid.UUID) pgtype.UUID {
	return pgtype.UUID{Bytes: u, Valid: true}
}
