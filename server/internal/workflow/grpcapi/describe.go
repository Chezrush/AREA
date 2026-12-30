package grpcapi

import (
	"context"
	"uuid"

	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
)

// DescribeVersions implements WorkflowService.
func (s *Server) DescribeVersions(ctx context.Context, req *workflowv1.DescribeVersionsRequest) (*workflowv1.DescribeVersionsResponse, error) {
	user, err := caller(ctx)
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	ids := make([]uuid.UUID, len(req.GetVersionIds()))
	for i, value := range req.GetVersionIds() {
		if ids[i], err = parseID("version_ids", value); err != nil {
			return nil, s.fail(ctx, err)
		}
	}
	described, err := s.workflows.Describe(ctx, user, ids)
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	response := &workflowv1.DescribeVersionsResponse{}
	for _, d := range described {
		response.Versions = append(response.Versions, &workflowv1.VersionDescription{
			VersionId: d.VersionID.String(), WorkflowId: d.WorkflowID.String(), WorkflowName: d.WorkflowName,
			Version: d.Number, Nodes: d.Nodes,
		})
	}
	return response, nil
}

// FindByName implements WorkflowService.
func (s *Server) FindByName(ctx context.Context, req *workflowv1.FindByNameRequest) (*workflowv1.FindByNameResponse, error) {
	user, err := caller(ctx)
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	found, err := s.workflows.FindByName(ctx, user, req.GetText())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	response := &workflowv1.FindByNameResponse{}
	for _, id := range found {
		response.WorkflowIds = append(response.WorkflowIds, id.String())
	}
	return response, nil
}
