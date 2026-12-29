package app_test

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

const newPassword = "a brand new passphrase"

func (f *fixture) resetToken(t *testing.T) string {
	t.Helper()
	if err := f.accounts.RequestPasswordReset(context.Background(), email, "en"); err != nil {
		t.Fatalf("request: %v", err)
	}
	f.accounts.Wait()
	if len(f.mailer.resets) == 0 {
		t.Fatal("no reset email")
	}
	return f.mailer.resets[len(f.mailer.resets)-1].token
}

func TestAResetClosesTheSessionsAndGivesAPasswordThatSignsIn(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	f.confirmed(t)
	first, second := f.login(t).Token, f.login(t).Token
	token := f.resetToken(t)

	if _, err := f.accounts.ResetPassword(ctx, token, newPassword); err != nil {
		t.Fatalf("reset: %v", err)
	}
	for _, session := range []string{first, second} {
		_, err := f.accounts.ValidateSession(ctx, session)
		wantCode(t, err, apperr.AuthUnauthenticated)
	}
	if _, err := f.accounts.Login(ctx, email, newPassword, false); err != nil {
		t.Fatalf("login: %v", err)
	}
	_, err := f.accounts.ResetPassword(ctx, token, newPassword)
	wantCode(t, err, apperr.AuthInvalidResetToken)
	_, err = f.accounts.ResetPassword(ctx, f.resetToken(t), "short")
	wantFields(t, err, "/password validation.too_short")

	logs := f.logs.String()
	for _, private := range []string{email, strings.ToLower(email), password, newPassword, token} {
		if strings.Contains(logs, private) {
			t.Errorf("the log holds %q: %s", private, logs)
		}
	}
}

// The second factor is what a mailbox alone must not get past.
func TestAResetKeepsTheSecondStep(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	f.enrolled(t)
	pending := f.challenge(t)

	if _, err := f.accounts.ResetPassword(ctx, f.resetToken(t), newPassword); err != nil {
		t.Fatalf("reset: %v", err)
	}
	_, err := f.pass(pending, "totp", "000000")
	wantCode(t, err, apperr.AuthChallengeExpired)
	session, err := f.accounts.Login(ctx, email, newPassword, false)
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	if session.SecondStep == nil || session.Token != "" {
		t.Fatal("the new password alone opened a session")
	}
}

func TestAResetClosesTheBackOfficeSessionsAndSignIns(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	f.grant(t, f.confirmed(t))
	_, secret, _ := f.enrollStaff(t)
	challenge := func() string {
		t.Helper()
		f.clock.Advance(time.Minute)
		session, err := f.accounts.Login(ctx, email, password, true)
		if err != nil || session.SecondStep == nil {
			t.Fatalf("login: %v", err)
		}
		return session.SecondStep.Token
	}
	session, err := f.pass(challenge(), "totp", totpCode(t, secret, f.clock.Now()))
	if err != nil || !session.BackOffice {
		t.Fatalf("CompleteSecondStep() = %v", err)
	}
	pending := challenge()

	if _, err := f.accounts.ResetPassword(ctx, f.resetToken(t), newPassword); err != nil {
		t.Fatalf("reset: %v", err)
	}
	_, err = f.accounts.ValidateSession(ctx, session.Token)
	wantCode(t, err, apperr.AuthUnauthenticated)
	f.clock.Advance(time.Minute)
	_, err = f.pass(pending, "totp", totpCode(t, secret, f.clock.Now()))
	wantCode(t, err, apperr.AuthChallengeExpired)
}
