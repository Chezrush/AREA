package grpcapi

import (
	"context"
	"log/slog"

	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/workflow/app"
)

// List implements WorkflowService.
func (s *Server) List(ctx context.Context, req *workflowv1.ListRequest) (*workflowv1.ListResponse, error) {
	user, err := caller(ctx)
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	page, err := s.workflows.List(ctx, user, app.Filter{
		Text: req.GetQuery(), TextProviderIDs: req.GetQueryProviderIds(), ProviderID: req.GetProviderId(), State: req.GetState(),
	}, int(req.GetLimit()), req.GetCursor())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	if page.Missing != nil {
		s.logger.WarnContext(ctx, "list without some of its summaries", slog.Any("error", page.Missing))
	}
	response := &workflowv1.ListResponse{NextCursor: page.Next, Counts: page.Counts}
	for _, item := range page.Items {
		w := workflowProto(item.Workflow)
		w.Summary = item.Summary
		response.Workflows = append(response.Workflows, w)
	}
	return response, nil
}
