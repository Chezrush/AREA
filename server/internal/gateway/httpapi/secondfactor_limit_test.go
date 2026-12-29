package httpapi_test

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

func refusedBy(code apperr.Code) error {
	return apperr.ToGRPC("area.identity", apperr.New(code, "refused"))
}

func (l *limited) secondStep(forwarded string) *httptest.ResponseRecorder {
	l.t.Helper()
	return l.send("/v1/auth/login/second-step", secondStepBody("bearer"), forwarded)
}

func (l *limited) confirmTOTP(forwarded string) *httptest.ResponseRecorder {
	l.t.Helper()
	req := httptest.NewRequestWithContext(l.t.Context(), http.MethodPost, "/v1/auth/factors/totp/confirm", strings.NewReader(`{"code":"123456"}`))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer live")
	req.Header.Set("X-Forwarded-For", forwarded)
	rec := httptest.NewRecorder()
	l.handler.ServeHTTP(rec, req)
	return rec
}

// line is the first log line that holds part.
func (l *limited) line(part string) string {
	for line := range strings.Lines(l.logs.String()) {
		if strings.Contains(line, part) {
			return line
		}
	}
	return ""
}

func (l *limited) noSecretInLogs() {
	l.t.Helper()
	for _, forbidden := range []string{typed, "challenge-secret", "123456", "ada@example.org"} {
		if strings.Contains(l.logs.String(), forbidden) {
			l.t.Fatalf("the logs hold %q", forbidden)
		}
	}
}

// The replay of the guessing loop: codes are tried from one address until the answer is 429.
func TestGuessingSecondStepCodesFromOneAddressIsStopped(t *testing.T) {
	for _, refusal := range []apperr.Code{apperr.AuthInvalidSecondStep, apperr.AuthChallengeExpired} {
		l := newLimited(t, 1)
		l.identity.stepErr = refusedBy(refusal)
		for range 3 {
			expect(t, l.secondStep("203.0.113.7"), http.StatusUnauthorized)
		}
		// The right code does not pass either, and identity is not asked.
		l.identity.stepErr, l.identity.complete = nil, nil
		refused := l.secondStep("203.0.113.7")
		expect(t, refused, http.StatusTooManyRequests)
		if refused.Header().Get("Retry-After") != "900" || !strings.Contains(refused.Body.String(), "auth.rate_limited") {
			t.Fatalf("headers %v: %s", refused.Header(), refused.Body)
		}
		if l.identity.complete != nil {
			t.Fatal("a refused attempt reached identity")
		}
		expect(t, l.secondStep("198.51.100.1"), http.StatusOK)
		l.limiter.clock.Advance(15 * time.Minute)
		expect(t, l.secondStep("203.0.113.7"), http.StatusOK)

		for _, want := range []string{
			`"operation":"second_step","client_ip":"203.0.113.7","outcome":"` + string(refusal) + `"`,
			`"operation":"second_step","client_ip":"203.0.113.7","outcome":"auth.rate_limited"`,
		} {
			if !strings.Contains(l.logs.String(), want) {
				t.Fatalf("logs lack %s: %s", want, l.logs)
			}
		}
		l.noSecretInLogs()
	}
}

// Somebody with the password cannot ask for challenges without end, whatever addresses they use.
func TestTheChallengesOfOneAccountAreBounded(t *testing.T) {
	l := newLimited(t, 1)
	l.identity.secondStep = true
	for range 2 {
		expect(t, l.login("ada@example.org", "203.0.113.7"), http.StatusAccepted)
	}
	expect(t, l.login("ada@example.org", "203.0.113.7"), http.StatusTooManyRequests)

	for i := range 2 {
		expect(t, l.login("ADA@example.org", fmt.Sprintf("198.51.100.%d", i)), http.StatusAccepted)
	}
	refused := l.login("ada@example.org", "192.0.2.200")
	expect(t, refused, http.StatusTooManyRequests)
	if refused.Header().Get("Retry-After") != "3600" || strings.Contains(refused.Body.String(), "challenge-secret") {
		t.Fatalf("headers %v: %s", refused.Header(), refused.Body)
	}
	// A wrong password gets the answer it always had.
	l.identity.err = errWrongCredentials
	expect(t, l.login("ada@example.org", "192.0.2.200"), http.StatusUnauthorized)
	l.identity.err = nil
	// Another account is not concerned, and this one is not locked for good.
	expect(t, l.login("grace@example.org", "203.0.113.7"), http.StatusAccepted)
	l.limiter.clock.Advance(time.Hour)
	expect(t, l.login("ada@example.org", "192.0.2.200"), http.StatusAccepted)

	want := `"operation":"second_step_challenge","client_ip":"192.0.2.200","outcome":"auth.rate_limited"`
	if !strings.Contains(l.logs.String(), want) {
		t.Fatalf("logs lack %s: %s", want, l.logs)
	}
	l.noSecretInLogs()
	if !strings.Contains(l.line(`"second_step_challenge"`), `"user_id":"`+account().GetId()+`"`) {
		t.Fatalf("the refusal names no account: %s", l.logs)
	}
}

