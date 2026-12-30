package ingest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"uuid"

	"github.com/jackc/pgx/v5"

	"github.com/Chezrush/AREA/server/internal/engine/store/db"
)

// ErrKeyReused means that the key started a run of another workflow, or with
// other outputs.
var ErrKeyReused = errors.New("ingest: idempotency key reused")

// Demand is a run that a user asks for, without waiting for an event.
type Demand struct {
	UserID            uuid.UUID
	WorkflowID        uuid.UUID
	WorkflowVersionID uuid.UUID
	// TriggerNodeID is a node of that version: the hook may still have another one.
	TriggerNodeID string
	// Outputs stand for those of the trigger.
	Outputs map[string]any
	// Key makes a repeated request return the first run; it may be empty.
	Key string
}

// Start creates the run of d and its first step job in one transaction, on an
// event of its own: a poll can neither find nor replace it. ErrHookNotFound
// means that the user has no such workflow here.
func (s *Ingest) Start(ctx context.Context, d Demand) (runID uuid.UUID, err error) {
	outputs, err := json.Marshal(nonNil(d.Outputs))
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("ingest: outputs: %w", err)
	}
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		q := db.New(tx)
		runID = uuid.NewV7()
		if d.Key != "" {
			taken, err := q.TakeStartKey(ctx, db.TakeStartKeyParams{UserID: pgUUID(d.UserID), Key: d.Key, RunID: pgUUID(runID)})
			if err != nil {
				return fmt.Errorf("take key: %w", err)
			}
			if taken == 0 {
				runID, err = started(ctx, q, d)
				return err
			}
		}
		hookID, err := q.GetHookOfWorkflow(ctx, db.GetHookOfWorkflowParams{WorkflowID: pgUUID(d.WorkflowID), UserID: pgUUID(d.UserID)})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrHookNotFound
		}
		if err != nil {
			return fmt.Errorf("load hook: %w", err)
		}
		eventID, err := q.InsertDemandEvent(ctx, db.InsertDemandEventParams{
			ID: pgUUID(uuid.NewV7()), HookID: hookID, RunID: pgUUID(runID), Outputs: outputs,
		})
		if err != nil {
			return fmt.Errorf("insert event: %w", err)
		}
		return s.startRun(ctx, tx, Hook{
			ID: uuid.UUID(hookID.Bytes), UserID: d.UserID, WorkflowID: d.WorkflowID,
			WorkflowVersionID: d.WorkflowVersionID, TriggerNodeID: d.TriggerNodeID,
		}, runID, eventID, outputs)
	})
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("ingest: start on demand: %w", err)
	}
	return runID, nil
}

// Started returns the run that d already started with its key. found is false
// when the key was never used.
func (s *Ingest) Started(ctx context.Context, d Demand) (runID uuid.UUID, found bool, err error) {
	err = pgx.BeginFunc(ctx, s.db, func(tx pgx.Tx) error {
		runID, err = started(ctx, db.New(tx), d)
		return err
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return uuid.UUID{}, false, nil
	}
	if err != nil {
		return uuid.UUID{}, false, fmt.Errorf("ingest: find started run: %w", err)
	}
	return runID, true, nil
}

// started is the run of the key of d, or ErrKeyReused when it is not the one
// that d asks for. The version is not compared: it may have changed since.
func started(ctx context.Context, q *db.Queries, d Demand) (uuid.UUID, error) {
	run, err := q.GetRunStartedWith(ctx, db.GetRunStartedWithParams{UserID: pgUUID(d.UserID), Key: d.Key})
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("find the run of the key: %w", err)
	}
	var outputs map[string]any
	if err := json.Unmarshal(run.TriggerOutputs, &outputs); err != nil {
		return uuid.UUID{}, fmt.Errorf("outputs of the run of the key: %w", err)
	}
	if uuid.UUID(run.WorkflowID.Bytes) != d.WorkflowID || !reflect.DeepEqual(outputs, nonNil(d.Outputs)) {
		return uuid.UUID{}, ErrKeyReused
	}
	return uuid.UUID(run.ID.Bytes), nil
}
