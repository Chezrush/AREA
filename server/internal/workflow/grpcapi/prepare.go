package grpcapi

import (
	"context"

	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
)

// PrepareRun implements WorkflowService.
func (s *Server) PrepareRun(ctx context.Context, req *workflowv1.PrepareRunRequest) (*workflowv1.PrepareRunResponse, error) {
	user, err := caller(ctx)
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	id, err := parseID("workflow_id", req.GetWorkflowId())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	ready, err := s.workflows.PrepareRun(ctx, user, id, req.GetTriggerValues())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	return &workflowv1.PrepareRunResponse{WorkflowVersionId: ready.VersionID.String(), TriggerNodeId: ready.TriggerNodeID}, nil
}
