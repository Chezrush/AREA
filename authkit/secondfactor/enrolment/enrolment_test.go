package enrolment_test

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"log/slog"
	"regexp"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/pquerna/otp/totp"

	"github.com/Chezrush/AREA/authkit/internal/pgtest"
	"github.com/Chezrush/AREA/authkit/principal"
	"github.com/Chezrush/AREA/authkit/secondfactor/enrolment"
	authtotp "github.com/Chezrush/AREA/authkit/secondfactor/totp"
	"github.com/Chezrush/AREA/authkit/session"
	"github.com/Chezrush/AREA/authkit/storage"
	"github.com/Chezrush/AREA/authkit/storage/postgres"
)

type secrets struct{}

func (s secrets) NewToken() string { return base64.RawURLEncoding.EncodeToString(s.RandomBytes(32)) }

func (secrets) HashToken(value string) []byte {
	sum := sha256.Sum256([]byte(value))
	return sum[:]
}

func (secrets) RandomBytes(n int) []byte {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return b
}

// plain seals nothing: the sealing is tested with TOTP.
type plain struct{}

func (plain) Seal(plaintext, _ []byte) []byte       { return plaintext }
func (plain) Open(sealed, _ []byte) ([]byte, error) { return sealed, nil }
func (plain) KeyID() string                         { return "test" }

type clock struct{ now time.Time }

func (c *clock) Now() time.Time { return c.now }

type mailer struct {
	codes []string
	err   error
}

func (m *mailer) SendEnrolmentCode(_ context.Context, _, _, code string) error {
	if m.err != nil {
		return m.err
	}
	m.codes = append(m.codes, code)
	return nil
}

func (m *mailer) last() string { return m.codes[len(m.codes)-1] }

