package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/gateway/httpapi"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/authtoken"
)

var oauthSettings = httpapi.OAuthSettings{ServicesPage: "/services", Timeout: time.Second, Logger: slog.New(slog.DiscardHandler)}

// userOfLiveSession is the user that fakeIdentity gives a live session.
const userOfLiveSession = "0198c0de-0000-7000-8000-000000000000"

// fakeConnections records what the gateway asks connector about connections.
type fakeConnections struct {
	list     *connectorv1.ListConnectionsRequest
	get      *connectorv1.GetConnectionRequest
	start    *connectorv1.StartConnectionRequest
	complete *connectorv1.CompleteConnectionRequest
	options  *connectorv1.ListOptionsRequest
	deleted  *connectorv1.DeleteConnectionRequest
	finish   *connectorv1.FinishConnectionRequest
	back     *connectorv1.ReturnToAppRequest
	// appURL is the answer to ReturnToApp, empty for a flow of the web client.
	appURL string
	// user is the user that the context of the last call carried.
	user string
	err  error
}

func (f *fakeConnections) ListConnections(ctx context.Context, in *connectorv1.ListConnectionsRequest, _ ...grpc.CallOption) (*connectorv1.ListConnectionsResponse, error) {
	f.list, f.user = in, userOf(ctx)
	if f.err != nil {
		return nil, f.err
	}
	at := timestamppb.New(time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC))
	return &connectorv1.ListConnectionsResponse{
		NextCursor: "next",
		Connections: []*connectorv1.Connection{{
			Id: "0198c0de-0000-7000-8000-000000000001", ProviderId: "github", AccountLabel: "octocat",
			Status: connectorv1.ConnectionStatus_CONNECTION_STATUS_CONNECTED, CreatedAt: at,
		}, {
			Id: "0198c0de-0000-7000-8000-000000000002", ProviderId: "discord",
			Status: connectorv1.ConnectionStatus_CONNECTION_STATUS_NEEDS_REAUTH, CreatedAt: at,
		}},
	}, nil
}

func (f *fakeConnections) GetConnection(ctx context.Context, in *connectorv1.GetConnectionRequest, _ ...grpc.CallOption) (*connectorv1.GetConnectionResponse, error) {
	f.get, f.user = in, userOf(ctx)
	if f.err != nil {
		return nil, f.err
	}
	at := timestamppb.New(time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC))
	return &connectorv1.GetConnectionResponse{Connection: &connectorv1.Connection{
		Id: in.GetConnectionId(), ProviderId: "github", AccountLabel: "octocat", CreatedAt: at, StatusChangedAt: at,
		Status:       connectorv1.ConnectionStatus_CONNECTION_STATUS_NEEDS_REAUTH,
		StatusReason: connectorv1.ConnectionStatusReason_CONNECTION_STATUS_REASON_REVOKED,
		Permissions:  []*connectorv1.Permission{{Scope: "public_repo", Description: &connectorv1.LocalizedText{En: "Read", Fr: "Lire"}}},
	}}, nil
}

// ReturnToApp needs no user, so it does not record one.
func (f *fakeConnections) ReturnToApp(_ context.Context, in *connectorv1.ReturnToAppRequest, _ ...grpc.CallOption) (*connectorv1.ReturnToAppResponse, error) {
	f.back = in
	if f.err != nil {
		return nil, f.err
	}
	return &connectorv1.ReturnToAppResponse{AppUrl: f.appURL}, nil
}

func (f *fakeConnections) FinishConnection(ctx context.Context, in *connectorv1.FinishConnectionRequest, _ ...grpc.CallOption) (*connectorv1.FinishConnectionResponse, error) {
	f.finish, f.user = in, userOf(ctx)
	if f.err != nil {
		return nil, f.err
	}
	return &connectorv1.FinishConnectionResponse{ProviderId: "github"}, nil
}

func (f *fakeConnections) DeleteConnection(ctx context.Context, in *connectorv1.DeleteConnectionRequest, _ ...grpc.CallOption) (*connectorv1.DeleteConnectionResponse, error) {
	f.deleted, f.user = in, userOf(ctx)
	if f.err != nil {
		return nil, f.err
	}
	return &connectorv1.DeleteConnectionResponse{}, nil
}

