package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/timestamppb"

	connectorv1 "github.com/Chezrush/AREA/server/gen/area/connector/v1"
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
	start    *connectorv1.StartConnectionRequest
	complete *connectorv1.CompleteConnectionRequest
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
	req := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if cookie {
		req.Header.Set("Cookie", "__Host-area_session=live")
	}
	identity := &fakeIdentity{live: map[string]bool{"live": true}}
	server := httpapi.NewServer(fakeChecker{}, identity, time.Second, fakeConnector{fakeConnections: connections}, time.Second, &fakeWorkflows{}, time.Second, &fakeRuns{}, time.Second, oauthSettings, noLimits())
	return serveRequest(t, loadContract(t), server, req)
}

func TestListConnections(t *testing.T) {
	connections := &fakeConnections{}
	res := connectionsCall(t, connections, http.MethodGet, "/v1/connections?limit=2&cursor=c", "", true)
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
	if connections.list.GetLimit() != 2 || connections.list.GetCursor() != "c" || connections.user != userOfLiveSession {
		t.Errorf("asked %v for %q", connections.list, connections.user)
	}
}

func TestStartConnection(t *testing.T) {
	connections := &fakeConnections{}
	res := connectionsCall(t, connections, http.MethodPost, "/v1/connections", `{"serviceId":"github"}`, true)
	if res.status != http.StatusOK || !strings.Contains(string(res.body), `"authorizationUrl":"https://github.example/authorize?state=s"`) {
		t.Fatalf("status %d: %s", res.status, res.body)
	}
	if connections.start.GetProviderId() != "github" || connections.user != userOfLiveSession {
		t.Errorf("asked %v for %q", connections.start, connections.user)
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

	recorded := logs.String()
	for _, span := range spans.Ended() {
		for _, attribute := range span.Attributes() {
			recorded += " " + attribute.Value.String()
		}
	}
	if len(spans.Ended()) == 0 || !strings.Contains(recorded, "/v1/oauth/callback") {
		t.Fatalf("nothing was recorded: %s", recorded)
	}
	for _, secret := range []string{"secret-state", "secret-code"} {
		if strings.Contains(recorded, secret) {
			t.Errorf("%q was recorded: %s", secret, recorded)
		}
	}
}
