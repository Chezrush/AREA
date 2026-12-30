package grpcapi

import (
	"context"
	"uuid"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	"github.com/Chezrush/AREA/server/internal/connector/app"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

var checkStatuses = map[app.Status]connectorv1.CheckStatus{
	app.StatusConnected:   connectorv1.CheckStatus_CHECK_STATUS_CONNECTED,
	app.StatusNeedsReauth: connectorv1.CheckStatus_CHECK_STATUS_NEEDS_REAUTH,
	app.StatusMissing:     connectorv1.CheckStatus_CHECK_STATUS_MISSING,
}

// CheckConnections implements ConnectorService. It is anonymous: workflow names
// the user itself.
func (s *Server) CheckConnections(ctx context.Context, req *connectorv1.CheckConnectionsRequest) (*connectorv1.CheckConnectionsResponse, error) {
	const operation = "check connections"
	userID, err := uuid.Parse(req.GetUserId())
	if err != nil {
		return nil, s.apiError(ctx, operation, apperr.New(apperr.RequestInvalid, "user_id is not a UUID."))
	}
	statuses, err := s.connections.Check(ctx, userID, req.GetProviderIds())
	if err != nil {
		return nil, s.apiError(ctx, operation, err)
	}
	response := &connectorv1.CheckConnectionsResponse{}
	for i, status := range statuses {
		response.Checks = append(response.Checks, &connectorv1.ConnectionCheck{ProviderId: req.GetProviderIds()[i], Status: checkStatuses[status]})
	}
	return response, nil
}
