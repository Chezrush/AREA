package grpcapi

import (
	"context"
	"errors"
	"log/slog"
	"uuid"

	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/durationpb"
	"google.golang.org/protobuf/types/known/timestamppb"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	"github.com/Chezrush/AREA/server/internal/connector/app"
	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/authtoken"
)

const errorDomain = "area.connector"

// Connections is the use cases of the delegated access served here.
type Connections interface {
	List(ctx context.Context, userID uuid.UUID, limit int, cursor string) ([]app.Connection, string, error)
	Start(ctx context.Context, userID uuid.UUID, providerID string) (string, error)
	Complete(ctx context.Context, userID uuid.UUID, state, code, providerError string) (string, error)
}

// ListConnections implements ConnectorService.
func (s *Server) ListConnections(ctx context.Context, req *connectorv1.ListConnectionsRequest) (*connectorv1.ListConnectionsResponse, error) {
	userID, err := user(ctx)
	if err != nil {
		return nil, s.apiError(ctx, "list connections", err)
	}
	connections, next, err := s.connections.List(ctx, userID, int(req.GetLimit()), req.GetCursor())
	if err != nil {
		return nil, s.apiError(ctx, "list connections", err)
	}
	response := &connectorv1.ListConnectionsResponse{NextCursor: next}
	for _, c := range connections {
		status := connectorv1.ConnectionStatus_CONNECTION_STATUS_CONNECTED
		if c.Status == app.StatusNeedsReauth {
			status = connectorv1.ConnectionStatus_CONNECTION_STATUS_NEEDS_REAUTH
		}
		response.Connections = append(response.Connections, &connectorv1.Connection{
			Id:           c.ID.String(),
			ProviderId:   c.ProviderID,
			Status:       status,
			AccountLabel: c.AccountLabel,
			CreatedAt:    timestamppb.New(c.CreatedAt),
		})
	}
	return response, nil
}

// StartConnection implements ConnectorService.
func (s *Server) StartConnection(ctx context.Context, req *connectorv1.StartConnectionRequest) (*connectorv1.StartConnectionResponse, error) {
	userID, err := user(ctx)
	if err != nil {
		return nil, s.apiError(ctx, "start connection", err)
	}
	url, err := s.connections.Start(ctx, userID, req.GetProviderId())
	if err != nil {
		return nil, s.apiError(ctx, "start connection", err)
	}
	return &connectorv1.StartConnectionResponse{AuthorizationUrl: url}, nil
}

// CompleteConnection implements ConnectorService.
func (s *Server) CompleteConnection(ctx context.Context, req *connectorv1.CompleteConnectionRequest) (*connectorv1.CompleteConnectionResponse, error) {
	userID, err := user(ctx)
	if err != nil {
		return nil, s.apiError(ctx, "complete connection", err)
	}
	providerID, err := s.connections.Complete(ctx, userID, req.GetState(), req.GetCode(), req.GetError())
	if err != nil {
		return nil, s.apiError(ctx, "complete connection", err)
	}
	return &connectorv1.CompleteConnectionResponse{ProviderId: providerID}, nil
}

// user is the user of the verified gateway token.
func user(ctx context.Context) (uuid.UUID, error) {
	named, _ := authtoken.User(ctx)
	id, err := uuid.Parse(named)
	if err != nil {
		return uuid.UUID{}, apperr.New(apperr.AuthUnauthenticated, "The call names no user.")
	}
	return id, nil
}

// apiError maps err to the gRPC error of this service. An unexpected error is
// logged here, since its cause does not leave the service.
func (s *Server) apiError(ctx context.Context, operation string, err error) error {
	var known *apperr.Error
	if !errors.As(err, &known) {
		s.logger.ErrorContext(ctx, "call failed", slog.String("operation", operation), slog.Any("error", err))
	}
	converted := apperr.ToGRPC(errorDomain, err)
	if known == nil || known.Code != apperr.ProviderRateLimited {
		return converted
	}
	// The contract gives the delay with every rate limit; zero when the provider
	// named none.
	var limited catalog.RateLimitedError
	errors.As(err, &limited)
	detailed, detailErr := status.Convert(converted).WithDetails(&errdetails.RetryInfo{RetryDelay: durationpb.New(limited.RetryAfter)})
	if detailErr != nil {
		return converted
	}
	return detailed.Err()
}
