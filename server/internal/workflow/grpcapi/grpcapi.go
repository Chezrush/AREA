// Package grpcapi serves area.workflow.v1.WorkflowService.
package grpcapi

import (
	"context"
	"errors"
	"log/slog"
	"uuid"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/authtoken"
	"github.com/Chezrush/AREA/server/internal/workflow/app"
)

const errorDomain = "area.workflow"

// Validator checks a graph and returns the rules it breaks.
type Validator interface {
	Validate(ctx context.Context, graph *workflowv1.Graph) ([]*workflowv1.Violation, error)
}

// Server implements WorkflowService.
type Server struct {
	workflowv1.UnimplementedWorkflowServiceServer
	workflows *app.Service
	validator Validator
	logger    *slog.Logger
}

// New returns the workflow gRPC server.
func New(workflows *app.Service, validator Validator, logger *slog.Logger) *Server {
	return &Server{workflows: workflows, validator: validator, logger: logger}
}

// Create implements WorkflowService.
func (s *Server) Create(ctx context.Context, req *workflowv1.CreateRequest) (*workflowv1.CreateResponse, error) {
	user, err := caller(ctx)
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	if req.GetGraph() == nil {
		return nil, s.fail(ctx, noGraph())
	}
	w, err := s.workflows.Create(ctx, user, app.Draft{
		Name: req.GetName(), Description: req.GetDescription(), Graph: req.GetGraph(),
		// A new workflow runs without a second request, unless told otherwise.
		Enabled: req.Enabled == nil || req.GetEnabled(),
	}, req.GetIdempotencyKey())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	return &workflowv1.CreateResponse{Workflow: s.workflow(ctx, w)}, nil
}

// Duplicate implements WorkflowService.
func (s *Server) Duplicate(ctx context.Context, req *workflowv1.DuplicateRequest) (*workflowv1.DuplicateResponse, error) {
	user, id, err := callerAndWorkflow(ctx, req.GetWorkflowId())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	w, err := s.workflows.Duplicate(ctx, user, id, req.GetIdempotencyKey())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	return &workflowv1.DuplicateResponse{Workflow: s.workflow(ctx, w)}, nil
}

// Update implements WorkflowService.
func (s *Server) Update(ctx context.Context, req *workflowv1.UpdateRequest) (*workflowv1.UpdateResponse, error) {
	user, id, err := callerAndWorkflow(ctx, req.GetWorkflowId())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	if req.GetGraph() == nil {
		return nil, s.fail(ctx, noGraph())
	}
	w, err := s.workflows.Update(ctx, user, id, app.Change{Name: &req.Name, Description: req.Description, Enabled: req.Enabled}, req.GetGraph())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	return &workflowv1.UpdateResponse{Workflow: s.workflow(ctx, w)}, nil
}

// Get implements WorkflowService.
func (s *Server) Get(ctx context.Context, req *workflowv1.GetRequest) (*workflowv1.GetResponse, error) {
	user, id, err := callerAndWorkflow(ctx, req.GetWorkflowId())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	w, err := s.workflows.Get(ctx, user, id)
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	return &workflowv1.GetResponse{Workflow: s.workflow(ctx, w)}, nil
}

// GetVersion implements WorkflowService. It is anonymous: engine reads versions
// outside any request of a user, and names the owner itself.
func (s *Server) GetVersion(ctx context.Context, req *workflowv1.GetVersionRequest) (*workflowv1.GetVersionResponse, error) {
	user, err := parseID("user_id", req.GetUserId())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	id, err := parseID("version_id", req.GetVersionId())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	v, err := s.workflows.Version(ctx, user, id)
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	return &workflowv1.GetVersionResponse{Version: versionProto(v)}, nil
}

// List implements WorkflowService.
func (s *Server) List(ctx context.Context, req *workflowv1.ListRequest) (*workflowv1.ListResponse, error) {
	user, err := caller(ctx)
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	list, next, err := s.workflows.List(ctx, user, int(req.GetLimit()), req.GetCursor())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	response := &workflowv1.ListResponse{NextCursor: next}
	for _, w := range list {
		response.Workflows = append(response.Workflows, workflowProto(w))
	}
	return response, nil
}

// Patch implements WorkflowService.
func (s *Server) Patch(ctx context.Context, req *workflowv1.PatchRequest) (*workflowv1.PatchResponse, error) {
	user, id, err := callerAndWorkflow(ctx, req.GetWorkflowId())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	w, err := s.workflows.Patch(ctx, user, id, app.Change{Name: req.Name, Description: req.Description, Enabled: req.Enabled})
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	return &workflowv1.PatchResponse{Workflow: s.workflow(ctx, w)}, nil
}

