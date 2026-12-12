package httpapi

import (
	"context"
	"net/http"
)

// errorResponse has the underlying type of every generated "default" response, so one value
// converts to any of them.
type errorResponse struct {
	Body       Problem
	Headers    ErrorResponseHeaders
	StatusCode int
}

// notImplemented answers the operations of the contract that have no implementation yet. Each
// method below is replaced by the real one when its service is built.
func notImplemented(ctx context.Context) errorResponse {
	return errorResponse{
		Body:       newProblem(ctx, http.StatusNotImplemented, ""),
		StatusCode: http.StatusNotImplemented,
	}
}

// GetAbout is not implemented yet.
func (s *Server) GetAbout(ctx context.Context, _ GetAboutRequestObject) (GetAboutResponseObject, error) {
	return GetAboutdefaultApplicationProblemPlusJSONResponse(notImplemented(ctx)), nil
}

// Register is not implemented yet.
func (s *Server) Register(ctx context.Context, _ RegisterRequestObject) (RegisterResponseObject, error) {
	return RegisterdefaultApplicationProblemPlusJSONResponse(notImplemented(ctx)), nil
}

// ConfirmEmail is not implemented yet.
func (s *Server) ConfirmEmail(ctx context.Context, _ ConfirmEmailRequestObject) (ConfirmEmailResponseObject, error) {
	return ConfirmEmaildefaultApplicationProblemPlusJSONResponse(notImplemented(ctx)), nil
}

// Login is not implemented yet.
func (s *Server) Login(ctx context.Context, _ LoginRequestObject) (LoginResponseObject, error) {
	return LogindefaultApplicationProblemPlusJSONResponse(notImplemented(ctx)), nil
}

// Logout is not implemented yet.
func (s *Server) Logout(ctx context.Context, _ LogoutRequestObject) (LogoutResponseObject, error) {
	return LogoutdefaultApplicationProblemPlusJSONResponse(notImplemented(ctx)), nil
}

// GetMe is not implemented yet.
func (s *Server) GetMe(ctx context.Context, _ GetMeRequestObject) (GetMeResponseObject, error) {
	return GetMedefaultApplicationProblemPlusJSONResponse(notImplemented(ctx)), nil
}

// ListConnections is not implemented yet.
func (s *Server) ListConnections(ctx context.Context, _ ListConnectionsRequestObject) (ListConnectionsResponseObject, error) {
	return ListConnectionsdefaultApplicationProblemPlusJSONResponse(notImplemented(ctx)), nil
}

// StartConnection is not implemented yet.
func (s *Server) StartConnection(ctx context.Context, _ StartConnectionRequestObject) (StartConnectionResponseObject, error) {
	return StartConnectiondefaultApplicationProblemPlusJSONResponse(notImplemented(ctx)), nil
}

// DeleteConnection is not implemented yet.
func (s *Server) DeleteConnection(ctx context.Context, _ DeleteConnectionRequestObject) (DeleteConnectionResponseObject, error) {
	return DeleteConnectiondefaultApplicationProblemPlusJSONResponse(notImplemented(ctx)), nil
}

// OauthCallback is not implemented yet.
func (s *Server) OauthCallback(ctx context.Context, _ OauthCallbackRequestObject) (OauthCallbackResponseObject, error) {
	return OauthCallbackdefaultApplicationProblemPlusJSONResponse(notImplemented(ctx)), nil
}

// ListWorkflows is not implemented yet.
func (s *Server) ListWorkflows(ctx context.Context, _ ListWorkflowsRequestObject) (ListWorkflowsResponseObject, error) {
	return ListWorkflowsdefaultApplicationProblemPlusJSONResponse(notImplemented(ctx)), nil
}

// CreateWorkflow is not implemented yet.
func (s *Server) CreateWorkflow(ctx context.Context, _ CreateWorkflowRequestObject) (CreateWorkflowResponseObject, error) {
	return CreateWorkflowdefaultApplicationProblemPlusJSONResponse(notImplemented(ctx)), nil
}

// GetWorkflow is not implemented yet.
func (s *Server) GetWorkflow(ctx context.Context, _ GetWorkflowRequestObject) (GetWorkflowResponseObject, error) {
	return GetWorkflowdefaultApplicationProblemPlusJSONResponse(notImplemented(ctx)), nil
}

// UpdateWorkflow is not implemented yet.
func (s *Server) UpdateWorkflow(ctx context.Context, _ UpdateWorkflowRequestObject) (UpdateWorkflowResponseObject, error) {
	return UpdateWorkflowdefaultApplicationProblemPlusJSONResponse(notImplemented(ctx)), nil
}

// SetWorkflowEnabled is not implemented yet.
func (s *Server) SetWorkflowEnabled(ctx context.Context, _ SetWorkflowEnabledRequestObject) (SetWorkflowEnabledResponseObject, error) {
	return SetWorkflowEnableddefaultApplicationProblemPlusJSONResponse(notImplemented(ctx)), nil
}

// DeleteWorkflow is not implemented yet.
func (s *Server) DeleteWorkflow(ctx context.Context, _ DeleteWorkflowRequestObject) (DeleteWorkflowResponseObject, error) {
	return DeleteWorkflowdefaultApplicationProblemPlusJSONResponse(notImplemented(ctx)), nil
}

// ListRuns is not implemented yet.
func (s *Server) ListRuns(ctx context.Context, _ ListRunsRequestObject) (ListRunsResponseObject, error) {
	return ListRunsdefaultApplicationProblemPlusJSONResponse(notImplemented(ctx)), nil
}

// GetRun is not implemented yet.
func (s *Server) GetRun(ctx context.Context, _ GetRunRequestObject) (GetRunResponseObject, error) {
	return GetRundefaultApplicationProblemPlusJSONResponse(notImplemented(ctx)), nil
}
