package e2e

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	identityv1 "github.com/Chezrush/AREA/server/gen/area/identity/v1"
	workflowv1 "github.com/Chezrush/AREA/server/gen/area/workflow/v1"
	"github.com/Chezrush/AREA/server/internal/gateway/httpapi"
	"github.com/Chezrush/AREA/server/internal/platform/authtoken"
)

const phoneSession = "session-of-the-phone"

// oneSession is an identity service that knows one session.
type oneSession struct {
	httpapi.Identity
	user string
}

func (s oneSession) ValidateSession(_ context.Context, in *identityv1.ValidateSessionRequest, _ ...grpc.CallOption) (*identityv1.ValidateSessionResponse, error) {
	if in.GetSessionToken() != phoneSession {
		return nil, status.Error(codes.Unauthenticated, "no session")
	}
	return &identityv1.ValidateSessionResponse{User: &identityv1.User{Id: s.user}}, nil
}

// phone sends requests to a gateway in front of the services of the stack, which
// check its tokens as in production.
type phone struct {
	t       *testing.T
	gateway http.Handler
}

func (s *stack) phone(t *testing.T) phone {
	t.Helper()
	user, _ := authtoken.User(s.ctx)
	logger := slog.New(slog.DiscardHandler)
	server := httpapi.NewServer(nil, oneSession{user: user}, callTimeout, s.connector, callTimeout, s.workflows, callTimeout, s.engine, callTimeout,
		httpapi.OAuthSettings{ServicesPage: "/services", Timeout: 2 * callTimeout, Logger: logger}, httpapi.AuthLimits{Logger: logger})
	gateway, err := httpapi.NewHandler(server, logger)
	if err != nil {
		t.Fatal(err)
	}
	return phone{t: t, gateway: gateway}
}

// call reads the answer into v, unless it is nil. The app holds the session, its
// browser does not.
func (p phone) call(fromBrowser bool, method, path, body string, want int, v any) http.Header {
	p.t.Helper()
	req := httptest.NewRequestWithContext(p.t.Context(), method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if !fromBrowser {
		req.Header.Set("Authorization", "Bearer "+phoneSession)
	}
	res := httptest.NewRecorder()
	p.gateway.ServeHTTP(res, req)
	if res.Code != want {
		p.t.Fatalf("%s %s: status %d, want %d: %s", method, path, res.Code, want, res.Body)
	}
	if v != nil {
		if err := json.Unmarshal(res.Body.Bytes(), v); err != nil {
			p.t.Fatalf("%s %s: %v", method, path, err)
		}
	}
	return res.Header()
}

// A phone connects a service, reads what it gives, and disconnects it.
func TestAPhoneConnectsAndDisconnectsAService(t *testing.T) {
	s := newStack(t, bugTriage(t), nil)
	p := s.phone(t)

	var started struct{ AuthorizationURL string }
	p.call(false, http.MethodPost, "/v1/connections", `{"serviceId":"github","client":"mobile"}`, http.StatusOK, &started)
	authorization, err := url.Parse(started.AuthorizationURL)
	if err != nil {
		t.Fatal(err)
	}
	callback := "/v1/oauth/callback?code=code-github&state=" + url.QueryEscape(authorization.Query().Get("state"))
	location := p.call(true, http.MethodGet, callback, "", http.StatusSeeOther, nil).Get("Location")
	link, err := url.Parse(location)
	if err != nil || link.Scheme != "area" || link.Host != "services" || link.Query().Get("ticket") == "" {
		t.Fatalf("the callback leads to %q", location)
	}
	ticket, err := json.Marshal(map[string]string{"ticket": link.Query().Get("ticket")})
	if err != nil {
		t.Fatal(err)
	}
	var finished struct{ ServiceID string }
	p.call(false, http.MethodPost, "/v1/oauth/finish", string(ticket), http.StatusOK, &finished)
	if finished.ServiceID != "github" {
		t.Errorf("finished %q", finished.ServiceID)
	}

	var options struct{ Items []struct{ Value string } }
	p.call(false, http.MethodGet, "/v1/services/github/options?source=github.repositories", "", http.StatusOK, &options)
	if len(options.Items) != 1 || options.Items[0].Value != "octo/repo" {
		t.Errorf("options: %+v", options)
	}

	type connection struct {
		ID         string
		Dependents []struct{ WorkflowID string }
	}
	var list struct{ Items []connection }
	p.call(false, http.MethodGet, "/v1/connections?serviceId=github", "", http.StatusOK, &list)
	if len(list.Items) != 1 {
		t.Fatalf("connections: %+v", list)
	}
	one := "/v1/connections/" + list.Items[0].ID
	var read connection
	p.call(false, http.MethodGet, one, "", http.StatusOK, &read)
	if len(read.Dependents) != 1 || read.Dependents[0].WorkflowID != s.workflowID {
		t.Errorf("dependents: %+v", read)
	}

	if !s.enabled(t) {
		t.Fatal("the workflow is not enabled")
	}
	p.call(false, http.MethodDelete, one, "", http.StatusNoContent, nil)
	if s.enabled(t) {
		t.Error("the workflow is still enabled")
	}
	p.call(false, http.MethodGet, one, "", http.StatusNotFound, nil)
	waitFor(t, "the revocation", func() bool {
		return len(s.fake.received("DELETE /applications/fake-github_client_id/token")) == 1
	})
}

func (s *stack) enabled(t *testing.T) bool {
	t.Helper()
	got, err := s.workflows.Get(s.ctx, &workflowv1.GetRequest{WorkflowId: s.workflowID})
	if err != nil {
		t.Fatal(err)
	}
	return got.GetWorkflow().GetEnabled()
}