func (f *fakeConnections) ListOptions(ctx context.Context, in *connectorv1.ListOptionsRequest, _ ...grpc.CallOption) (*connectorv1.ListOptionsResponse, error) {
	f.options, f.user = in, userOf(ctx)
	if f.err != nil {
		return nil, f.err
	}
	return &connectorv1.ListOptionsResponse{Options: []*connectorv1.Option{{Value: "octo/repo", Label: "repo"}}, NextCursor: "next"}, nil
}

func (f *fakeConnections) StartConnection(ctx context.Context, in *connectorv1.StartConnectionRequest, _ ...grpc.CallOption) (*connectorv1.StartConnectionResponse, error) {
	f.start, f.user = in, userOf(ctx)
	if f.err != nil {
		return nil, f.err
	}
	return &connectorv1.StartConnectionResponse{AuthorizationUrl: "https://github.example/authorize?state=s"}, nil
}

func (f *fakeConnections) CompleteConnection(ctx context.Context, in *connectorv1.CompleteConnectionRequest, _ ...grpc.CallOption) (*connectorv1.CompleteConnectionResponse, error) {
	f.complete, f.user = in, userOf(ctx)
	if f.err != nil {
		return nil, f.err
	}
	return &connectorv1.CompleteConnectionResponse{ProviderId: "github"}, nil
}

func userOf(ctx context.Context) string {
	id, _ := authtoken.User(ctx)
	return id
}

// connectionsCall sends a request with a live session, as a browser when cookie
// is set.
func connectionsCall(t *testing.T, connections *fakeConnections, method, path, body string, cookie bool) response {
	t.Helper()
	return connectionsCallWith(t, connections, &fakeWorkflows{}, method, path, body, cookie)
}

func connectionsCallWith(t *testing.T, connections *fakeConnections, workflows *fakeWorkflows, method, path, body string, cookie bool) response {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if cookie {
		req.Header.Set("Cookie", "__Host-area_session=live")
	}
	identity := &fakeIdentity{live: map[string]bool{"live": true}}
	server := httpapi.NewServer(fakeChecker{}, identity, time.Second, fakeConnector{fakeConnections: connections}, time.Second, workflows, time.Second, &fakeRuns{}, time.Second, oauthSettings, noLimits())
	return serveRequest(t, loadContract(t), server, req)
}

func TestListConnections(t *testing.T) {
	connections := &fakeConnections{}
	res := connectionsCall(t, connections, http.MethodGet, "/v1/connections?limit=2&cursor=c&serviceId=github", "", true)
	if res.status != http.StatusOK {
		t.Fatalf("status %d: %s", res.status, res.body)
	}
	var page httpapi.ConnectionPage
	if err := json.Unmarshal(res.body, &page); err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 2 || page.NextCursor == nil || *page.NextCursor != "next" {
		t.Fatalf("page: %s", res.body)
	}
	if page.Items[0].AccountLabel == nil || page.Items[1].AccountLabel != nil || page.Items[1].Status != httpapi.ConnectionStatusNeedsReauth {
		t.Errorf("items: %s", res.body)
	}
	if connections.list.GetLimit() != 2 || connections.list.GetCursor() != "c" || connections.list.GetProviderId() != "github" || connections.user != userOfLiveSession {
		t.Errorf("asked %v for %q", connections.list, connections.user)
	}
}

func TestGetConnection(t *testing.T) {
	const id = "0198c0de-0000-7000-8000-000000000001"
	connections := &fakeConnections{}
	res := connectionsCall(t, connections, http.MethodGet, "/v1/connections/"+id, "", true)
	var c httpapi.Connection
	if err := json.Unmarshal(res.body, &c); err != nil || res.status != http.StatusOK {
		t.Fatalf("status %d, %v: %s", res.status, err, res.body)
	}
	if connections.get.GetConnectionId() != id || connections.user != userOfLiveSession {
		t.Errorf("asked %v for %q", connections.get, connections.user)
	}
	if c.StatusReason == nil || *c.StatusReason != httpapi.ConnectionStatusReasonRevoked || c.StatusChangedAt == nil {
		t.Errorf("status: %s", res.body)
	}
	if c.Permissions == nil || len(*c.Permissions) != 1 || (*c.Permissions)[0].Description.Fr != "Lire" {
		t.Errorf("permissions: %s", res.body)
	}
	if c.DependentCount == nil || *c.DependentCount != 60 || c.Dependents == nil || len(*c.Dependents) != 1 ||
		(*c.Dependents)[0].WorkflowId.String() != workflowID || (*c.Dependents)[0].Name != "Triage" || !(*c.Dependents)[0].Enabled {
		t.Errorf("dependents: %s", res.body)
	}
}