type fixture struct {
	store      *postgres.Store
	sessions   *session.Sessions
	enrolments *enrolment.Enrolments
	mailer     *mailer
	clock      *clock
	user       storage.User
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	ctx := context.Background()
	f := &fixture{
		store:  postgres.New(pgtest.NewMigratedPool(t)),
		mailer: &mailer{},
		clock:  &clock{time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)},
	}
	var err error
	f.user, err = f.store.CreateAccount(ctx, storage.NewAccount{
		ID: uuid.NewV7(), Email: "ada@example.org", PasswordHash: "hash", ConfirmationID: uuid.NewV7(),
		TokenHash: secrets{}.HashToken("t"), TokenExpiresAt: f.clock.now.Add(time.Hour), CreatedAt: f.clock.now,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.store.GrantRole(ctx, storage.StaffRole{UserID: f.user.ID, Role: principal.Support, GrantedAt: f.clock.now}); err != nil {
		t.Fatal(err)
	}
	logger := slog.New(slog.DiscardHandler)
	f.sessions = session.New(f.store, secrets{}, f.clock, session.Settings{
		User:       session.Lifetimes{Idle: time.Hour, Max: time.Hour},
		BackOffice: session.Lifetimes{Idle: time.Minute, Max: time.Hour},
	})
	authenticator := authtotp.New(f.store, plain{}, secrets{}, f.clock, "AREA", logger)
	f.enrolments = enrolment.New(f.store, authenticator, f.sessions, secrets{}, f.mailer, f.clock, time.Second, logger)
	return f
}

// start signs in again once a new code can be sent.
func (f *fixture) start(t *testing.T) string {
	t.Helper()
	f.clock.now = f.clock.now.Add(enrolment.MinDelay)
	challenge, err := f.enrolments.Start(context.Background(), f.user, false)
	if err != nil {
		t.Fatal(err)
	}
	return challenge.Token
}

func (f *fixture) totpCode(t *testing.T, secret string) string {
	t.Helper()
	code, err := totp.GenerateCode(secret, f.clock.now)
	if err != nil {
		t.Fatal(err)
	}
	return code
}

// wrong is a code of six digits other than code.
func wrong(code string) string {
	if code == "000000" {
		return "000001"
	}
	return "000000"
}

func want(t *testing.T, err, target error) {
	t.Helper()
	if !errors.Is(err, target) {
		t.Fatalf("err = %v, want %v", err, target)
	}
}

func (f *fixture) required(t *testing.T) bool {
	t.Helper()
	required, err := f.enrolments.Required(context.Background(), f.user.ID)
	if err != nil {
		t.Fatal(err)
	}
	return required
}

func TestTheEnrollmentGoesFromTheEmailCodeToTheSession(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	if !f.required(t) {
		t.Fatal("a staff member without TOTP gets a session")
	}
	token := f.start(t)
	if !regexp.MustCompile(`^[0-9]{6}$`).MatchString(f.mailer.last()) {
		t.Fatalf("code = %q", f.mailer.last())
	}
	_, err := f.enrolments.Confirm(ctx, token, "000000")
	want(t, err, enrolment.ErrNotStarted)
	_, err = f.enrolments.Begin(ctx, token, wrong(f.mailer.last()))
	want(t, err, enrolment.ErrWrongCode)

	started, err := f.enrolments.Begin(ctx, token, f.mailer.last())
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.enrolments.Begin(ctx, token, f.mailer.last())
	want(t, err, enrolment.ErrExpired) // a used code
	_, err = f.enrolments.Confirm(ctx, token, "abc")
	want(t, err, authtotp.ErrInvalidCode)

	done, err := f.enrolments.Confirm(ctx, token, f.totpCode(t, started.Secret))
	if err != nil || len(done.RecoveryCodes) != 10 {
		t.Fatalf("Confirm() = %d codes, %v", len(done.RecoveryCodes), err)
	}
	live, err := f.sessions.Validate(ctx, done.Token)
	if err != nil || live.Level != session.TwoSteps || live.SecondFactor.Method != session.TOTP {
		t.Fatalf("Validate() = %+v, %v", live, err)
	}
	if f.required(t) {
		t.Fatal("enrolled, yet asked to enroll")
	}
	_, err = f.enrolments.Confirm(ctx, token, f.totpCode(t, started.Secret))
	want(t, err, enrolment.ErrExpired)
}

// Five codes tried lock the account, whatever the number of challenges, and the lock ends.
func TestTheAttemptsOnTheEmailCodeAreBoundedPerAccount(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	for range 2 {
		token := f.start(t)
		for range 2 {
			_, err := f.enrolments.Begin(ctx, token, wrong(f.mailer.last()))
			want(t, err, enrolment.ErrWrongCode)
		}
	}
	token := f.start(t)
	_, err := f.enrolments.Begin(ctx, token, wrong(f.mailer.last()))
	want(t, err, enrolment.ErrWrongCode)
	_, err = f.enrolments.Begin(ctx, token, f.mailer.last())
	want(t, err, enrolment.ErrExpired)
	sent := len(f.mailer.codes)
	_, err = f.enrolments.Start(ctx, f.user, false)
	want(t, err, enrolment.ErrHeld)
	if len(f.mailer.codes) != sent {
		t.Fatal("a code was sent to a locked account")
	}

	f.clock.now = f.clock.now.Add(enrolment.Lifetime)
	if _, err := f.enrolments.Begin(ctx, f.start(t), f.mailer.last()); err != nil {
		t.Fatal(err)
	}
}

func TestAChallengeExpiresAndIsReplaced(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	old := f.start(t)
	oldCode := f.mailer.last()
	f.clock.now = f.clock.now.Add(enrolment.Lifetime)
	_, err := f.enrolments.Begin(ctx, old, oldCode)
	want(t, err, enrolment.ErrExpired)

	replaced := f.start(t)
	replacedCode := f.mailer.last()
	token := f.start(t)
	_, err = f.enrolments.Begin(ctx, replaced, replacedCode)
	want(t, err, enrolment.ErrExpired)
	if _, err := f.enrolments.Begin(ctx, token, f.mailer.last()); err != nil {
		t.Fatal(err)
	}
	f.clock.now = f.clock.now.Add(enrolment.Lifetime)
	_, err = f.enrolments.Confirm(ctx, token, "000000")
	want(t, err, enrolment.ErrExpired)
	for _, unknown := range []string{"", "unknown"} {
		_, err = f.enrolments.Confirm(ctx, unknown, "000000")
		want(t, err, enrolment.ErrExpired)
	}
}

func TestACodeIsAcceptedOnceUnderConcurrency(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	token := f.start(t)
	var wg sync.WaitGroup
	results := make([]error, enrolment.MaxAttempts)
	for i := range results {
		wg.Go(func() { _, results[i] = f.enrolments.Begin(ctx, token, f.mailer.last()) })
	}
	wg.Wait()
	accepted := 0
	for _, err := range results {
		if err == nil {
			accepted++
			continue
		}
		want(t, err, enrolment.ErrExpired)
	}
	if accepted != 1 {
		t.Fatalf("the code was accepted %d times", accepted)
	}
}

func TestAnUnsentCodeIsReported(t *testing.T) {
	f := newFixture(t)
	f.mailer.err = errors.New("mail: connect: refused")
	_, err := f.enrolments.Start(context.Background(), f.user, false)
	want(t, err, enrolment.ErrCodeNotSent)
}

// held returns for how long a new code is refused.
func (f *fixture) held(t *testing.T) time.Duration {
	t.Helper()
	sent := len(f.mailer.codes)
	_, err := f.enrolments.Start(context.Background(), f.user, false)
	refused, ok := errors.AsType[enrolment.HeldError](err)
	if !ok || len(f.mailer.codes) != sent {
		t.Fatalf("err = %v, want no code and a HeldError", err)
	}
	return refused.RetryAfter
}

func TestTheCodesSentToAnAccountAreBounded(t *testing.T) {
	f := newFixture(t)
	first := f.clock.now.Add(enrolment.MinDelay)
	for range enrolment.MaxSends {
		f.start(t)
		if wait := f.held(t); wait < enrolment.MinDelay {
			t.Fatalf("retry after %s", wait)
		}
	}
	f.clock.now = f.clock.now.Add(enrolment.MinDelay)
	if wait := f.held(t); wait != first.Add(enrolment.SendWindow).Sub(f.clock.now) {
		t.Fatalf("retry after %s", wait)
	}
	f.clock.now = first.Add(enrolment.SendWindow)
	f.start(t)
}

func TestAnAcceptedCodeKeepsItsChallenge(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	token := f.start(t)
	started, err := f.enrolments.Begin(ctx, token, f.mailer.last())
	if err != nil {
		t.Fatal(err)
	}
	f.clock.now = f.clock.now.Add(enrolment.MinDelay)
	if wait := f.held(t); wait != enrolment.Lifetime-enrolment.MinDelay {
		t.Fatalf("retry after %s", wait)
	}
	if _, err := f.enrolments.Confirm(ctx, token, f.totpCode(t, started.Secret)); err != nil {
		t.Fatal(err)
	}
}

// enroll goes through the enrollment and returns the token of its session.
func (f *fixture) enroll(t *testing.T) string {
	t.Helper()
	ctx := context.Background()
	token := f.start(t)
	started, err := f.enrolments.Begin(ctx, token, f.mailer.last())
	if err != nil {
		t.Fatal(err)
	}
	done, err := f.enrolments.Confirm(ctx, token, f.totpCode(t, started.Secret))
	if err != nil {
		t.Fatal(err)
	}
	return done.Token
}

func TestNoFormerSessionSurvivesAnEnrollment(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	former := f.enroll(t)
	// The factor goes without a word to the sessions: the next enrollment must not revive them.
	if err := f.store.DeleteTOTP(ctx, f.user.ID, f.clock.now); err != nil {
		t.Fatal(err)
	}
	current := f.enroll(t)
	if _, err := f.sessions.Validate(ctx, former); !errors.Is(err, session.ErrNoSession) {
		t.Fatalf("the former session: %v", err)
	}
	if _, err := f.sessions.Validate(ctx, current); err != nil {
		t.Fatal(err)
	}
}

func TestAnEnrollmentOfTheBackOfficeGivesItsKindOfSession(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	begin := func() (string, string) {
		t.Helper()
		f.clock.now = f.clock.now.Add(enrolment.MinDelay)
		challenge, err := f.enrolments.Start(ctx, f.user, true)
		if err != nil {
			t.Fatal(err)
		}
		started, err := f.enrolments.Begin(ctx, challenge.Token, f.mailer.last())
		if err != nil {
			t.Fatal(err)
		}
		return challenge.Token, started.Secret
	}

	token, secret := begin()
	done, err := f.enrolments.Confirm(ctx, token, f.totpCode(t, secret))
	if err != nil || !done.BackOffice {
		t.Fatalf("Confirm() = %v, %v", done.BackOffice, err)
	}
	if live, err := f.sessions.Validate(ctx, done.Token); err != nil || !live.BackOffice || live.Level != session.TwoSteps {
		t.Fatalf("Validate() = %+v, %v", live, err)
	}

	// The role goes during the enrollment.
	if err := f.store.DeleteTOTP(ctx, f.user.ID, f.clock.now); err != nil {
		t.Fatal(err)
	}
	f.clock.now = f.clock.now.Add(enrolment.SendWindow)
	token, secret = begin()
	if err := f.store.RemoveRole(ctx, f.user.ID, principal.Support); err != nil {
		t.Fatal(err)
	}
	_, err = f.enrolments.Confirm(ctx, token, f.totpCode(t, secret))
	want(t, err, enrolment.ErrExpired)
	// The refusal enabled nothing.
	enabled, err := f.store.HasSecondFactor(ctx, f.user.ID)
	if err != nil || enabled {
		t.Fatalf("HasSecondFactor() = %v, %v", enabled, err)
	}
	if codes, err := f.store.CountRecoveryCodes(ctx, f.user.ID); err != nil || codes != 0 {
		t.Fatalf("%d recovery codes, %v", codes, err)
	}
}
