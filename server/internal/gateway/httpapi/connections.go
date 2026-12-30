package httpapi

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"time"
	"unicode/utf8"
	"uuid"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/authtoken"
	"github.com/Chezrush/AREA/server/internal/platform/requestid"
)

// OAuthSettings is what the gateway needs for the authorization flow of services.
type OAuthSettings struct {
	// ServicesPage is the web page that the callback sends the browser back to:
	// a path or an absolute URL.
	ServicesPage string
	// Timeout bounds the whole callback: the session check and the end of the
	// flow, which calls the provider.
	Timeout time.Duration
	Logger  *slog.Logger
}

// ListConnections implements GET /v1/connections.
func (s *Server) ListConnections(ctx context.Context, request ListConnectionsRequestObject) (ListConnectionsResponseObject, error) {
	ctx, cancel := context.WithTimeout(ctx, s.connectorTimeout)
	defer cancel()
	ask := &connectorv1.ListConnectionsRequest{}
	if limit := request.Params.Limit; limit != nil {
		ask.Limit = int32(*limit) //nolint:gosec // G115: the contract bounds it to 100
	}
	if cursor := request.Params.Cursor; cursor != nil {
		if !utf8.ValidString(*cursor) {
			return nil, apperr.New(apperr.RequestInvalid, "The cursor is unreadable.")
		}
		ask.Cursor = *cursor
	}
	if serviceID := request.Params.ServiceId; serviceID != nil {
		ask.ProviderId = *serviceID
	}
	res, err := s.connector.ListConnections(ctx, ask)
	if err != nil {
		return nil, err
	}
	page := ConnectionPage{Items: []Connection{}}
	for _, connection := range res.GetConnections() {
		item, err := connectionBody(connection)
		if err != nil {
			return nil, err
		}
		page.Items = append(page.Items, item)
	}
	page.Items = s.withDependents(ctx, page.Items)
	if next := res.GetNextCursor(); next != "" {
		page.NextCursor = &next
	}
	id := requestid.FromContext(ctx)
	return ListConnections200JSONResponse{Body: page, Headers: ListConnections200ResponseHeaders{XRequestID: &id}}, nil
}

// GetConnection implements GET /v1/connections/{connectionId}.
func (s *Server) GetConnection(ctx context.Context, request GetConnectionRequestObject) (GetConnectionResponseObject, error) {
	ctx, cancel := context.WithTimeout(ctx, s.connectorTimeout)
	defer cancel()
	res, err := s.connector.GetConnection(ctx, &connectorv1.GetConnectionRequest{ConnectionId: uuid.UUID(request.ConnectionId).String()})
	if err != nil {
		return nil, err
	}
	body, err := connectionBody(res.GetConnection())
	if err != nil {
		return nil, err
	}
	body = s.withDependents(ctx, []Connection{body})[0]
	id := requestid.FromContext(ctx)
	return GetConnection200JSONResponse{Body: body, Headers: GetConnection200ResponseHeaders{XRequestID: &id}}, nil
}

// dependentsTimeout bounds the wait for an optional part of the answer: the
// connections must not become as slow as a workflow service in trouble.
const dependentsTimeout = time.Second

// DeleteConnection implements DELETE /v1/connections/{connectionId}. The
// workflows are paused first: if that fails nothing is deleted, and the same
// request can be sent again. In the other order, it would then find no connection
// and leave them enabled.
func (s *Server) DeleteConnection(ctx context.Context, request DeleteConnectionRequestObject) (DeleteConnectionResponseObject, error) {
	connectionID := uuid.UUID(request.ConnectionId).String()
	connection, err := s.readConnection(ctx, connectionID)
	if err != nil {
		return nil, err
	}
	if err := s.pauseDependents(ctx, connection.GetProviderId()); err != nil {
		return nil, err
	}
	deleting, cancel := context.WithTimeout(ctx, s.connectorTimeout)
	defer cancel()
	if _, err := s.connector.DeleteConnection(deleting, &connectorv1.DeleteConnectionRequest{ConnectionId: connectionID}); err != nil {
		return nil, err
	}
	id := requestid.FromContext(ctx)
	return DeleteConnection204Response{Headers: DeleteConnection204ResponseHeaders{XRequestID: &id}}, nil
}

func (s *Server) readConnection(ctx context.Context, connectionID string) (*connectorv1.Connection, error) {
	ctx, cancel := context.WithTimeout(ctx, s.connectorTimeout)
	defer cancel()
	res, err := s.connector.GetConnection(ctx, &connectorv1.GetConnectionRequest{ConnectionId: connectionID})
	return res.GetConnection(), err
}