// One call to workflow serves the whole page, and a service that no workflow
// uses says so.
func TestDependentsOfAPage(t *testing.T) {
	workflows := &fakeWorkflows{}
	res := connectionsCallWith(t, &fakeConnections{}, workflows, http.MethodGet, "/v1/connections", "", true)
	var page httpapi.ConnectionPage
	if err := json.Unmarshal(res.body, &page); err != nil || len(page.Items) != 2 {
		t.Fatalf("%v: %s", err, res.body)
	}
	if first := page.Items[0]; first.DependentCount == nil || *first.DependentCount != 60 {
		t.Errorf("first: %s", res.body)
	}
	ask, _ := workflows.request.(*workflowv1.ListDependentsRequest)
	if want := []string{page.Items[0].ServiceId, page.Items[1].ServiceId}; !slices.Equal(ask.GetProviderIds(), want) || workflows.user != userOfLiveSession || workflows.dependentsAsked != 1 {
		t.Errorf("asked %v for %q in %d calls, want %v in one", ask.GetProviderIds(), workflows.user, workflows.dependentsAsked, want)
	}
	if second := page.Items[1]; second.DependentCount == nil || *second.DependentCount != 0 || second.Dependents == nil || len(*second.Dependents) != 0 {
		t.Errorf("second: %s", res.body)
	}
}

// The connections are still shown when workflow is down.
func TestConnectionsWithoutTheirDependents(t *testing.T) {
	workflows := &fakeWorkflows{err: status.Error(codes.Unavailable, "down")}
	for _, path := range []string{"/v1/connections", "/v1/connections/0198c0de-0000-7000-8000-000000000001"} {
		res := connectionsCallWith(t, &fakeConnections{}, workflows, http.MethodGet, path, "", true)
		if res.status != http.StatusOK || strings.Contains(string(res.body), "dependent") {
			t.Errorf("%s: status %d: %s", path, res.status, res.body)
		}
	}
}

// A workflow service that hangs costs the page a second, not the whole time
// given to connector.
func TestConnectionsDoNotWaitForTheirDependents(t *testing.T) {
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/connections", nil)
	req.Header.Set("Cookie", "__Host-area_session=live")
	identity := &fakeIdentity{live: map[string]bool{"live": true}}
	connector := fakeConnector{fakeConnections: &fakeConnections{}}
	server := httpapi.NewServer(fakeChecker{}, identity, time.Second, connector, 10*time.Second, &fakeWorkflows{hangs: true}, 10*time.Second, &fakeRuns{}, time.Second, oauthSettings, noLimits())
	start := time.Now()
	res := serveRequest(t, loadContract(t), server, req)
	if waited := time.Since(start); res.status != http.StatusOK || strings.Contains(string(res.body), "dependent") || waited > 3*time.Second {
		t.Errorf("status %d after %v: %s", res.status, waited, res.body)
	}
}

func TestDeleteConnection(t *testing.T) {
	const id = "0198c0de-0000-7000-8000-000000000001"
	connections, workflows := &fakeConnections{}, &fakeWorkflows{}
	res := connectionsCallWith(t, connections, workflows, http.MethodDelete, "/v1/connections/"+id, "", true)
	if res.status != http.StatusNoContent || len(res.body) != 0 {
		t.Fatalf("status %d: %s", res.status, res.body)
	}
	pause, ok := workflows.request.(*workflowv1.PauseDependentsRequest)
	if !ok || pause.GetProviderId() != "github" || workflows.user != userOfLiveSession {
		t.Errorf("workflow was asked %v for %q", workflows.request, workflows.user)
	}
	if connections.deleted.GetConnectionId() != id || connections.user != userOfLiveSession {
		t.Errorf("connector was asked %v for %q", connections.deleted, connections.user)
	}
}

