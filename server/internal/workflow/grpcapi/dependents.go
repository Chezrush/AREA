package grpcapi

import (
	"context"

	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
)

// ListDependents implements WorkflowService.
func (s *Server) ListDependents(ctx context.Context, req *workflowv1.ListDependentsRequest) (*workflowv1.ListDependentsResponse, error) {
	user, err := caller(ctx)
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	list, err := s.workflows.Dependents(ctx, user, req.GetProviderIds())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	response := &workflowv1.ListDependentsResponse{}
	for _, d := range list {
		provider := &workflowv1.ProviderDependents{
			ProviderId: d.ProviderID,
			Total:      int32(d.Total), //nolint:gosec // G115: a user has a bounded number of workflows
		}
		for _, w := range d.Workflows {
			provider.Workflows = append(provider.Workflows, &workflowv1.Dependent{WorkflowId: w.ID.String(), Name: w.Name, Enabled: w.Enabled})
		}
		response.Providers = append(response.Providers, provider)
	}
	return response, nil
}

// PauseDependents implements WorkflowService.
func (s *Server) PauseDependents(ctx context.Context, req *workflowv1.PauseDependentsRequest) (*workflowv1.PauseDependentsResponse, error) {
	user, err := caller(ctx)
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	paused, err := s.workflows.PauseDependents(ctx, user, req.GetProviderId())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	response := &workflowv1.PauseDependentsResponse{}
	for _, id := range paused {
		response.WorkflowIds = append(response.WorkflowIds, id.String())
	}
	return response, nil
}
