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

// GetAbout is not implemented yet.
func (s *Server) GetAbout(ctx context.Context, _ GetAboutRequestObject) (GetAboutResponseObject, error) {
	return nil, notImplemented()
}

// Register is not implemented yet.
func (s *Server) Register(ctx context.Context, _ RegisterRequestObject) (RegisterResponseObject, error) {
	return nil, notImplemented()
}

// ConfirmEmail is not implemented yet.
func (s *Server) ConfirmEmail(ctx context.Context, _ ConfirmEmailRequestObject) (ConfirmEmailResponseObject, error) {
	return nil, notImplemented()
}

// Login is not implemented yet.
func (s *Server) Login(ctx context.Context, _ LoginRequestObject) (LoginResponseObject, error) {
	return nil, notImplemented()
}

// Logout is not implemented yet.
func (s *Server) Logout(ctx context.Context, _ LogoutRequestObject) (LogoutResponseObject, error) {
	return nil, notImplemented()
}

// GetMe is not implemented yet.
func (s *Server) GetMe(ctx context.Context, _ GetMeRequestObject) (GetMeResponseObject, error) {
	return nil, notImplemented()
}

// ListConnections is not implemented yet.
func (s *Server) ListConnections(ctx context.Context, _ ListConnectionsRequestObject) (ListConnectionsResponseObject, error) {
	return nil, notImplemented()
}

// StartConnection is not implemented yet.
func (s *Server) StartConnection(ctx context.Context, _ StartConnectionRequestObject) (StartConnectionResponseObject, error) {
	return nil, notImplemented()
}

// DeleteConnection is not implemented yet.
func (s *Server) DeleteConnection(ctx context.Context, _ DeleteConnectionRequestObject) (DeleteConnectionResponseObject, error) {
	return nil, notImplemented()
}

// OauthCallback is not implemented yet.
func (s *Server) OauthCallback(ctx context.Context, _ OauthCallbackRequestObject) (OauthCallbackResponseObject, error) {
	return nil, notImplemented()
}

// ListWorkflows is not implemented yet.
func (s *Server) ListWorkflows(ctx context.Context, _ ListWorkflowsRequestObject) (ListWorkflowsResponseObject, error) {
	return nil, notImplemented()
}

// CreateWorkflow is not implemented yet.
func (s *Server) CreateWorkflow(ctx context.Context, _ CreateWorkflowRequestObject) (CreateWorkflowResponseObject, error) {
	return nil, notImplemented()
}

// GetWorkflow is not implemented yet.
func (s *Server) GetWorkflow(ctx context.Context, _ GetWorkflowRequestObject) (GetWorkflowResponseObject, error) {
	return nil, notImplemented()
}

// UpdateWorkflow is not implemented yet.
func (s *Server) UpdateWorkflow(ctx context.Context, _ UpdateWorkflowRequestObject) (UpdateWorkflowResponseObject, error) {
	return nil, notImplemented()
}

// SetWorkflowEnabled is not implemented yet.
func (s *Server) SetWorkflowEnabled(ctx context.Context, _ SetWorkflowEnabledRequestObject) (SetWorkflowEnabledResponseObject, error) {
	return nil, notImplemented()
}

// DeleteWorkflow is not implemented yet.
func (s *Server) DeleteWorkflow(ctx context.Context, _ DeleteWorkflowRequestObject) (DeleteWorkflowResponseObject, error) {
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
