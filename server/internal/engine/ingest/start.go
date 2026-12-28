package ingest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"uuid"

	"github.com/jackc/pgx/v5"

	"github.com/Chezrush/AREA/server/internal/engine/store/db"
)

// Demand is a run that a user asks for, without waiting for an event.
type Demand struct {
	UserID            uuid.UUID
	WorkflowID        uuid.UUID
	WorkflowVersionID uuid.UUID
	// Outputs stand for those of the trigger.
	Outputs map[string]any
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
		hook, err := q.GetHookOfWorkflow(ctx, db.GetHookOfWorkflowParams{WorkflowID: pgUUID(d.WorkflowID), UserID: pgUUID(d.UserID)})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrHookNotFound
		}
		if err != nil {
			return fmt.Errorf("ingest: load hook: %w", err)
		}
		runID = uuid.NewV7()
		eventID, err := q.InsertDemandEvent(ctx, db.InsertDemandEventParams{
			ID: pgUUID(uuid.NewV7()), HookID: hook.ID, RunID: pgUUID(runID), Outputs: outputs,
		})
		if err != nil {
			return fmt.Errorf("ingest: insert event: %w", err)
		}
		return s.startRun(ctx, tx, Hook{
			ID: uuid.UUID(hook.ID.Bytes), UserID: d.UserID, WorkflowID: d.WorkflowID,
			WorkflowVersionID: d.WorkflowVersionID, TriggerNodeID: hook.TriggerNodeID,
		}, runID, eventID, outputs)
	})
	if err != nil {
		return uuid.UUID{}, fmt.Errorf("ingest: start on demand: %w", err)
	}
	return runID, nil
}
