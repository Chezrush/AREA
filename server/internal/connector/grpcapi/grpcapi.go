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

// New returns a server that answers GetCatalog with catalog, built once at
// start-up and never changed afterwards.
func New(catalog *connectorv1.GetCatalogResponse, connections Connections, runner Runner, logger *slog.Logger) *Server {
	return &Server{catalog: catalog, connections: connections, runner: runner, logger: logger}
}

// GetCatalog implements ConnectorService.
func (s *Server) GetCatalog(context.Context, *connectorv1.GetCatalogRequest) (*connectorv1.GetCatalogResponse, error) {
	return s.catalog, nil
}
