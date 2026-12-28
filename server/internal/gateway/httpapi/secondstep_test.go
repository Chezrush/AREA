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

	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/timestamppb"

	identityv1 "github.com/Chezrush/AREA/server/gen/area/identity/v1"
	"github.com/Chezrush/AREA/server/internal/gateway/httpapi"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

func (f *fakeIdentity) CompleteSecondStep(_ context.Context, in *identityv1.CompleteSecondStepRequest, _ ...grpc.CallOption) (*identityv1.CompleteSecondStepResponse, error) {
	f.complete = in
	if f.stepErr != nil {
		return nil, f.stepErr
	}
	if f.err != nil {
		return nil, f.err
	}
	at, _ := time.Parse(time.RFC3339, sessionExpiry)
	end, _ := time.Parse(time.RFC3339, sessionEnd)
	f.live = map[string]bool{"session-secret": true}
	return &identityv1.CompleteSecondStepResponse{
		User: account(), SessionToken: "session-secret", ExpiresAt: timestamppb.New(at), MaxExpiresAt: timestamppb.New(end),
	}, nil
}

func secondStepBody(session string) string {
	return `{"challenge":"challenge-secret","method":"totp","code":"123456","session":"` + session + `"}`
}

func TestAPasswordWithASecondFactorOpensNoSession(t *testing.T) {
	for _, session := range []string{"cookie", "bearer"} {
		res := post(t, &fakeIdentity{secondStep: true}, "/v1/auth/login", loginBody(session), nil)
		var body httpapi.SecondStepRequired
		if err := json.Unmarshal(res.body, &body); err != nil {
			t.Fatal(err)
		}
		if res.status != http.StatusAccepted || body.Challenge != "challenge-secret" || len(body.Methods) != 2 {
			t.Fatalf("%s: status %d: %s", session, res.status, res.body)
		}
		if res.header.Get("Set-Cookie") != "" || strings.Contains(string(res.body), "token") {
			t.Fatalf("%s: a session without the second step: %s", session, res.body)
		}
	}
}

func TestTheSecondStepOpensACookieOrABearerSession(t *testing.T) {
	identity := &fakeIdentity{}
	web := post(t, identity, "/v1/auth/login/second-step", secondStepBody("cookie"), nil)
	if web.status != http.StatusOK || !strings.HasPrefix(web.header.Get("Set-Cookie"), "__Host-area_session=session-secret") || strings.Contains(string(web.body), "session-secret") {
		t.Fatalf("cookie: status %d: %s", web.status, web.body)
	}
	if got := identity.complete; got.GetChallenge() != "challenge-secret" || got.GetMethod() != "totp" || got.GetCode() != "123456" {
		t.Fatal("identity did not get the proof as it was sent")
	}

	mobile := post(t, identity, "/v1/auth/login/second-step", secondStepBody("bearer"), nil)
	var session httpapi.Session
	if err := json.Unmarshal(mobile.body, &session); err != nil {
		t.Fatal(err)
	}
	if mobile.status != http.StatusOK || session.Token == nil || *session.Token != "session-secret" || mobile.header.Get("Set-Cookie") != "" {
		t.Fatalf("bearer: status %d", mobile.status)
	}
}

func TestARefusedSecondStepOpensNothing(t *testing.T) {
	for _, code := range []apperr.Code{apperr.AuthInvalidSecondStep, apperr.AuthChallengeExpired} {
		identity := &fakeIdentity{stepErr: apperr.ToGRPC("area.identity", apperr.New(code, "refused"))}
		res := post(t, identity, "/v1/auth/login/second-step", secondStepBody("cookie"), nil)
		assertProblem(t, res, http.StatusUnauthorized, string(code))
		if res.header.Get("Set-Cookie") != "" || strings.Contains(string(res.body), "123456") {
			t.Fatalf("%s: %s", code, res.body)
		}
	}
}

func TestMeSaysWhetherTheSecondStepWasPassed(t *testing.T) {
	at := time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)
	for name, passed := range map[string]*timestamppb.Timestamp{"one step": nil, "two steps": timestamppb.New(at)} {
		identity := &fakeIdentity{live: map[string]bool{"live": true}, passedAt: passed}
		res := call(t, identity, http.MethodGet, "/v1/auth/me", map[string]string{"Authorization": "Bearer live"})
		var me httpapi.Me
		if err := json.Unmarshal(res.body, &me); err != nil {
			t.Fatal(err)
		}
		if res.status != http.StatusOK || !me.SecondStep.Enabled || (me.SecondStep.PassedAt != nil) != (passed != nil) {
			t.Fatalf("%s: status %d: %s", name, res.status, res.body)
		}
	}
}

func TestAChallengeIsNotLoggedAsASignIn(t *testing.T) {
	var logs bytes.Buffer
	limits := noLimits()
	limits.Logger = slog.New(slog.NewJSONHandler(&logs, nil))
	server := httpapi.NewServer(fakeChecker{}, &fakeIdentity{secondStep: true}, time.Second, fakeConnector{}, time.Second,
		&fakeWorkflows{}, time.Second, &fakeRuns{}, time.Second, oauthSettings, limits)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/auth/login", strings.NewReader(loginBody("cookie")))
	req.Header.Set("Content-Type", "application/json")
	serveRequest(t, loadContract(t), server, req)
	if got := logs.String(); !strings.Contains(got, `"outcome":"second_step_required"`) || strings.Contains(got, "challenge-secret") {
		t.Fatalf("logs = %s", got)
	}
}