func (s *Server) pauseDependents(ctx context.Context, providerID string) error {
	ctx, cancel := context.WithTimeout(ctx, s.workflowTimeout)
	defer cancel()
	_, err := s.workflows.PauseDependents(ctx, &workflowv1.PauseDependentsRequest{ProviderId: providerID})
	return err
}

// withDependents gives each connection the workflows that use it. The connections
// are still worth showing when workflow does not answer: the fields are then
// left out.
func (s *Server) withDependents(ctx context.Context, connections []Connection) []Connection {
	if len(connections) == 0 {
		return connections
	}
	ask := &workflowv1.ListDependentsRequest{}
	for _, c := range connections {
		ask.ProviderIds = append(ask.ProviderIds, c.ServiceId)
	}
	asking, cancel := context.WithTimeout(ctx, dependentsTimeout)
	defer cancel()
	res, err := s.workflows.ListDependents(asking, ask)
	if err != nil {
		s.oauth.Logger.WarnContext(ctx, "reading the dependents of the connections failed", slog.Any("error", err))
		return connections
	}
	found := map[string]*workflowv1.ProviderDependents{}
	for _, provider := range res.GetProviders() {
		found[provider.GetProviderId()] = provider
	}
	completed := make([]Connection, 0, len(connections))
	for _, c := range connections {
		provider := found[c.ServiceId]
		count, dependents := int(provider.GetTotal()), []Dependent{}
		for _, w := range provider.GetWorkflows() {
			id, err := uuid.Parse(w.GetWorkflowId())
			if err != nil {
				s.oauth.Logger.ErrorContext(ctx, "workflow sent an unreadable identifier", slog.Any("error", err))
				continue
			}
			dependents = append(dependents, Dependent{WorkflowId: [16]byte(id), Name: w.GetName(), Enabled: w.GetEnabled()})
		}
		c.DependentCount, c.Dependents = &count, &dependents
		completed = append(completed, c)
	}
	return completed
}

var statusReasons = map[connectorv1.ConnectionStatusReason]ConnectionStatusReason{
	connectorv1.ConnectionStatusReason_CONNECTION_STATUS_REASON_REVOKED: ConnectionStatusReasonRevoked,
	connectorv1.ConnectionStatusReason_CONNECTION_STATUS_REASON_EXPIRED: ConnectionStatusReasonExpired,
}

func connectionBody(c *connectorv1.Connection) (Connection, error) {
	id, err := uuid.Parse(c.GetId())
	if err != nil {
		return Connection{}, fmt.Errorf("connector sent the connection id %q: %w", c.GetId(), err)
	}
	body := Connection{
		Id:        [16]byte(id),
		ServiceId: c.GetProviderId(),
		CreatedAt: c.GetCreatedAt().AsTime(),

		StatusChangedAt: optionalTime(c.GetStatusChangedAt()),
		Permissions:     permissionsBody(c.GetPermissions()),
	}
	if reason, known := statusReasons[c.GetStatusReason()]; known {
		body.StatusReason = &reason
	}

	switch c.GetStatus() {
	case connectorv1.ConnectionStatus_CONNECTION_STATUS_CONNECTED:
		body.Status = ConnectionStatusConnected
	case connectorv1.ConnectionStatus_CONNECTION_STATUS_NEEDS_REAUTH:
		body.Status = ConnectionStatusNeedsReauth
	default:
		return Connection{}, fmt.Errorf("connector sent connection %q without a status", c.GetId())
	}
	if label := c.GetAccountLabel(); label != "" {
		body.AccountLabel = &label
	}
	return body, nil
}

// StartConnection implements POST /v1/connections.
func (s *Server) StartConnection(ctx context.Context, request StartConnectionRequestObject) (StartConnectionResponseObject, error) {
	ctx, cancel := context.WithTimeout(ctx, s.connectorTimeout)
	defer cancel()
	ask := &connectorv1.StartConnectionRequest{ProviderId: request.Body.ServiceId}
	if client := request.Body.Client; client != nil && *client == StartConnectionJSONBodyClientMobile {
		ask.Client = connectorv1.ClientKind_CLIENT_KIND_MOBILE
	}
	if request.Body.ReturnTo != nil {
		ask.ReturnTo = *request.Body.ReturnTo
	}
	res, err := s.connector.StartConnection(ctx, ask)
	if err != nil {
		return nil, err
	}
	id := requestid.FromContext(ctx)
	response := StartConnection200JSONResponse{Headers: StartConnection200ResponseHeaders{XRequestID: &id}}
	response.Body.AuthorizationUrl = res.GetAuthorizationUrl()
	return response, nil
}

