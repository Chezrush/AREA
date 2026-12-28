package grpcapi

import (
	"context"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"uuid"

	"google.golang.org/genproto/googleapis/rpc/errdetails"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/protoadapt"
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
	List(ctx context.Context, userID uuid.UUID, providerID string, limit int, cursor string) ([]app.Connection, string, error)
	Get(ctx context.Context, userID uuid.UUID, connectionID string) (app.Connection, error)
	Check(ctx context.Context, userID uuid.UUID, providerIDs []string) ([]app.Status, error)
	Disconnect(ctx context.Context, userID uuid.UUID, connectionID string) error
	Start(ctx context.Context, userID uuid.UUID, providerID string, back app.Return) (string, error)
	ReturnToApp(ctx context.Context, state, code, providerError string) (string, error)
	Finish(ctx context.Context, userID uuid.UUID, ticket string) (string, error)
	Complete(ctx context.Context, userID uuid.UUID, state, code, providerError string) (string, error)
}

// ListConnections implements ConnectorService.
func (s *Server) ListConnections(ctx context.Context, req *connectorv1.ListConnectionsRequest) (*connectorv1.ListConnectionsResponse, error) {
	userID, err := user(ctx)
	if err != nil {
		return nil, s.apiError(ctx, "list connections", err)
	}
	connections, next, err := s.connections.List(ctx, userID, req.GetProviderId(), int(req.GetLimit()), req.GetCursor())
	if err != nil {
		return nil, s.apiError(ctx, "list connections", err)
	}
	response := &connectorv1.ListConnectionsResponse{NextCursor: next}
	for _, c := range connections {
		response.Connections = append(response.Connections, s.connectionProto(c))
	}
	return response, nil
}

// GetConnection implements ConnectorService.
func (s *Server) GetConnection(ctx context.Context, req *connectorv1.GetConnectionRequest) (*connectorv1.GetConnectionResponse, error) {
	userID, err := user(ctx)
	if err != nil {
		return nil, s.apiError(ctx, "get connection", err)
	}
	connection, err := s.connections.Get(ctx, userID, req.GetConnectionId())
	if err != nil {
		return nil, s.apiError(ctx, "get connection", err)
	}
	return &connectorv1.GetConnectionResponse{Connection: s.connectionProto(connection)}, nil
}

// DeleteConnection implements ConnectorService.
func (s *Server) DeleteConnection(ctx context.Context, req *connectorv1.DeleteConnectionRequest) (*connectorv1.DeleteConnectionResponse, error) {
	userID, err := user(ctx)
	if err != nil {
		return nil, s.apiError(ctx, "delete connection", err)
	}
	if err := s.connections.Disconnect(ctx, userID, req.GetConnectionId()); err != nil {
		return nil, s.apiError(ctx, "delete connection", err)
	}
	return &connectorv1.DeleteConnectionResponse{}, nil
}

func (s *Server) connectionProto(c app.Connection) *connectorv1.Connection {
	connection := &connectorv1.Connection{
		Id:              c.ID.String(),
		ProviderId:      c.ProviderID,
		Status:          connectorv1.ConnectionStatus_CONNECTION_STATUS_CONNECTED,
		StatusChangedAt: timestamppb.New(c.StatusChangedAt),
		AccountLabel:    c.AccountLabel,
		CreatedAt:       timestamppb.New(c.CreatedAt),
		Permissions:     s.granted(c),
	}
	if c.Status == app.StatusNeedsReauth {
		connection.Status = connectorv1.ConnectionStatus_CONNECTION_STATUS_NEEDS_REAUTH
		connection.StatusReason = reasons[c.StatusReason]
	}
	return connection
}

var reasons = map[app.Reason]connectorv1.ConnectionStatusReason{
	app.ReasonRevoked: connectorv1.ConnectionStatusReason_CONNECTION_STATUS_REASON_REVOKED,
	app.ReasonExpired: connectorv1.ConnectionStatusReason_CONNECTION_STATUS_REASON_EXPIRED,
}

// granted puts the scopes of a connection into the words of the catalogue. A
// scope that no manifest asks for any more has none.
func (s *Server) granted(c app.Connection) []*connectorv1.Permission {
	var permissions []*connectorv1.Permission
	for _, provider := range s.catalog.GetProviders() {
		if provider.GetId() != c.ProviderID {
			continue
		}
		for _, permission := range provider.GetPermissions() {
			if slices.Contains(c.Scopes, permission.GetScope()) {
				permissions = append(permissions, permission)
			}
		}
	}
	return permissions
}

// StartConnection implements ConnectorService.
func (s *Server) StartConnection(ctx context.Context, req *connectorv1.StartConnectionRequest) (*connectorv1.StartConnectionResponse, error) {
	userID, err := user(ctx)
	if err != nil {
		return nil, s.apiError(ctx, "start connection", err)
	}
	url, err := s.connections.Start(ctx, userID, req.GetProviderId(), app.Return{
		ToApp: req.GetClient() == connectorv1.ClientKind_CLIENT_KIND_MOBILE, URL: req.GetReturnTo(),
	})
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

// ReturnToApp implements ConnectorService. It names no user: the browser of the
// app has no session.
func (s *Server) ReturnToApp(ctx context.Context, req *connectorv1.ReturnToAppRequest) (*connectorv1.ReturnToAppResponse, error) {
	link, err := s.connections.ReturnToApp(ctx, req.GetState(), req.GetCode(), req.GetError())
	if err != nil {
		return nil, s.apiError(ctx, "return to app", err)
	}
	return &connectorv1.ReturnToAppResponse{AppUrl: link}, nil
}

// FinishConnection implements ConnectorService.
func (s *Server) FinishConnection(ctx context.Context, req *connectorv1.FinishConnectionRequest) (*connectorv1.FinishConnectionResponse, error) {
	userID, err := user(ctx)
	if err != nil {
		return nil, s.apiError(ctx, "finish connection", err)
	}
	providerID, err := s.connections.Finish(ctx, userID, req.GetTicket())
	if err != nil {
		return nil, s.apiError(ctx, "finish connection", err)
	}
	return &connectorv1.FinishConnectionResponse{ProviderId: providerID}, nil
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
	if known == nil {
		return converted
	}
	var details []protoadapt.MessageV1
	if strings.HasPrefix(string(known.Code), "provider.") {
		httpStatus, reason := app.ProviderFailure(err)
		if httpStatus != 0 || reason != "" {
			details = append(details, &connectorv1.ProviderFailure{HttpStatus: int32(httpStatus), Reason: reason}) //nolint:gosec // G115: an HTTP status
		}
	}
	if known.Code == apperr.ProviderRateLimited {
		// The contract gives the delay with every rate limit; zero when the provider
		// named none.
		var limited catalog.RateLimitedError
		errors.As(err, &limited)
		details = append(details, &errdetails.RetryInfo{RetryDelay: durationpb.New(limited.RetryAfter)})
	}
	if len(details) == 0 {
		return converted
	}
	detailed, detailErr := status.Convert(converted).WithDetails(details...)
	if detailErr != nil {
		return converted
	}
	return detailed.Err()
}
