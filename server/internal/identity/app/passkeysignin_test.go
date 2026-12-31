package app_test

import (
	"context"
	"testing"
	"time"

	"github.com/Chezrush/AREA/authkit/secondfactor"

	"github.com/Chezrush/AREA/server/internal/identity/app"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// withPasskey gives the account of token a passkey and returns the key that holds it.
func (f *fixture) withPasskey(t *testing.T, token, id string, counter uint32) *virtualKey {
	t.Helper()
	ctx := context.Background()
	ceremony, err := f.accounts.BeginPasskeyRegistration(ctx, token)
	if err != nil {
		t.Fatal(err)
	}
	key := newVirtualKey(t, id)
	key.counter = counter
	if _, err := f.accounts.RegisterPasskey(ctx, token, "Key", key.create(t, ceremony.Options, origin)); err != nil {
		t.Fatal(err)
	}
	return key
}

// options begins the passkey step of a challenge.
func (f *fixture) options(t *testing.T, challenge string) []byte {
	t.Helper()
	ceremony, err := f.accounts.BeginPasskeySecondStep(context.Background(), challenge)
	if err != nil {
		t.Fatal(err)
	}
	return ceremony.Options
}

func (f *fixture) passKey(challenge string, assertion []byte) (app.Session, error) {
	return f.accounts.CompleteSecondStep(context.Background(), challenge, "passkey", secondfactor.Proof{Assertion: assertion})
}

func TestAPasskeyAloneSignsInWithNoRecoveryCodeLeft(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	f.confirmed(t)
	key := f.withPasskey(t, f.login(t).Token, "credential-1", 1)
	if _, err := f.pool.Exec(ctx, "DELETE FROM recovery_codes"); err != nil {
		t.Fatal(err)
	}

	first := f.login(t)
	if first.SecondStep == nil || first.Token != "" || len(first.SecondStep.Methods) != 1 || first.SecondStep.Methods[0] != "passkey" {
		t.Fatalf("login = %+v", first.SecondStep)
	}
	challenge := first.SecondStep.Token
	// Asking for the options is not an attempt.
	for range secondfactor.MaxAttempts {
		f.options(t, challenge)
	}
	key.counter = 2
	session, err := f.passKey(challenge, key.get(t, f.options(t, challenge)))
	if err != nil || session.Token == "" || session.Level != 2 {
		t.Fatalf("CompleteSecondStep() = level %d, %v", session.Level, err)
	}
	var method string
	var counter int
	var used bool
	if err := f.pool.QueryRow(ctx, "SELECT s.second_factor_method, c.sign_count, c.last_used_at IS NOT NULL FROM sessions s, webauthn_credentials c WHERE s.aal = 2").Scan(&method, &counter, &used); err != nil {
		t.Fatal(err)
	}
	if method != "passkey" || counter != 2 || !used {
		t.Fatalf("method %q, counter %d, used %t", method, counter, used)
	}
	_, err = f.accounts.BeginPasskeySecondStep(ctx, challenge)
	wantCode(t, err, apperr.AuthChallengeExpired)
}

func TestARefusedPasskeyOpensNothing(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	f.confirmed(t)
	token := f.login(t).Token
	key := f.withPasskey(t, token, "credential-1", 10)
	stranger := newVirtualKey(t, "credential-2")
	stranger.handle = key.handle
	sessions := f.count(t, "sessions")

	_, err := f.accounts.BeginPasskeySecondStep(ctx, "unknown")
	wantCode(t, err, apperr.AuthChallengeExpired)

	challenge := f.challenge(t)
	_, err = f.passKey(challenge, nil)
	wantFields(t, err, "/credential validation.required")

	// No ceremony has begun.
	key.counter = 11
	_, err = f.passKey(challenge, []byte(`{}`))
	wantCode(t, err, apperr.AuthInvalidSecondStep)

	// The assertion of another challenge.
	old := key.get(t, f.options(t, challenge))
	other := f.challenge(t)
	f.options(t, other)
	_, err = f.passKey(other, old)
	wantCode(t, err, apperr.AuthInvalidSecondStep)

	// A key that is not one of the account.
	_, err = f.passKey(challenge, stranger.get(t, f.options(t, challenge)))
	wantCode(t, err, apperr.AuthInvalidSecondStep)

	// A counter that goes backwards.
	key.counter = 9
	_, err = f.passKey(challenge, key.get(t, f.options(t, challenge)))
	wantCode(t, err, apperr.AuthInvalidSecondStep)

	if got := f.count(t, "sessions"); got != sessions {
		t.Fatalf("%d sessions, want %d", got, sessions)
	}
}

func TestAnAccountWithoutPasskeyHasNoPasskeyOptions(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	f.enrolled(t)

	_, err := f.accounts.BeginPasskeySecondStep(ctx, f.challenge(t))
	wantCode(t, err, apperr.AuthInvalidSecondStep)
}

func TestAPasskeyReauthenticates(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	f.confirmed(t)
	token := f.login(t).Token

	_, err := f.accounts.BeginPasskeyReauthentication(ctx, "unknown")
	wantCode(t, err, apperr.AuthUnauthenticated)
	_, err = f.accounts.BeginPasskeyReauthentication(ctx, token)
	wantCode(t, err, apperr.AuthFactorNotEnabled)

	key := f.withPasskey(t, token, "credential-1", 0)
	f.clock.Advance(reauthWindow)
	begin := func() []byte {
		t.Helper()
		ceremony, err := f.accounts.BeginPasskeyReauthentication(ctx, token)
		if err != nil {
			t.Fatal(err)
		}
		return ceremony.Options
	}
	_, err = f.accounts.ReauthenticateWithPasskey(ctx, token, nil)
	wantFields(t, err, "/credential validation.required")
	old := key.get(t, begin())
	begin()
	_, err = f.accounts.ReauthenticateWithPasskey(ctx, token, old)
	wantCode(t, err, apperr.AuthInvalidSecondStep)
	_, err = f.accounts.BeginPasskeyRegistration(ctx, token)
	wantCode(t, err, apperr.AuthReauthenticationRequired)

	until, err := f.accounts.ReauthenticateWithPasskey(ctx, token, key.get(t, begin()))
	if err != nil || !until.After(f.clock.Now().Add(reauthWindow-time.Second)) {
		t.Fatalf("ReauthenticateWithPasskey() = %v, %v", until, err)
	}
	if _, err := f.accounts.BeginPasskeyRegistration(ctx, token); err != nil {
		t.Fatal(err)
	}
}

// A member of the staff without a confirmed TOTP enrolls one: a passkey opens nothing, whether the
// challenge is older than that state or not.
func TestAStaffPasskeyNeedsAConfirmedTOTP(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	secret, _ := f.enrolled(t)
	session, err := f.pass(f.challenge(t), "totp", totpCode(t, secret, f.clock.Now()))
	if err != nil {
		t.Fatal(err)
	}
	// The role removes what was registered before: the passkey is added by a member of the staff.
	if _, err := f.pool.Exec(ctx, "INSERT INTO staff_roles (user_id, role, granted_at) SELECT id, 'support', now() FROM users"); err != nil {
		t.Fatal(err)
	}
	key := f.withPasskey(t, session.Token, "credential-1", 1)
	challenge := f.challenge(t)
	key.counter = 2
	assertion := key.get(t, f.options(t, challenge))

	if _, err := f.pool.Exec(ctx, "UPDATE totp_credentials SET confirmed_at = NULL"); err != nil {
		t.Fatal(err)
	}
	_, err = f.passKey(challenge, assertion)
	wantCode(t, err, apperr.AuthInvalidSecondStep)
	_, err = f.accounts.BeginPasskeySecondStep(ctx, challenge)
	wantCode(t, err, apperr.AuthInvalidSecondStep)

	first := f.login(t)
	if first.Token != "" || !first.EnrolmentRequired || len(first.SecondStep.Methods) != 0 {
		t.Fatalf("login = %+v", first)
	}
	// The challenge of an enrollment takes no passkey.
	_, err = f.accounts.BeginPasskeySecondStep(ctx, first.SecondStep.Token)
	wantCode(t, err, apperr.AuthChallengeExpired)
	// Its former sessions do not count, a passkey does not prove them again.
	_, err = f.accounts.BeginPasskeyReauthentication(ctx, session.Token)
	wantCode(t, err, apperr.AuthUnauthenticated)
	_, err = f.accounts.ReauthenticateWithPasskey(ctx, session.Token, assertion)
	wantCode(t, err, apperr.AuthUnauthenticated)
}
