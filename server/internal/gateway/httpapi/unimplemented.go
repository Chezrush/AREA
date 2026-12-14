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
