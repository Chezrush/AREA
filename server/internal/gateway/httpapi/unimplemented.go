package httpapi

import (
	"context"

	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// notImplemented answers the operations of the contract that have no
// implementation yet. Each method below is replaced by the real one when its
// service is built.
func notImplemented() error {
	return apperr.New(apperr.ServerNotImplemented, "")
}

// DeleteConnection is not implemented yet.
func (s *Server) DeleteConnection(ctx context.Context, _ DeleteConnectionRequestObject) (DeleteConnectionResponseObject, error) {
	return nil, notImplemented()
}

// ListRuns is not implemented yet.
func (s *Server) ListRuns(ctx context.Context, _ ListRunsRequestObject) (ListRunsResponseObject, error) {
	return nil, notImplemented()
}

// GetRun is not implemented yet.
func (s *Server) GetRun(ctx context.Context, _ GetRunRequestObject) (GetRunResponseObject, error) {
	return nil, notImplemented()
}
