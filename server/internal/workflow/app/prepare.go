package app

import (
	"context"
	"uuid"

	"google.golang.org/protobuf/types/known/structpb"

	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// TriggerChecker checks the values that a user gives in place of an event.
type TriggerChecker interface {
	// TriggerValues returns the values that the trigger of graph could not publish.
	TriggerValues(ctx context.Context, graph *workflowv1.Graph, values *structpb.Struct) ([]apperr.Field, error)
}

// Runnable names what a run executes: a version, and the node where it starts.
type Runnable struct {
	VersionID     uuid.UUID
	TriggerNodeID string
}

// PrepareRun returns what a run on demand of the workflow executes, or why it
// cannot run. A disabled workflow does not: its owner stopped it.
func (s *Service) PrepareRun(ctx context.Context, userID, id uuid.UUID, values *structpb.Struct) (Runnable, error) {
	w, err := s.store.Get(ctx, userID, id)
	if err != nil {
		return Runnable{}, storeError(err)
	}
	if !w.Enabled {
		return Runnable{}, apperr.New(apperr.WorkflowDisabled, "Enable the workflow to run it.")
	}
	fields, err := s.validator.TriggerValues(ctx, w.Graph, values)
	if err != nil {
		return Runnable{}, err
	}
	if len(fields) > 0 {
		return Runnable{}, apperr.Invalid(fields...)
	}
	return Runnable{VersionID: w.VersionID, TriggerNodeID: triggerOf(w.Graph).GetId()}, nil
}