// identity has made the challenge when it is refused: asking again and again stops at the login limit.
func TestRefusedChallengesStopReachingIdentity(t *testing.T) {
	l := newLimited(t, 1)
	l.identity.secondStep = true
	for range 2 {
		expect(t, l.login("ada@example.org", "203.0.113.7"), http.StatusAccepted)
	}
	for range 3 {
		l.identity.login = nil
		expect(t, l.login("ada@example.org", "203.0.113.7"), http.StatusTooManyRequests)
		if l.identity.login == nil {
			t.Fatal("refused before identity: the challenge limit was not reached")
		}
	}
	l.identity.login = nil
	expect(t, l.login("ada@example.org", "203.0.113.7"), http.StatusTooManyRequests)
	if l.identity.login != nil {
		t.Fatal("identity is still asked for challenges")
	}
}

func TestAPassedSecondStepGivesItsChallengeBack(t *testing.T) {
	l := newLimited(t, 1)
	l.identity.secondStep = true
	for range 10 {
		expect(t, l.login("ada@example.org", "203.0.113.7"), http.StatusAccepted)
		expect(t, l.secondStep("203.0.113.7"), http.StatusOK)
	}
}

func TestConfirmingAnAuthenticatorIsLimited(t *testing.T) {
	l := newLimited(t, 1)
	l.identity.live = map[string]bool{"live": true}
	// A success, or a refusal that is not about the code, is given back.
	for _, err := range []error{nil, refusedBy(apperr.AuthReauthenticationRequired)} {
		l.identity.factorErr = err
		for range 10 {
			if rec := l.confirmTOTP("203.0.113.7"); rec.Code == http.StatusTooManyRequests {
				t.Fatal("an accepted code counts as a failure")
			}
		}
	}
	l.identity.factorErr = refusedBy(apperr.AuthInvalidSecondStep)
	for range 2 {
		expect(t, l.confirmTOTP("203.0.113.7"), http.StatusUnauthorized)
	}
	l.identity.factorErr, l.identity.confirmCode = nil, ""
	// The account is bounded from every address.
	refused := l.confirmTOTP("198.51.100.1")
	expect(t, refused, http.StatusTooManyRequests)
	if refused.Header().Get("Retry-After") != "900" || l.identity.confirmCode != "" {
		t.Fatalf("headers %v, code sent %q", refused.Header(), l.identity.confirmCode)
	}
	l.limiter.clock.Advance(15 * time.Minute)
	expect(t, l.confirmTOTP("198.51.100.1"), http.StatusOK)
	if !strings.Contains(l.line(`"auth.rate_limited"`), `"user_id":"`+account().GetId()+`"`) {
		t.Fatalf("the refusal names no account: %s", l.logs)
	}
	l.noSecretInLogs()
}

// No proof of re-authentication is a code yet. Once one is, its refusals count.
func TestARefusedCodeAtReauthenticationCounts(t *testing.T) {
	l := newLimited(t, 1)
	l.identity.live = map[string]bool{"live": true}
	l.identity.reauthErr = refusedBy(apperr.AuthInvalidSecondStep)
	for range 3 {
		expect(t, l.reauthenticate("203.0.113.7"), http.StatusUnauthorized)
	}
	expect(t, l.reauthenticate("203.0.113.7"), http.StatusTooManyRequests)
	if !strings.Contains(l.line(`"auth.rate_limited"`), `"user_id":"`+account().GetId()+`"`) {
		t.Fatalf("the refusal names no account: %s", l.logs)
	}
}

// As for the login: losing Redis must not stop everybody from signing in.
func TestTheSecondStepPassesWhenTheCountersCannotBeReached(t *testing.T) {
	l := newLimited(t, 1)
	l.limiter.err = errors.New("connection refused")
	l.identity.secondStep = true
	for range 10 {
		expect(t, l.login("ada@example.org", "203.0.113.7"), http.StatusAccepted)
	}
	l.identity.stepErr = refusedBy(apperr.AuthInvalidSecondStep)
	for range 10 {
		expect(t, l.secondStep("203.0.113.7"), http.StatusUnauthorized)
	}
	if !strings.Contains(l.logs.String(), "rate limit not enforced") {
		t.Fatalf("logs = %s", l.logs)
	}
}

func TestGuessingEnrollmentCodesFromOneAddressIsStopped(t *testing.T) {
	routes := map[string]string{
		"/v1/auth/login/enrolment/totp":         startEnrolmentBody,
		"/v1/auth/login/enrolment/totp/confirm": confirmEnrolmentBody,
	}
	for path, body := range routes {
		l := newLimited(t, 1)
		l.identity.stepErr = refusedBy(apperr.AuthInvalidSecondStep)
		for range 3 {
			expect(t, l.send(path, body, "203.0.113.7"), http.StatusUnauthorized)
		}
		l.identity.stepErr = nil
		expect(t, l.send(path, body, "203.0.113.7"), http.StatusTooManyRequests)
		expect(t, l.send(path, body, "198.51.100.1"), http.StatusOK)
		// It has its own counter: the second step of the same address is still open.
		expect(t, l.secondStep("203.0.113.7"), http.StatusOK)
		l.noSecretInLogs()
	}
}

// identity bounds the e-mails of an enrollment: its challenges do not count with those of the second step.
func TestAnEnrollmentChallengeIsNotCountedAsASecondStepOne(t *testing.T) {
	l := newLimited(t, 1)
	l.identity.secondStep, l.identity.enrolment = true, true
	for range 10 {
		expect(t, l.login("ada@example.org", "203.0.113.7"), http.StatusAccepted)
	}
}
