package httpapi_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"google.golang.org/grpc"

	identityv1 "github.com/Chezrush/AREA/server/gen/area/identity/v1"
	"github.com/Chezrush/AREA/server/internal/gateway/httpapi"
	"github.com/Chezrush/AREA/server/internal/gateway/ratelimit"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

const (
	optionsBody    = `{"challenge":"challenge-secret"}`
	keyStepBody    = `{"challenge":"challenge-secret","method":"passkey","session":"cookie","credential":{"id":"abc"}}`
	keyProofBody   = `{"method":"passkey","credential":{"id":"abc"}}`
	requestOptions = `{"challenge":"Y2hhbGxlbmdl","rpId":"localhost"}`
)

func (f *fakeIdentity) BeginPasskeySecondStep(_ context.Context, in *identityv1.BeginPasskeySecondStepRequest, _ ...grpc.CallOption) (*identityv1.BeginPasskeySecondStepResponse, error) {
	f.passkeyRequest = in
	if f.stepErr != nil {
		return nil, f.stepErr
	}
	return &identityv1.BeginPasskeySecondStepResponse{OptionsJson: []byte(requestOptions), ExpiresAt: storedPasskey().GetCreatedAt()}, nil
}

func (f *fakeIdentity) BeginPasskeyReauthentication(ctx context.Context, in *identityv1.BeginPasskeyReauthenticationRequest, _ ...grpc.CallOption) (*identityv1.BeginPasskeyReauthenticationResponse, error) {
	if err := f.factorCall(ctx, in.GetSessionToken()); err != nil {
		return nil, err
	}
	return &identityv1.BeginPasskeyReauthenticationResponse{OptionsJson: []byte(requestOptions), ExpiresAt: storedPasskey().GetCreatedAt()}, nil
}

func TestThePasskeyStepCarriesTheChallengeAndTheAssertion(t *testing.T) {
	identity := &fakeIdentity{}
	options := post(t, identity, "/v1/auth/login/passkey-options", optionsBody, nil)
	in, _ := identity.passkeyRequest.(*identityv1.BeginPasskeySecondStepRequest)
	if options.status != http.StatusOK || in.GetChallenge() != "challenge-secret" || !strings.Contains(string(options.body), `"rpId":"localhost"`) {
		t.Fatalf("status %d: %s", options.status, options.body)
	}

	res := post(t, identity, "/v1/auth/login/second-step", keyStepBody, nil)
	if got := identity.complete; res.status != http.StatusOK || got.GetMethod() != "passkey" || string(got.GetPasskeyAssertionJson()) != `{"id":"abc"}` || got.GetCode() != "" {
		t.Fatalf("status %d: %s", res.status, res.body)
	}
}

func TestReauthenticateSendsThePasskeyAssertion(t *testing.T) {
	identity := &fakeIdentity{live: map[string]bool{"live": true}}
	res := post(t, identity, "/v1/auth/reauthenticate", keyProofBody, map[string]string{"Authorization": "Bearer live"})
	if got := identity.reauthenticate; res.status != http.StatusOK || got.GetSessionToken() != "live" || string(got.GetPasskeyAssertionJson()) != `{"id":"abc"}` {
		t.Fatalf("status %d: %s", res.status, res.body)
	}

	missing := post(t, identity, "/v1/auth/reauthenticate", `{}`, map[string]string{"Authorization": "Bearer live"})
	assertProblem(t, missing, http.StatusUnprocessableEntity, string(apperr.RequestValidationFailed))
}

// A refused passkey counts against the limits, as a wrong password does.
func TestARefusedPasskeyIsNotGivenBack(t *testing.T) {
	for code, refunds := range map[apperr.Code]int{apperr.AuthInvalidSecondStep: 0, apperr.ServerUnavailable: 1} {
		limiter := &countingLimiter{}
		limits := noLimits()
		limits.Limiter = limiter
		identity := &fakeIdentity{live: map[string]bool{"live": true}, reauthErr: apperr.ToGRPC("area.identity", apperr.New(code, "refused"))}
		server := httpapi.NewServer(fakeChecker{}, identity, time.Second, fakeConnector{}, time.Second,
			&fakeWorkflows{}, time.Second, &fakeRuns{}, time.Second, oauthSettings, limits)
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/auth/reauthenticate", strings.NewReader(keyProofBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer live")
		serveRequest(t, loadContract(t), server, req)
		if limiter.takes != 1 || limiter.refunds != refunds {
			t.Fatalf("%s: %d taken, %d given back", code, limiter.takes, limiter.refunds)
		}
	}
}

// A challenge that gets its options is not counted: only the refused requests are.
func TestOnlyRefusedPasskeyOptionsStayCounted(t *testing.T) {
	for name, c := range map[string]struct {
		err     error
		refunds int
	}{
		"answered":       {nil, 1},
		"dead challenge": {apperr.ToGRPC("area.identity", apperr.New(apperr.AuthChallengeExpired, "over")), 0},
	} {
		limiter := &countingLimiter{}
		limits := noLimits()
		limits.Limiter = limiter
		server := httpapi.NewServer(fakeChecker{}, &fakeIdentity{stepErr: c.err}, time.Second, fakeConnector{}, time.Second,
			&fakeWorkflows{}, time.Second, &fakeRuns{}, time.Second, oauthSettings, limits)
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/v1/auth/login/passkey-options", strings.NewReader(optionsBody))
		req.Header.Set("Content-Type", "application/json")
		serveRequest(t, loadContract(t), server, req)
		if limiter.takes != 1 || limiter.refunds != c.refunds {
			t.Fatalf("%s: %d taken, %d given back", name, limiter.takes, limiter.refunds)
		}
	}
}

// countingLimiter lets everything through and counts what it is asked.
type countingLimiter struct{ takes, refunds int }

func (l *countingLimiter) Take(context.Context, ...ratelimit.Rule) (time.Duration, error) {
	l.takes++
	return 0, nil
}

func (l *countingLimiter) Refund(context.Context, ...ratelimit.Rule) error {
	l.refunds++
	return nil
}

func (*countingLimiter) Clear(context.Context, ...string) error { return nil }
