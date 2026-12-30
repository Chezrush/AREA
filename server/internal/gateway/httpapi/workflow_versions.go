package httpapi

import (
	"context"
	"fmt"
	"unicode/utf8"
	"uuid"

	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/requestid"
)

// ListWorkflowVersions implements GET /v1/workflows/{workflowId}/versions.
func (s *Server) ListWorkflowVersions(ctx context.Context, request ListWorkflowVersionsRequestObject) (ListWorkflowVersionsResponseObject, error) {
	ask := &workflowv1.ListVersionsRequest{WorkflowId: uuid.UUID(request.WorkflowId).String()}
	if limit := request.Params.Limit; limit != nil {
		ask.Limit = int32(*limit) //nolint:gosec // G115: the contract bounds it to 100
	}
	if cursor := request.Params.Cursor; cursor != nil {
		if !utf8.ValidString(*cursor) {
			return nil, apperr.New(apperr.RequestInvalid, "The cursor is unreadable.")
		}
		ask.Cursor = *cursor
	}
	ctx, cancel := context.WithTimeout(ctx, s.workflowTimeout)
	defer cancel()
	res, err := s.workflows.ListVersions(ctx, ask)
	if err != nil {
		return nil, err
	}
	page := WorkflowVersionPage{Items: []WorkflowVersionSummary{}}
	for _, v := range res.GetVersions() {
		page.Items = append(page.Items, WorkflowVersionSummary{
			Version: int(v.GetVersion()), CreatedAt: v.GetCreatedAt().AsTime(), NodeCount: int(v.GetNodeCount()),
		})
	}
	if next := res.GetNextCursor(); next != "" {
		page.NextCursor = &next
	}
	id := requestid.FromContext(ctx)
	return ListWorkflowVersions200JSONResponse{Body: page, Headers: ListWorkflowVersions200ResponseHeaders{XRequestID: &id}}, nil
}

// GetWorkflowVersion implements GET /v1/workflows/{workflowId}/versions/{version}.
func (s *Server) GetWorkflowVersion(ctx context.Context, request GetWorkflowVersionRequestObject) (GetWorkflowVersionResponseObject, error) {
	ctx, cancel := context.WithTimeout(ctx, s.workflowTimeout)
	defer cancel()
	res, err := s.workflows.GetVersionByNumber(ctx, &workflowv1.GetVersionByNumberRequest{
		WorkflowId: uuid.UUID(request.WorkflowId).String(), Version: request.Version,
	})
	if err != nil {
		return nil, err
	}
	v := res.GetVersion()
	graph, err := graphBody(v.GetGraph())
	if err != nil {
		return nil, fmt.Errorf("workflow version %s: %w", v.GetId(), err)
	}
	id := requestid.FromContext(ctx)
	return GetWorkflowVersion200JSONResponse{
		Body:    WorkflowVersion{Version: int(v.GetVersion()), CreatedAt: v.GetCreatedAt().AsTime(), Graph: graph},
		Headers: GetWorkflowVersion200ResponseHeaders{XRequestID: &id},
	}, nil
}

// RestoreWorkflowVersion implements POST /v1/workflows/{workflowId}/versions/{version}/restore.
func (s *Server) RestoreWorkflowVersion(ctx context.Context, request RestoreWorkflowVersionRequestObject) (RestoreWorkflowVersionResponseObject, error) {
	ctx, cancel := context.WithTimeout(ctx, s.workflowTimeout)
	defer cancel()
	res, err := s.workflows.RestoreVersion(ctx, &workflowv1.RestoreVersionRequest{
		WorkflowId: uuid.UUID(request.WorkflowId).String(), Version: request.Version,
	})
	if err != nil {
		return nil, graphRefusal(err)
	}
	body, err := workflowBodyOf(res.GetWorkflow())
	if err != nil {
		return nil, err
	}
	id := requestid.FromContext(ctx)
	return RestoreWorkflowVersion200JSONResponse{Body: body, Headers: RestoreWorkflowVersion200ResponseHeaders{XRequestID: &id}}, nil
}
