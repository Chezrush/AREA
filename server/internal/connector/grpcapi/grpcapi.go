// Package grpcapi serves ConnectorService.
package grpcapi

import (
	"context"
	"log/slog"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
)

// Server implements ConnectorService. Webhooks are not implemented yet.
type Server struct {
	connectorv1.UnimplementedConnectorServiceServer
	catalog     *connectorv1.GetCatalogResponse
	connections Connections
	runner      Runner
	logger      *slog.Logger
}

// AnonymousMethods are the methods that a caller reaches without the token of
// gateway, which names a user. The catalogue is the same for everyone. The browser
// of the mobile app has no session when it reaches the redirect URI: ReturnToApp
// only acts on the state it brings. The others run in the background, where no
// request of a user gave a token (see the contract of ConnectorService).
func AnonymousMethods() []string {
	return []string{
		connectorv1.ConnectorService_GetCatalog_FullMethodName,
		connectorv1.ConnectorService_ReturnToApp_FullMethodName,
		connectorv1.ConnectorService_Poll_FullMethodName,
		connectorv1.ConnectorService_Execute_FullMethodName,
		connectorv1.ConnectorService_CheckConnections_FullMethodName,
		connectorv1.ConnectorService_IngestWebhook_FullMethodName,
		connectorv1.ConnectorService_Subscribe_FullMethodName,
		connectorv1.ConnectorService_Unsubscribe_FullMethodName,
	}
}

// New returns a server that answers GetCatalog with catalog, built once at
// start-up and never changed afterwards.
func New(catalog *connectorv1.GetCatalogResponse, connections Connections, runner Runner, logger *slog.Logger) *Server {
	return &Server{catalog: catalog, connections: connections, runner: runner, logger: logger}
}

// GetCatalog implements ConnectorService.
func (s *Server) GetCatalog(context.Context, *connectorv1.GetCatalogRequest) (*connectorv1.GetCatalogResponse, error) {
	return s.catalog, nil
}