// Nothing is deleted as long as a workflow may still run, and nothing is paused
// for a connection that is not the user's.
func TestDeleteConnectionInOrder(t *testing.T) {
	const path = "/v1/connections/0198c0de-0000-7000-8000-000000000001"
	connections := &fakeConnections{}
	res := connectionsCallWith(t, connections, &fakeWorkflows{err: status.Error(codes.Unavailable, "down")}, http.MethodDelete, path, "", true)
	assertProblem(t, res, http.StatusServiceUnavailable, "server.unavailable")
	if connections.deleted != nil {
		t.Error("the connection was deleted")
	}

	workflows := &fakeWorkflows{}
	connections = &fakeConnections{err: apperr.ToGRPC("area.connector", apperr.New(apperr.ConnectionNotFound, "No such connection."))}
	res = connectionsCallWith(t, connections, workflows, http.MethodDelete, path, "", true)
	assertProblem(t, res, http.StatusNotFound, "connection.not_found")
	if workflows.request != nil {
		t.Errorf("workflow was asked %v", workflows.request)
	}
}

func TestStartConnection(t *testing.T) {
	connections := &fakeConnections{}
	res := connectionsCall(t, connections, http.MethodPost, "/v1/connections", `{"serviceId":"github"}`, true)
	if res.status != http.StatusOK || !strings.Contains(string(res.body), `"authorizationUrl":"https://github.example/authorize?state=s"`) {
		t.Fatalf("status %d: %s", res.status, res.body)
	}
	if connections.start.GetProviderId() != "github" || connections.start.GetClient() != connectorv1.ClientKind_CLIENT_KIND_UNSPECIFIED || connections.user != userOfLiveSession {
		t.Errorf("asked %v for %q", connections.start, connections.user)
	}
}

func TestStartConnectionFromTheApp(t *testing.T) {
	connections := &fakeConnections{}
	res := connectionsCall(t, connections, http.MethodPost, "/v1/connections", `{"serviceId":"github","client":"mobile","returnTo":"area://services"}`, true)
	if res.status != http.StatusOK || connections.start.GetClient() != connectorv1.ClientKind_CLIENT_KIND_MOBILE || connections.start.GetReturnTo() != "area://services" {
		t.Errorf("status %d, asked %v", res.status, connections.start)
	}
	res = connectionsCall(t, connections, http.MethodPost, "/v1/connections", `{"serviceId":"github","client":"desktop"}`, true)
	assertProblem(t, res, http.StatusUnprocessableEntity, "request.validation_failed")
}

// The browser of the app has no session, and its flow does not end there.
func TestOAuthCallbackOpensTheApp(t *testing.T) {
	connections := &fakeConnections{appURL: "area://services?ticket=t"}
	res := connectionsCall(t, connections, http.MethodGet, "/v1/oauth/callback?state=s&code=c&error=e", "", false)
	if res.status != http.StatusSeeOther || res.header.Get("Location") != "area://services?ticket=t" {
		t.Errorf("status %d, Location %q", res.status, res.header.Get("Location"))
	}
	if connections.back.GetState() != "s" || connections.back.GetCode() != "c" || connections.back.GetError() != "e" || connections.complete != nil {
		t.Errorf("asked %v, then %v", connections.back, connections.complete)
	}
}

func TestFinishConnection(t *testing.T) {
	connections := &fakeConnections{}
	res := connectionsCall(t, connections, http.MethodPost, "/v1/oauth/finish", `{"ticket":"t"}`, true)
	if res.status != http.StatusOK || strings.TrimSpace(string(res.body)) != `{"serviceId":"github"}` {
		t.Errorf("status %d: %s", res.status, res.body)
	}
	if connections.finish.GetTicket() != "t" || connections.user != userOfLiveSession {
		t.Errorf("asked %v for %q", connections.finish, connections.user)
	}
}

