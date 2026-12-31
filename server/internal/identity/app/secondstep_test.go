package app_test

import (
	"context"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/Chezrush/AREA/authkit/secondfactor"
	"github.com/Chezrush/AREA/authkit/secondfactor/recovery"
	"github.com/Chezrush/AREA/authkit/storage"

	"github.com/Chezrush/AREA/server/internal/identity/app"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// enrolled confirms the account, enables TOTP and moves the clock past the step of the
// confirmation. It returns the secret and the recovery codes.
func (f *fixture) enrolled(t *testing.T) (secret string, codes []string) {
	t.Helper()
	ctx := context.Background()
	f.confirmed(t)
	token := f.login(t).Token
	enrolment, err := f.accounts.StartTOTPEnrolment(ctx, token)
	if err != nil {
		t.Fatal(err)
	}
	codes, err = f.accounts.ConfirmTOTPEnrolment(ctx, token, totpCode(t, enrolment.Secret, f.clock.Now()))
	if err != nil {
		t.Fatal(err)
	}
	if err := f.accounts.Logout(ctx, token); err != nil {
		t.Fatal(err)
	}
	f.clock.Advance(time.Minute)
	return enrolment.Secret, codes
}

// challenge gives the right password of an account with a second factor.
func (f *fixture) challenge(t *testing.T) string {
	t.Helper()
	session := f.login(t)
	if session.SecondStep == nil || session.Token != "" {
		t.Fatal("the password alone opened a session")
	}
	return session.SecondStep.Token
}

// wrongCode is a code of no accepted time step.
func (f *fixture) wrongCode(t *testing.T, secret string) string {
	t.Helper()
	return totpCode(t, secret, f.clock.Now().Add(time.Hour))
}

func (f *fixture) pass(challenge, method, code string) (app.Session, error) {
	return f.accounts.CompleteSecondStep(context.Background(), challenge, method, secondfactor.Proof{Code: code})
}

func TestAnAccountWithASecondFactorSignsInInTwoSteps(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	secret, _ := f.enrolled(t)

	first := f.login(t)
	if first.Token != "" || first.SecondStep == nil || !slices.Equal(first.SecondStep.Methods, []string{"totp", "recovery_code"}) ||
		!first.SecondStep.ExpiresAt.Equal(f.clock.Now().Add(5*time.Minute)) {
		t.Fatalf("login = %+v", first.SecondStep)
	}
	if f.count(t, "sessions") != 0 {
		t.Fatal("a session exists before the second step")
	}
	var inClear int
	if err := f.pool.QueryRow(ctx, "SELECT count(*) FROM login_challenges WHERE token_hash = convert_to($1, 'UTF8')", first.SecondStep.Token).Scan(&inClear); err != nil || inClear != 0 {
		t.Fatalf("the challenge is stored in clear (%v)", err)
	}

	code := totpCode(t, secret, f.clock.Now())
	session, err := f.pass(first.SecondStep.Token, "totp", code)
	if err != nil || session.Token == "" || session.Level != 2 || !session.SecondFactorAt.Equal(f.clock.Now()) || session.User.Email != email {
		t.Fatalf("CompleteSecondStep() = level %d, %v", session.Level, err)
	}
	valid, err := f.accounts.ValidateSession(ctx, session.Token)
	if err != nil || valid.Level != 2 || !valid.SecondFactorAt.Equal(f.clock.Now()) {
		t.Fatalf("ValidateSession() = level %d, %v", valid.Level, err)
	}
	// The challenge opens one session.
	_, err = f.pass(first.SecondStep.Token, "totp", totpCode(t, secret, f.clock.Now().Add(30*time.Second)))
	wantCode(t, err, apperr.AuthChallengeExpired)
	// The same code within its time step, with a new challenge.
	_, err = f.pass(f.challenge(t), "totp", code)
	wantCode(t, err, apperr.AuthInvalidSecondStep)
	if f.count(t, "sessions") != 1 {
		t.Fatalf("%d sessions", f.count(t, "sessions"))
	}
	logs := f.logs.String()
	for _, line := range []string{`"second_step.challenged","user_id":"` + session.User.ID.String(), `"second_step.refused","method":"totp","user_id":"` + session.User.ID.String()} {
		if !strings.Contains(logs, line) {
			t.Fatalf("no log line %s", line)
		}
	}
	for _, hidden := range []string{secret, code, first.SecondStep.Token, session.Token} {
		if strings.Contains(logs, hidden) {
			t.Fatal("a secret is in the logs")
		}
	}
}

func TestARecoveryCodeIsASecondStepOnce(t *testing.T) {
	f := newFixture(t)
	_, codes := f.enrolled(t)

	session, err := f.pass(f.challenge(t), "recovery_code", codes[0])
	if err != nil || session.Level != 2 {
		t.Fatalf("CompleteSecondStep() = %v", err)
	}
	var method string
	if err := f.pool.QueryRow(context.Background(), "SELECT second_factor_method FROM sessions").Scan(&method); err != nil || method != "recovery_code" {
		t.Fatalf("method = %q, %v", method, err)
	}
	_, err = f.pass(f.challenge(t), "recovery_code", codes[0])
	wantCode(t, err, apperr.AuthInvalidSecondStep)
}

func TestAChallengeIsBurntAfterFiveAttempts(t *testing.T) {
	f := newFixture(t)
	secret, codes := f.enrolled(t)
	challenge := f.challenge(t)
	for _, attempt := range [][2]string{
		{"totp", f.wrongCode(t, secret)},
		{"totp", "no code"},
		{"recovery_code", "AAAA-AAAA-AAAA-AAAA"},
		{"webauthn", "1"}, // no such method
		{"totp", f.wrongCode(t, secret)},
	} {
		_, err := f.pass(challenge, attempt[0], attempt[1])
		wantCode(t, err, apperr.AuthInvalidSecondStep)
	}
	_, err := f.pass(challenge, "totp", totpCode(t, secret, f.clock.Now()))
	wantCode(t, err, apperr.AuthChallengeExpired)
	_, err = f.pass(challenge, "recovery_code", codes[0])
	wantCode(t, err, apperr.AuthChallengeExpired)
	if f.count(t, "sessions") != 0 {
		t.Fatal("a burnt challenge opened a session")
	}
	// A new password login starts again, and the recovery code was not used up.
	if _, err := f.pass(f.challenge(t), "recovery_code", codes[0]); err != nil {
		t.Fatal(err)
	}
}

func TestAChallengeExpires(t *testing.T) {
	f := newFixture(t)
	secret, _ := f.enrolled(t)
	old := f.challenge(t)
	f.clock.Advance(5 * time.Minute)
	_, err := f.pass(old, "totp", totpCode(t, secret, f.clock.Now()))
	wantCode(t, err, apperr.AuthChallengeExpired)
	_, err = f.pass("unknown", "totp", "000000")
	wantCode(t, err, apperr.AuthChallengeExpired)
	// The next login drops the expired challenge.
	f.challenge(t)
	if f.count(t, "login_challenges") != 1 {
		t.Fatalf("%d challenges", f.count(t, "login_challenges"))
	}
	_, err = f.pass(old, "totp", "")
	wantFields(t, err, "/code validation.required")
}

// Two proofs sent at once on one challenge open one session, and the recovery code of the loser
// stays usable.
func TestAChallengeOpensOneSessionUnderConcurrency(t *testing.T) {
	f := newFixture(t)
	secret, codes := f.enrolled(t)
	challenge := f.challenge(t)
	proofs := [][2]string{{"totp", totpCode(t, secret, f.clock.Now())}, {"recovery_code", codes[0]}, {"recovery_code", codes[1]}}
	var wg sync.WaitGroup
	results := make([]error, len(proofs))
	for i, proof := range proofs {
		wg.Go(func() { _, results[i] = f.pass(challenge, proof[0], proof[1]) })
	}
	wg.Wait()
	opened := 0
	for _, err := range results {
		if err == nil {
			opened++
			continue
		}
		wantCode(t, err, apperr.AuthChallengeExpired)
	}
	if opened != 1 || f.count(t, "sessions") != 1 {
		t.Fatalf("%d sessions opened", opened)
	}
	var used int
	if err := f.pool.QueryRow(context.Background(), "SELECT count(*) FROM recovery_codes WHERE used_at IS NOT NULL").Scan(&used); err != nil || used > 1 {
		t.Fatalf("%d recovery codes used up, %v", used, err)
	}
}

func TestAnAccountWithoutASecondFactorSignsInInOneStep(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	f.confirmed(t)
	session := f.login(t)
	if session.SecondStep != nil || session.Token == "" || session.Level != 1 || f.count(t, "login_challenges") != 0 {
		t.Fatalf("login = level %d", session.Level)
	}
	// A pending enrolment is not a factor.
	if _, err := f.accounts.StartTOTPEnrolment(ctx, session.Token); err != nil {
		t.Fatal(err)
	}
	if f.login(t).SecondStep != nil {
		t.Fatal("a pending enrolment asks for a second step")
	}
}

// An account whose only factor is a passkey is offered it, and never gets a session from its
// password alone.
func TestAPasskeyOnlyAccountStillSignsInInTwoSteps(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	user := f.confirmed(t)
	codes, hashes := recovery.Generate(app.Secrets{})
	passkey := storage.Passkey{
		ID: uuid.NewV7(), UserID: user.ID, RPID: "localhost", CredentialID: []byte("credential"),
		PublicKey: []byte("key"), Transports: []string{}, Name: "key", CreatedAt: f.clock.Now(),
	}
	if _, err := f.store.CreatePasskey(ctx, passkey, hashes); err != nil {
		t.Fatal(err)
	}
	first := f.login(t)
	if first.Token != "" || first.SecondStep == nil || !slices.Equal(first.SecondStep.Methods, []string{"passkey", "recovery_code"}) {
		t.Fatalf("login = %+v", first.SecondStep)
	}
	session, err := f.pass(first.SecondStep.Token, "recovery_code", codes[0])
	if err != nil || session.Level != 2 {
		t.Fatalf("CompleteSecondStep() = %v", err)
	}
	factors, err := f.accounts.Factors(ctx, session.Token)
	if err != nil || !factors.SecondStep || factors.TOTP.Enabled {
		t.Fatalf("Factors() = %+v, %v", factors, err)
	}

	// Even with every code used up.
	if _, err := f.pool.Exec(ctx, "UPDATE recovery_codes SET used_at = now()"); err != nil {
		t.Fatal(err)
	}
	if last := f.login(t); last.Token != "" || last.SecondStep == nil || !slices.Equal(last.SecondStep.Methods, []string{"passkey"}) {
		t.Fatalf("login = %+v", last.SecondStep)
	}
}