// OauthCallback implements GET /v1/oauth/callback. It is reached by a browser,
// so it sends it back to the client that started the flow whatever happens.
func (s *Server) OauthCallback(ctx context.Context, request OauthCallbackRequestObject) (OauthCallbackResponseObject, error) {
	id := requestid.FromContext(ctx)
	if link := s.returnToApp(ctx, request.Params); link != "" {
		return OauthCallback303Response{Headers: OauthCallback303ResponseHeaders{Location: link, XRequestID: &id}}, nil
	}
	providerID, err := s.completeConnection(ctx, request.Params)
	name, value := "connected", providerID
	if err != nil {
		name, value = "error", string(s.callbackCode(ctx, err))
	}
	page, err := url.Parse(s.oauth.ServicesPage)
	if err != nil {
		return nil, fmt.Errorf("services page: %w", err)
	}
	query := page.Query()
	query.Set(name, value)
	page.RawQuery = query.Encode()
	return OauthCallback303Response{Headers: OauthCallback303ResponseHeaders{Location: page.String(), XRequestID: &id}}, nil
}

// returnToApp is the link that opens the mobile app, or "" for a flow of the web
// client. When connector does not answer it is one too: its call fails as well,
// and the services page says so.
func (s *Server) returnToApp(ctx context.Context, params OauthCallbackParams) string {
	ctx, cancel := context.WithTimeout(ctx, s.connectorTimeout)
	defer cancel()
	ask := &connectorv1.ReturnToAppRequest{}
	if !readCallback(params, &ask.State, &ask.Code, &ask.Error) || ask.GetState() == "" {
		return ""
	}
	res, err := s.connector.ReturnToApp(ctx, ask)
	if err != nil {
		s.oauth.Logger.WarnContext(ctx, "cannot tell whether an authorization came from the app", slog.String("code", string(apperr.From(err).Code)))
		return ""
	}
	return res.GetAppUrl()
}

// readCallback copies the query of the redirect URI, and refuses text that gRPC
// cannot carry.
func readCallback(params OauthCallbackParams, state, code, providerError *string) bool {
	for _, field := range []struct {
		from *string
		to   *string
	}{{params.State, state}, {params.Code, code}, {params.Error, providerError}} {
		if field.from == nil {
			continue
		}
		if !utf8.ValidString(*field.from) {
			return false
		}
		*field.to = *field.from
	}
	return true
}

// FinishConnection implements POST /v1/oauth/finish, called by the mobile app.
func (s *Server) FinishConnection(ctx context.Context, request FinishConnectionRequestObject) (FinishConnectionResponseObject, error) {
	ctx, cancel := context.WithTimeout(ctx, s.oauth.Timeout)
	defer cancel()
	res, err := s.connector.FinishConnection(ctx, &connectorv1.FinishConnectionRequest{Ticket: request.Body.Ticket})
	if err != nil {
		return nil, err
	}
	id := requestid.FromContext(ctx)
	response := FinishConnection200JSONResponse{Headers: FinishConnection200ResponseHeaders{XRequestID: &id}}
	response.Body.ServiceId = res.GetProviderId()
	return response, nil
}

// completeConnection ends a flow for the user of the session cookie: the
// operation is public, so no middleware has checked it.
func (s *Server) completeConnection(ctx context.Context, params OauthCallbackParams) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, s.oauth.Timeout)
	defer cancel()
	live, err := s.session(ctx)
	if err != nil {
		return "", err
	}
	ask := &connectorv1.CompleteConnectionRequest{}
	if !readCallback(params, &ask.State, &ask.Code, &ask.Error) {
		return "", apperr.New(apperr.ConnectionInvalidState, "The answer is unreadable.")
	}
	res, err := s.connector.CompleteConnection(authtoken.WithUser(ctx, live.GetUser().GetId()), ask)
	if err != nil {
		return "", err
	}
	return res.GetProviderId(), nil
}

// callbackCode is the error code given to the web client: one of those that the
// contract lists for the callback.
func (s *Server) callbackCode(ctx context.Context, err error) apperr.Code {
	switch code := apperr.From(err).Code; code {
	case apperr.ConnectionConsentRefused, apperr.ConnectionInvalidState, apperr.ConnectionExchangeFailed:
		return code
	case apperr.AuthUnauthenticated:
		// A state belongs to a session: without one, it cannot be checked.
		return apperr.ConnectionInvalidState
	default:
		level := slog.LevelError
		if errors.Is(ctx.Err(), context.Canceled) {
			level = slog.LevelInfo
		}
		s.oauth.Logger.Log(ctx, level, "OAuth callback failed", slog.Any("error", err))
		return apperr.ConnectionExchangeFailed
	}
}