func TestStartConnectionErrors(t *testing.T) {
	for name, test := range map[string]struct {
		err    error
		status int
		code   string
	}{
		"unknown service": {apperr.ToGRPC("area.connector", apperr.Invalid(apperr.Field{Pointer: "/serviceId", Code: apperr.ConnectionUnknownService})), http.StatusUnprocessableEntity, "request.validation_failed"},
		"not registered":  {apperr.ToGRPC("area.connector", apperr.New(apperr.ProviderUnavailable, "")), http.StatusServiceUnavailable, "provider.unavailable"},
	} {
		t.Run(name, func(t *testing.T) {
			res := connectionsCall(t, &fakeConnections{err: test.err}, http.MethodPost, "/v1/connections", `{"serviceId":"nope"}`, true)
			assertProblem(t, res, test.status, test.code)
		})
	}
}

func TestOAuthCallbackSendsTheBrowserBack(t *testing.T) {
	connectorError := func(code apperr.Code) error { return apperr.ToGRPC("area.connector", apperr.New(code, "")) }
	for name, test := range map[string]struct {
		query    string
		err      error
		noCookie bool
		location string
	}{
		"success":          {query: "state=s&code=c&scope=extra", location: "/services?connected=github"},
		"refused":          {query: "state=s&error=access_denied", err: connectorError(apperr.ConnectionConsentRefused), location: "/services?error=connection.consent_refused"},
		"invalid state":    {query: "state=s&code=c", err: connectorError(apperr.ConnectionInvalidState), location: "/services?error=connection.invalid_state"},
		"exchange refused": {query: "state=s&code=c", err: connectorError(apperr.ConnectionExchangeFailed), location: "/services?error=connection.exchange_failed"},
		"connector down":   {query: "state=s&code=c", err: connectorError(apperr.ServerUnavailable), location: "/services?error=connection.exchange_failed"},
		"no session":       {query: "state=s&code=c", noCookie: true, location: "/services?error=connection.invalid_state"},
		"unreadable state": {query: "state=%ff&code=c", location: "/services?error=connection.invalid_state"},
	} {
		t.Run(name, func(t *testing.T) {
			connections := &fakeConnections{err: test.err}
			res := connectionsCall(t, connections, http.MethodGet, "/v1/oauth/callback?"+test.query, "", !test.noCookie)
			if res.status != http.StatusSeeOther || res.header.Get("Location") != test.location {
				t.Fatalf("status %d, Location %q, want %q", res.status, res.header.Get("Location"), test.location)
			}
			if test.noCookie && connections.complete != nil {
				t.Error("connector was asked without a session")
			}
			if connections.complete != nil && connections.user != userOfLiveSession {
				t.Errorf("user %q", connections.user)
			}
		})
	}
}

// The URL of the callback carries the code and the state: neither the logs nor
// the traces of the gateway may keep them.
func TestOAuthCallbackSecretsAreNotRecorded(t *testing.T) {
	spans := tracetest.NewSpanRecorder()
	previous := otel.GetTracerProvider()
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(spans)))
	t.Cleanup(func() { otel.SetTracerProvider(previous) })

	var logs bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&logs, nil))
	identity := &fakeIdentity{live: map[string]bool{"live": true}}
	connector := fakeConnector{fakeConnections: &fakeConnections{err: apperr.ToGRPC("area.connector", apperr.New(apperr.ServerInternal, ""))}}
	settings := oauthSettings
	settings.Logger = logger
	handler, err := httpapi.NewHandler(httpapi.NewServer(fakeChecker{}, identity, time.Second, connector, time.Second, &fakeWorkflows{}, time.Second, &fakeRuns{}, time.Second, settings, noLimits()), logger)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/v1/oauth/callback?state=secret-state&code=secret-code", nil)
	req.Header.Set("Cookie", "__Host-area_session=live")
	handler.ServeHTTP(httptest.NewRecorder(), req)
	connector.err, connector.appURL = nil, "area://services?ticket=secret-ticket"
	handler.ServeHTTP(httptest.NewRecorder(), req)

	recorded := logs.String()
	for _, span := range spans.Ended() {
		for _, attribute := range span.Attributes() {
			recorded += " " + attribute.Value.String()
		}
	}
	if len(spans.Ended()) == 0 || !strings.Contains(recorded, "/v1/oauth/callback") {
		t.Fatalf("nothing was recorded: %s", recorded)
	}
	for _, secret := range []string{"secret-state", "secret-code", "secret-ticket"} {
		if strings.Contains(recorded, secret) {
			t.Errorf("%q was recorded: %s", secret, recorded)
		}
	}
}
