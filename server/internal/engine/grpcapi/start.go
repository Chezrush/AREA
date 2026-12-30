package grpcapi

import (
	"context"
	"errors"
	"log/slog"
	"uuid"

	enginev1 "github.com/Chezrush/AREA/server/gen/area/engine/v1"
	"github.com/Chezrush/AREA/server/internal/engine/ingest"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// StartRun starts a run of the caller on demand.
func (s *Server) StartRun(ctx context.Context, req *enginev1.StartRunRequest) (*enginev1.StartRunResponse, error) {
	user, err := caller(ctx)
	if err != nil {
		return nil, err
	}
	workflow, err := uuid.Parse(req.GetWorkflowId())
	if err != nil {
		return nil, apiError(apperr.RequestInvalid, "workflow_id is not a UUID")
	}
	version, err := uuid.Parse(req.GetWorkflowVersionId())
	if err != nil {
		return nil, apiError(apperr.RequestInvalid, "workflow_version_id is not a UUID")
	}
	id, err := s.ingest.Start(ctx, ingest.Demand{
		UserID: user, WorkflowID: workflow, WorkflowVersionID: version, Outputs: req.GetTriggerOutputs().AsMap(),
	})
	if errors.Is(err, ingest.ErrHookNotFound) {
		return nil, apiError(apperr.WorkflowNotFound, "no such workflow, or its last change never reached engine: save it again")
	}
	if err != nil {
		s.logger.ErrorContext(ctx, "start run failed", slog.String("workflow_id", workflow.String()), slog.Any("error", err))
		return nil, apiError(apperr.EngineUnavailable, "run not started, retry later")
	}
	return &enginev1.StartRunResponse{RunId: id.String()}, nil
}
