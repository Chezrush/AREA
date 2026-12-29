package httpapi_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Chezrush/AREA/server/internal/gateway/httpapi"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

const (
	resetToken   = "AbCd-token-of-the-reset-link" //nolint:gosec // G101: a made-up token
	confirmRoute = "/v1/auth/password-resets/confirm"
)

func (l *limited) askReset(email, forwarded string) *httptest.ResponseRecorder {
	l.t.Helper()
	return l.send("/v1/auth/password-resets", `{"email":"`+email+`"}`, forwarded)
}

func (l *limited) resetPassword(forwarded string) *httptest.ResponseRecorder {
	l.t.Helper()
	return l.send(confirmRoute, `{"token":"`+resetToken+`","password":"`+typed+`"}`, forwarded)
}

func TestPasswordResetMatchesContract(t *testing.T) {
	identity := &fakeIdentity{}
	res := post(t, identity, "/v1/auth/password-resets", `{"email":"ada@example.org"}`, map[string]string{"Accept-Language": "fr-FR"})
	if res.status != http.StatusAccepted || len(res.body) != 0 {
		t.Fatalf("status %d: %q", res.status, res.body)
	}
	if got := identity.resetRequest; got.GetEmail() != "ada@example.org" || got.GetLocale() != "fr" {
		t.Fatalf("identity received %v", got)
	}
	res = post(t, identity, confirmRoute, `{"token":"`+resetToken+`","password":"correct horse battery"}`, nil)
	if res.status != http.StatusNoContent {
		t.Fatalf("status %d: %s", res.status, res.body)
	}
	if got := identity.reset; got.GetToken() != resetToken || got.GetPassword() != "correct horse battery" {
		t.Fatalf("identity received %v", got)
	}
}

func TestAResetLinkThatIsOverAnswers422(t *testing.T) {
	identity := &fakeIdentity{resetErr: apperr.ToGRPC("area.identity", apperr.New(apperr.AuthInvalidResetToken, "over"))}
	res := post(t, identity, confirmRoute, `{"token":"`+resetToken+`","password":"correct horse battery"}`, nil)
	var problem httpapi.Problem
	if err := json.Unmarshal(res.body, &problem); err != nil || res.status != http.StatusUnprocessableEntity || problem.Code != "auth.invalid_reset_token" {
		t.Fatalf("status %d: %s (%v)", res.status, res.body, err)
	}
	res = post(t, identity, confirmRoute, `{"token":"x","password":"short"}`, nil)
	if res.status != http.StatusUnprocessableEntity {
		t.Fatalf("a short password: status %d: %s", res.status, res.body)
	}
	assertFieldError(t, res, "/password", "validation.too_short")
}

func TestResetRequestsAreLimitedPerAddressAndPerEmail(t *testing.T) {
	l := newLimited(t, 1)
	for range 5 {
		expect(t, l.askReset("ada@example.org", "203.0.113.7"), http.StatusAccepted)
	}
	// The 6th for one email, from anywhere and whatever its case.
	refused := l.askReset("ADA@example.org", "198.51.100.1")
	expect(t, refused, http.StatusTooManyRequests)
	if refused.Header().Get("Retry-After") == "" || !strings.Contains(refused.Body.String(), "auth.rate_limited") {
		t.Fatalf("got %v %s", refused.Header(), refused.Body)
	}
	for i := range 5 {
		expect(t, l.askReset(fmt.Sprintf("user%d@example.org", i), "203.0.113.7"), http.StatusAccepted)
	}
	// The 11th from one address.
	expect(t, l.askReset("other@example.org", "203.0.113.7"), http.StatusTooManyRequests)
}

func TestUsesOfAResetLinkAreLimitedPerAddress(t *testing.T) {
	l := newLimited(t, 1)
	for range 10 {
		expect(t, l.resetPassword("203.0.113.7"), http.StatusNoContent)
	}
	refused := l.resetPassword("203.0.113.7")
	expect(t, refused, http.StatusTooManyRequests)
	if refused.Header().Get("Retry-After") == "" {
		t.Fatal("no Retry-After")
	}
}

// SEC-AUTH criterion 7: whoever the login limit blocks still recovers the account.
func TestABlockedUserCanResetAndSignInAgain(t *testing.T) {
	l := newLimited(t, 1)
	l.identity.err = errWrongCredentials
	for range 3 {
		expect(t, l.login("ada@example.org", "203.0.113.7"), http.StatusUnauthorized)
	}
	expect(t, l.login("ada@example.org", "203.0.113.7"), http.StatusTooManyRequests)
	l.identity.err = nil

	expect(t, l.askReset("ada@example.org", "203.0.113.7"), http.StatusAccepted)
	expect(t, l.resetPassword("203.0.113.7"), http.StatusNoContent)
	expect(t, l.login("ada@example.org", "203.0.113.7"), http.StatusOK)

	for _, private := range []string{"ada@example.org", resetToken, typed} {
		if strings.Contains(l.logs.String(), private) {
			t.Errorf("the log holds %q: %s", private, l.logs)
		}
	}
}
