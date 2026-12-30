package grpcapi

import (
	"context"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	"github.com/Chezrush/AREA/server/internal/connector/app"
)

// ListOptions implements ConnectorService.
func (s *Server) ListOptions(ctx context.Context, req *connectorv1.ListOptionsRequest) (*connectorv1.ListOptionsResponse, error) {
	userID, err := user(ctx)
	if err != nil {
		return nil, s.apiError(ctx, "list options", err)
	}
	options, next, err := s.runner.Options(ctx, app.OptionQuery{
		UserID: userID, ProviderID: req.GetProviderId(), Source: req.GetSource(), Parent: req.GetParent(),
		Search: req.GetQuery(), Limit: int(req.GetLimit()), Cursor: req.GetCursor(),
	})
	if err != nil {
		return nil, s.apiError(ctx, "list options", err)
	}
	response := &connectorv1.ListOptionsResponse{NextCursor: next}
	for _, option := range options {
		response.Options = append(response.Options, &connectorv1.Option{Value: option.Value, Label: option.Label})
	}
	return response, nil
}