// SetEnabled implements WorkflowService.
func (s *Server) SetEnabled(ctx context.Context, req *workflowv1.SetEnabledRequest) (*workflowv1.SetEnabledResponse, error) {
	user, id, err := callerAndWorkflow(ctx, req.GetWorkflowId())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	w, err := s.workflows.SetEnabled(ctx, user, id, req.GetEnabled())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	return &workflowv1.SetEnabledResponse{Workflow: s.workflow(ctx, w)}, nil
}

// Delete implements WorkflowService.
func (s *Server) Delete(ctx context.Context, req *workflowv1.DeleteRequest) (*workflowv1.DeleteResponse, error) {
	user, id, err := callerAndWorkflow(ctx, req.GetWorkflowId())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	if err := s.workflows.Delete(ctx, user, id); err != nil {
		return nil, s.fail(ctx, err)
	}
	return &workflowv1.DeleteResponse{}, nil
}

// Validate implements WorkflowService: an invalid graph is a successful call
// that returns its violations, and nothing is stored.
func (s *Server) Validate(ctx context.Context, req *workflowv1.ValidateRequest) (*workflowv1.ValidateResponse, error) {
	if req.GetGraph() == nil {
		return nil, s.fail(ctx, noGraph())
	}
	violations, err := s.validator.Validate(ctx, req.GetGraph())
	if err != nil {
		return nil, s.fail(ctx, err)
	}
	return &workflowv1.ValidateResponse{Violations: violations}, nil
}

// fail is the gRPC error answered for err, with its cause in the logs.
func (s *Server) fail(ctx context.Context, err error) error {
	if invalid, ok := errors.AsType[*app.InvalidGraphError](err); ok {
		return refusal(apperr.Invalid(), invalid.Violations)
	}
	if missing, ok := errors.AsType[*app.NotConnectedError](err); ok {
		return refusal(apperr.New(apperr.WorkflowServiceNotConnected, "Connect the services of the workflow to enable it."), missing.Violations)
	}
	e := apperr.From(err)
	if code := e.Code.GRPC(); code == codes.Internal || code == codes.Unavailable {
		s.logger.WarnContext(ctx, "request failed", slog.Any("error", e))
	}
	return apperr.ToGRPC(errorDomain, e)
}

// refusal is e with the violations, carried twice: as invalid fields, and with
// the node of each in a GraphViolations detail.
func refusal(e *apperr.Error, violations []*workflowv1.Violation) error {
	for _, v := range violations {
		e.Fields = append(e.Fields, apperr.Field{Pointer: v.GetField(), Code: apperr.Code(v.GetCode()), Message: v.GetMessage()})
	}
	st := status.Convert(apperr.ToGRPC(errorDomain, e))
	if detailed, err := st.WithDetails(&workflowv1.GraphViolations{Violations: violations}); err == nil {
		st = detailed
	}
	return st.Err()
}

// caller is the user of the gateway token, never a field of the request.
func caller(ctx context.Context) (uuid.UUID, error) {
	given, _ := authtoken.User(ctx)
	user, err := uuid.Parse(given)
	if err != nil {
		return uuid.UUID{}, apperr.New(apperr.AuthUnauthenticated, "The call names no user.")
	}
	return user, nil
}

func callerAndWorkflow(ctx context.Context, workflowID string) (user, id uuid.UUID, err error) {
	if user, err = caller(ctx); err != nil {
		return user, id, err
	}
	id, err = parseID("workflow_id", workflowID)
	return user, id, err
}

func parseID(field, value string) (uuid.UUID, error) {
	id, err := uuid.Parse(value)
	if err != nil {
		return uuid.UUID{}, apperr.New(apperr.RequestInvalid, field+" is not a UUID.")
	}
	return id, nil
}

func noGraph() error { return apperr.New(apperr.RequestInvalid, "A graph is required.") }

// workflow is w with its blockers. They are left out when connector cannot tell:
// what was read or saved is worth an answer.
func (s *Server) workflow(ctx context.Context, w app.Workflow) *workflowv1.Workflow {
	message := workflowProto(w)
	blockers, err := s.workflows.Blockers(ctx, w)
	if err != nil {
		s.logger.WarnContext(ctx, "blockers left out", slog.Any("error", err))
		return message
	}
	message.Blockers = &workflowv1.Blockers{Items: blockers}
	return message
}

func workflowProto(w app.Workflow) *workflowv1.Workflow {
	return &workflowv1.Workflow{
		Id: w.ID.String(), Name: w.Name, Description: w.Description, Enabled: w.Enabled, Version: w.Version, VersionId: w.VersionID.String(),
		Graph: w.Graph, CreatedAt: timestamppb.New(w.CreatedAt), UpdatedAt: timestamppb.New(w.UpdatedAt),
	}
}
