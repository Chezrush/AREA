// Package grpcapi serves ConnectorService.
package grpcapi

import (
	"context"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
)

// Server implements ConnectorService. The methods that reach a provider are not
// implemented yet.
type Server struct {
	connectorv1.UnimplementedConnectorServiceServer
	catalog *connectorv1.GetCatalogResponse
}

// New returns a server that answers GetCatalog with catalog, built once at
// start-up and never changed afterwards.
func New(catalog *connectorv1.GetCatalogResponse) *Server {
	return &Server{catalog: catalog}
}

// GetCatalog implements ConnectorService.
func (s *Server) GetCatalog(context.Context, *connectorv1.GetCatalogRequest) (*connectorv1.GetCatalogResponse, error) {
	return s.catalog, nil
}
