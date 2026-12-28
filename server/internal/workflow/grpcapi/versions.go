package grpcapi

import (
	"context"

	"google.golang.org/protobuf/types/known/timestamppb"

	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/workflow/app"
)

// ListVersions implements WorkflowService.
func (s *Server) ListVersions(ctx context.Context, req *workflowv1.ListVersionsRequest) (*workflowv1.ListVersionsResponse, error) {
	user, id, err := callerAndWorkflow(ctx, req.GetWorkflowId())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	list, next, err := s.workflows.ListVersions(ctx, user, id, int(req.GetLimit()), req.GetCursor())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	response := &workflowv1.ListVersionsResponse{NextCursor: next}
	for _, v := range list {
		response.Versions = append(response.Versions, &workflowv1.VersionSummary{
			Id: v.ID.String(), Version: v.Number, CreatedAt: timestamppb.New(v.CreatedAt), NodeCount: v.Nodes,
		})
	}
	return response, nil
}

// GetVersionByNumber implements WorkflowService.
func (s *Server) GetVersionByNumber(ctx context.Context, req *workflowv1.GetVersionByNumberRequest) (*workflowv1.GetVersionByNumberResponse, error) {
	user, id, err := callerAndWorkflow(ctx, req.GetWorkflowId())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	v, err := s.workflows.VersionByNumber(ctx, user, id, req.GetVersion())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	return &workflowv1.GetVersionByNumberResponse{Version: versionProto(v)}, nil
}

// RestoreVersion implements WorkflowService.
func (s *Server) RestoreVersion(ctx context.Context, req *workflowv1.RestoreVersionRequest) (*workflowv1.RestoreVersionResponse, error) {
	user, id, err := callerAndWorkflow(ctx, req.GetWorkflowId())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	w, err := s.workflows.RestoreVersion(ctx, user, id, req.GetVersion())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	return &workflowv1.RestoreVersionResponse{Workflow: s.workflow(ctx, w)}, nil
}

func versionProto(v app.Version) *workflowv1.WorkflowVersion {
	return &workflowv1.WorkflowVersion{
		Id: v.ID.String(), WorkflowId: v.WorkflowID.String(), Version: v.Number,
		Graph: v.Graph, CreatedAt: timestamppb.New(v.CreatedAt),
	}
}
