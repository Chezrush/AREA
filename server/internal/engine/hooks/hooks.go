// Package hooks keeps the desired state of each workflow's hook, as workflow
// sends it through SetHook.
package hooks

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

// ErrNotFound means that the workflow's hook belongs to another user.
var ErrNotFound = errors.New("hooks: not found")

// Clock gives the current time.
type Clock interface {
	Now() time.Time
}

// Desired is the complete state of one workflow's hook.
type Desired struct {
	WorkflowID        uuid.UUID
	Revision          int64
	UserID            uuid.UUID
	WorkflowVersionID uuid.UUID
	Enabled           bool
	TriggerNodeID     string
	ProviderID        string
	TriggerID         string
	ConnectionID      uuid.UUID // zero: none
	Params            map[string]any
}

// Store writes hooks.
type Store struct {
	db           db.DBTX
	clock        Clock
	pollInterval time.Duration
}

// New returns a Store whose new hooks are polled every pollInterval.
func New(database db.DBTX, c Clock, pollInterval time.Duration) *Store {
	return &Store{db: database, clock: c, pollInterval: pollInterval}
}

// Set stores d unless the hook already has a revision at least as high, in
// which case applied is false and nothing changes. Either way it returns the
// id of the workflow's hook. A hook never changes user: ErrNotFound.
func (s *Store) Set(ctx context.Context, d Desired) (id uuid.UUID, applied bool, err error) {
	params := d.Params
	if params == nil {
		params = map[string]any{}
	}
	rawParams, err := json.Marshal(params)
	if err != nil {
		return uuid.UUID{}, false, fmt.Errorf("hooks: params: %w", err)
	}

	q := db.New(s.db)
	now := s.clock.Now()
	row, err := q.UpsertHook(ctx, db.UpsertHookParams{
		ID:                pgUUID(uuid.NewV7()),
		WorkflowID:        pgUUID(d.WorkflowID),
		Revision:          d.Revision,
		UserID:            pgUUID(d.UserID),
		WorkflowVersionID: pgUUID(d.WorkflowVersionID),
		TriggerNodeID:     d.TriggerNodeID,
		ProviderID:        d.ProviderID,
		TriggerID:         d.TriggerID,
		ConnectionID:      pgtype.UUID{Bytes: d.ConnectionID, Valid: d.ConnectionID != uuid.UUID{}},
		Params:            rawParams,
		Enabled:           d.Enabled,
		PollInterval:      pgtype.Interval{Microseconds: s.pollInterval.Microseconds(), Valid: true},
		Now:               pgtype.Timestamptz{Time: now, Valid: true},
		Soon:              pgtype.Timestamptz{Time: now.Add(changedHookDelay), Valid: true},
	})
	if err == nil {
		return uuid.UUID(row.Bytes), true, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return uuid.UUID{}, false, fmt.Errorf("hooks: upsert: %w", err)
	}

	row, err = q.GetHookIDByWorkflow(ctx, db.GetHookIDByWorkflowParams{WorkflowID: pgUUID(d.WorkflowID), UserID: pgUUID(d.UserID)})
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.UUID{}, false, ErrNotFound
	}
	if err != nil {
		return uuid.UUID{}, false, fmt.Errorf("hooks: load: %w", err)
	}
	return uuid.UUID(row.Bytes), false, nil
}

// changedHookDelay bounds how often toggling or editing a workflow can force a poll.
const changedHookDelay = 30 * time.Second

func pgUUID(u uuid.UUID) pgtype.UUID {
	return pgtype.UUID{Bytes: u, Valid: true}
}
