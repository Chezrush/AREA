// Package grpcapi serves area.workflow.v1.WorkflowService.
package grpcapi

import (
	"context"
	"log/slog"

	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

const errorDomain = "area.workflow"

// Validator checks a graph and returns the rules it breaks.
type Validator interface {
	Validate(ctx context.Context, graph *workflowv1.Graph) ([]*workflowv1.Violation, error)
}

// Server implements WorkflowService. Only Validate is implemented yet.
type Server struct {
	workflowv1.UnimplementedWorkflowServiceServer
	validator Validator
	logger    *slog.Logger
}

// New returns the workflow gRPC server.
func New(validator Validator, logger *slog.Logger) *Server {
	return &Server{validator: validator, logger: logger}
}

// Validate implements WorkflowService: an invalid graph is a successful call
// that returns its violations, and nothing is stored.
func (s *Server) Validate(ctx context.Context, req *workflowv1.ValidateRequest) (*workflowv1.ValidateResponse, error) {
	if req.GetGraph() == nil {
		return nil, apperr.ToGRPC(errorDomain, apperr.New(apperr.RequestInvalid, "A graph is required."))
	}
	violations, err := s.validator.Validate(ctx, req.GetGraph())
	if err != nil {
		// An internal error is also logged at the error level by the gRPC server.
		s.logger.WarnContext(ctx, "validation failed", slog.Any("error", err))
		return nil, apperr.ToGRPC(errorDomain, err)
	}
	return &workflowv1.ValidateResponse{Violations: violations}, nil
}
