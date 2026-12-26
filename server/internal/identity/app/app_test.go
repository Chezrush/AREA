package app_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Chezrush/AREA/server/internal/identity/app"
	"github.com/Chezrush/AREA/server/internal/identity/store"
	"github.com/Chezrush/AREA/server/internal/identity/store/migrations"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/clock"
	"github.com/Chezrush/AREA/server/internal/platform/crypto"
	"github.com/Chezrush/AREA/server/internal/platform/migrate"
	"github.com/Chezrush/AREA/server/internal/platform/pgtest"
)

const (
	email      = "Ada@Example.org"
	password   = "correct horse battery"
	ttl        = 24 * time.Hour
	sessionTTL = 7 * 24 * time.Hour
	timeout    = 5 * time.Second
)

type sent struct{ to, locale, token string }

// mailer records the confirmation emails. It fails with err, and waits for
// release when it is set.
type mailer struct {
	mu      sync.Mutex
	sent    []sent
	err     error
	started chan struct{}
	release chan struct{}
	calls   atomic.Int32
}

func (m *mailer) SendConfirmation(_ context.Context, to, locale, token string) error {
	// Only the first email waits: a second one fails the test instead of blocking it.
	if m.release != nil && m.calls.Add(1) == 1 {
		m.started <- struct{}{}
		<-m.release
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.err != nil {
		return m.err
	}
	m.sent = append(m.sent, sent{to, locale, token})
	return nil
}

type fixture struct {
	accounts *app.Accounts
	store    *store.Store
	pool     *pgxpool.Pool
	mailer   *mailer
	clock    *clock.Fake
	logs     *bytes.Buffer
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	ctx := context.Background()
	url := pgtest.NewURL(t)
	if err := migrate.Up(ctx, url, migrations.FS, slog.New(slog.DiscardHandler)); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	f := &fixture{
		store:  store.New(pool),
		pool:   pool,
		mailer: &mailer{},
		clock:  clock.NewFake(time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)),
		logs:   &bytes.Buffer{},
	}
	f.accounts = f.on(f.store)
	return f
}

// on returns the use cases of the fixture on another store.
func (f *fixture) on(s app.Store) *app.Accounts {
	return app.New(s, f.mailer, f.clock, app.Settings{SessionTTL: sessionTTL, ConfirmationTTL: ttl, SendTimeout: timeout, HashConcurrency: 4},
		slog.New(slog.NewJSONHandler(f.logs, nil)))
}

// faultyStore fails where a test asks it to.
type faultyStore struct {
	app.Store
	removeErr, completeErr error
	misses                 int // reads that do not see the account yet
}

func (s *faultyStore) Account(ctx context.Context, email string) (app.Account, error) {
	if s.misses > 0 {
		s.misses--
		return app.Account{}, app.ErrNotFound
	}
	return s.Store.Account(ctx, email)
}

func (s *faultyStore) RemoveUnconfirmed(ctx context.Context, id uuid.UUID) error {
	if s.removeErr != nil {
		return s.removeErr
	}
	return s.Store.RemoveUnconfirmed(ctx, id)
}

func (s *faultyStore) CompleteRegistration(ctx context.Context, id uuid.UUID, now time.Time) error {
	if s.completeErr != nil {
		return s.completeErr
	}
	return s.Store.CompleteRegistration(ctx, id, now)
}

func (f *fixture) register(t *testing.T, r app.Registration) app.User {
	t.Helper()
	user, err := f.accounts.Register(context.Background(), r)
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	return user
}

func (f *fixture) count(t *testing.T, table string) int {
	t.Helper()
	var n int
	// table is a constant of the tests.
	if err := f.pool.QueryRow(context.Background(), "SELECT count(*) FROM "+table).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func wantCode(t *testing.T, err error, code apperr.Code) {
	t.Helper()
	var e *apperr.Error
	if !errors.As(err, &e) || e.Code != code {
		t.Fatalf("err = %v, want the code %s", err, code)
	}
}

func wantFields(t *testing.T, err error, want ...string) {
	t.Helper()
	wantCode(t, err, apperr.RequestValidationFailed)
	var e *apperr.Error
	errors.As(err, &e)
	got := make([]string, len(e.Fields))
	for i, field := range e.Fields {
		got[i] = field.Pointer + " " + string(field.Code)
	}
	if strings.Join(got, ", ") != strings.Join(want, ", ") {
		t.Fatalf("fields = %v, want %v", got, want)
	}
}

func request() app.Registration {
	return app.Registration{Email: email, Password: password, Locale: "fr"}
}

func TestRegisterStoresOnlyHashesAndSendsTheToken(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	user := f.register(t, request())

	if user.Email != email || user.Confirmed || !user.CreatedAt.Equal(f.clock.Now()) || user.ID.String() == "" {
		t.Fatalf("user = %+v", user)
	}
	if len(f.mailer.sent) != 1 || f.mailer.sent[0].to != email || f.mailer.sent[0].locale != "fr" {
		t.Fatalf("sent = %+v", f.mailer.sent)
	}
	var passwordHash string
	var tokenHash []byte
	err := f.pool.QueryRow(ctx, `SELECT u.password_hash, c.token_hash FROM users u JOIN email_confirmations c ON c.user_id = u.id`).Scan(&passwordHash, &tokenHash)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(passwordHash, "$argon2id$") || strings.Contains(passwordHash, password) {
		t.Fatalf("password_hash = %q, want an argon2id hash", passwordHash)
	}
	if !bytes.Equal(tokenHash, crypto.HashToken(f.mailer.sent[0].token)) {
		t.Fatal("the stored token is not the SHA-256 of the one sent")
	}
}

func TestRegisterRefusesInvalidValues(t *testing.T) {
	tests := map[string]struct {
		email, password string
		want            []string
	}{
		"nothing":        {"", "", []string{"/email validation.required", "/password validation.required"}},
		"no at sign":     {"ada", password, []string{"/email validation.format"}},
		"display name":   {"Ada <ada@example.org>", password, []string{"/email validation.format"}},
		"header in it":   {"ada@example.org\r\nBcc: x@example.org", password, []string{"/email validation.format"}},
		"not ASCII":      {"adé@example.org", password, []string{"/email validation.format"}},
		"long email":     {strings.Repeat("a", 250) + "@example.org", password, []string{"/email validation.too_long"}},
		"short password": {email, "elevenchars", []string{"/password validation.too_short"}},
		"long password":  {email, strings.Repeat("a", 129), []string{"/password validation.too_long"}},
	}
	f := newFixture(t)
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := f.accounts.Register(context.Background(), app.Registration{Email: tt.email, Password: tt.password})
			wantFields(t, err, tt.want...)
		})
	}
	if f.count(t, "users") != 0 || len(f.mailer.sent) != 0 {
		t.Fatal("an invalid request left an account or an email")
	}
	// Lengths are in characters, not in bytes.
	f.register(t, app.Registration{Email: email, Password: strings.Repeat("é", 12)})
}

func TestOneAccountPerAddressWhateverItsCase(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	f.register(t, request())
	f.register(t, app.Registration{Email: "ada@example.ORG", Password: password})
	if f.count(t, "users") != 1 {
		t.Fatalf("%d users for one address", f.count(t, "users"))
	}
	if err := f.accounts.ConfirmEmail(ctx, f.mailer.sent[1].token, password); err != nil {
		t.Fatalf("confirm: %v", err)
	}
	_, err := f.accounts.Register(ctx, request())
	wantFields(t, err, "/email auth.email_taken")
}

func TestOnlyAConfirmedAccountKeepsItsAddress(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	first := f.register(t, request())
	f.clock.Advance(ttl)

	second := f.register(t, app.Registration{Email: email, Password: "another password"})
	if second.ID == first.ID || f.count(t, "users") != 1 {
		t.Fatalf("the abandoned account is still there: %d users", f.count(t, "users"))
	}
	wantCode(t, f.accounts.ConfirmEmail(ctx, f.mailer.sent[0].token, password), apperr.AuthInvalidConfirmationToken)

	if err := f.accounts.ConfirmEmail(ctx, f.mailer.sent[1].token, "another password"); err != nil {
		t.Fatalf("confirm: %v", err)
	}
	f.clock.Advance(365 * 24 * time.Hour)
	_, err := f.accounts.Register(ctx, request())
	wantFields(t, err, "/email auth.email_taken")
}

func TestConfirmEmailAsksForThePasswordOfTheRegistration(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	f.register(t, request())
	token := f.mailer.sent[0].token

	wantFields(t, f.accounts.ConfirmEmail(ctx, token, ""), "/password validation.required")
	wantFields(t, f.accounts.ConfirmEmail(ctx, token, strings.Repeat("a", 129)), "/password validation.too_long")
	wantFields(t, f.accounts.ConfirmEmail(ctx, token, "not the password"), "/password auth.invalid_credentials")
	if err := f.accounts.ConfirmEmail(ctx, token, password); err != nil {
		t.Fatalf("confirm after a wrong password: %v", err)
	}
}

func TestANewRegistrationReplacesAPendingOne(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	f.register(t, app.Registration{Email: email, Password: "another password"})
	f.register(t, request())
	if f.count(t, "users") != 1 {
		t.Fatalf("%d users, want the last one only", f.count(t, "users"))
	}

	wantCode(t, f.accounts.ConfirmEmail(ctx, f.mailer.sent[0].token, "another password"), apperr.AuthInvalidConfirmationToken)
	wantFields(t, f.accounts.ConfirmEmail(ctx, f.mailer.sent[1].token, "another password"), "/password auth.invalid_credentials")
	if err := f.accounts.ConfirmEmail(ctx, f.mailer.sent[1].token, password); err != nil {
		t.Fatalf("confirm: %v", err)
	}
}

// The retry of an old request arrives after another registration has replaced its account: the key
// went with the account, so it registers again.
func TestAnIdempotencyKeyGoesWithTheReplacedAccount(t *testing.T) {
	f := newFixture(t)
	old := request()
	old.IdempotencyKey = "key-1"
	first := f.register(t, old)
	newer := request()
	newer.IdempotencyKey = "key-2"
	f.register(t, newer)

	if again := f.register(t, old); again.ID == first.ID || f.count(t, "users") != 1 || len(f.mailer.sent) != 3 {
		t.Fatalf("user %v, %d users, %d emails", again, f.count(t, "users"), len(f.mailer.sent))
	}
}

func TestARequestThatLosesTheRaceReplacesAFinishedPendingWinner(t *testing.T) {
	f := newFixture(t)
	first := f.register(t, request())

	second, err := f.on(&faultyStore{Store: f.store, misses: 1}).Register(context.Background(), request())
	if err != nil || second.ID == first.ID || f.count(t, "users") != 1 {
		t.Fatalf("second = %v, %v, %d users", second, err, f.count(t, "users"))
	}
}

// replacingStore registers the address again once the password of a confirmation has been read.
type replacingStore struct {
	app.Store
	replace func()
}

func (s replacingStore) ConfirmationPasswordHash(ctx context.Context, tokenHash []byte, now time.Time) (string, error) {
	hash, err := s.Store.ConfirmationPasswordHash(ctx, tokenHash, now)
	s.replace()
	return hash, err
}

func TestAnAccountReplacedDuringItsConfirmationIsNotConfirmed(t *testing.T) {
	f := newFixture(t)
	f.register(t, request())
	accounts := f.on(replacingStore{Store: f.store, replace: func() { f.register(t, request()) }})

	err := accounts.ConfirmEmail(context.Background(), f.mailer.sent[0].token, password)
	wantCode(t, err, apperr.AuthInvalidConfirmationToken)
	if err := f.accounts.ConfirmEmail(context.Background(), f.mailer.sent[1].token, password); err != nil {
		t.Fatalf("confirm the replacement: %v", err)
	}
}

func TestConfirmEmailWorksOnceAndUntilExpiry(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	f.register(t, request())
	token := f.mailer.sent[0].token

	for _, bad := range []string{"", "unknown", strings.Repeat("a", 257)} {
		wantCode(t, f.accounts.ConfirmEmail(ctx, bad, password), apperr.AuthInvalidConfirmationToken)
	}
	f.clock.Advance(ttl - time.Second)
	if err := f.accounts.ConfirmEmail(ctx, token, password); err != nil {
		t.Fatalf("confirm: %v", err)
	}
	wantCode(t, f.accounts.ConfirmEmail(ctx, token, password), apperr.AuthInvalidConfirmationToken)

	other := request()
	other.Email = "grace@example.org"
	f.register(t, other)
	f.clock.Advance(ttl)
	wantCode(t, f.accounts.ConfirmEmail(ctx, f.mailer.sent[1].token, password), apperr.AuthInvalidConfirmationToken)
}

func TestIdempotencyKeyReturnsTheFirstResponse(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	r := request()
	r.IdempotencyKey = "key-1"
	first := f.register(t, r)

	again := r
	again.Email = "ADA@example.org"
	if got := f.register(t, again); got != first {
		t.Fatalf("replay = %+v, want %+v", got, first)
	}
	// The first response, even once the account is confirmed and much later.
	if err := f.accounts.ConfirmEmail(ctx, f.mailer.sent[0].token, password); err != nil {
		t.Fatal(err)
	}
	f.clock.Advance(ttl)
	if got := f.register(t, r); got != first {
		t.Fatalf("replay after confirmation = %+v, want %+v", got, first)
	}
	if len(f.mailer.sent) != 1 || f.count(t, "users") != 1 {
		t.Fatalf("a replay created something: %d emails, %d users", len(f.mailer.sent), f.count(t, "users"))
	}

	reused := r
	reused.Password = "another password"
	_, err := f.accounts.Register(ctx, reused)
	wantCode(t, err, apperr.IdempotencyKeyReused)

	otherKey := r
	otherKey.IdempotencyKey = "key-2"
	_, err = f.accounts.Register(ctx, otherKey)
	wantFields(t, err, "/email auth.email_taken")

	// A key belongs to an email.
	elsewhere := r
	elsewhere.Email = "grace@example.org"
	f.register(t, elsewhere)
}

func TestIdempotencyKeyOfARunningRequest(t *testing.T) {
	f := newFixture(t)
	f.mailer.started = make(chan struct{})
	f.mailer.release = make(chan struct{})
	r := request()
	r.IdempotencyKey = "key-1"

	done := make(chan error, 1)
	go func() {
		_, err := f.accounts.Register(context.Background(), r)
		done <- err
	}()
	<-f.mailer.started
	_, err := f.accounts.Register(context.Background(), r)
	wantCode(t, err, apperr.IdempotencyInProgress)
	close(f.mailer.release)
	if err := <-done; err != nil {
		t.Fatalf("first request: %v", err)
	}
}

// An account left by a process that stopped before its email was sent.
func TestIdempotencyKeyOfAnInterruptedRequestStartsOver(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	r := request()
	r.IdempotencyKey = "key-1"
	_, err := f.store.CreateAccount(ctx, app.NewAccount{
		Email: r.Email, PasswordHash: crypto.HashPassword(r.Password), RegistrationKey: r.IdempotencyKey,
		TokenHash: crypto.HashToken("lost"), TokenExpiresAt: f.clock.Now().Add(ttl), CreatedAt: f.clock.Now(),
	})
	if err != nil {
		t.Fatal(err)
	}
	f.clock.Advance(3 * timeout)

	f.register(t, r)
	if len(f.mailer.sent) != 1 || f.count(t, "users") != 1 {
		t.Fatalf("%d emails, %d users, want 1 and 1", len(f.mailer.sent), f.count(t, "users"))
	}
}

func TestNoAccountWhenTheEmailCannotBeSent(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	f.mailer.err = errors.New("mail: connect: connection refused")
	r := request()
	r.IdempotencyKey = "key-1"

	_, err := f.accounts.Register(ctx, r)
	wantCode(t, err, apperr.ServerUnavailable)
	if f.count(t, "users") != 0 || f.count(t, "email_confirmations") != 0 {
		t.Fatal("an account was left behind")
	}
	logs := f.logs.String()
	if !strings.Contains(logs, "confirmation email not sent") {
		t.Fatalf("the failure is not logged: %s", logs)
	}
	for _, secret := range []string{password, "Ada@", "ada@"} {
		if strings.Contains(logs, secret) {
			t.Fatalf("the logs contain %q: %s", secret, logs)
		}
	}
	f.mailer.err = nil
	f.register(t, r)
}

func TestConcurrentRegistrationsOfOneAddress(t *testing.T) {
	f := newFixture(t)
	const callers = 4
	errs := make(chan error, callers)
	for range callers {
		go func() {
			_, err := f.accounts.Register(context.Background(), request())
			errs <- err
		}()
	}
	created := 0
	for range callers {
		if err := <-errs; err == nil {
			created++
		} else {
			wantFields(t, err, "/email auth.email_taken")
		}
	}
	// A request that arrives after another has finished replaces its account.
	if created == 0 || f.count(t, "users") != 1 {
		t.Fatalf("%d successes, %d users, want at least 1 and exactly 1", created, f.count(t, "users"))
	}
}

// An account whose email never left must not hold its address for a whole day.
func TestAnAccountWithoutItsEmailIsFreedAfterTheRunningWindow(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	f.mailer.err = errors.New("mail: connect: connection refused")
	_, err := f.on(&faultyStore{Store: f.store, removeErr: errors.New("database is gone")}).Register(ctx, request())
	wantCode(t, err, apperr.ServerUnavailable)
	f.mailer.err = nil

	_, err = f.accounts.Register(ctx, request())
	wantFields(t, err, "/email auth.email_taken")
	f.clock.Advance(3 * timeout)
	f.register(t, request())
	if len(f.mailer.sent) != 1 || f.count(t, "users") != 1 {
		t.Fatalf("%d emails, %d users, want 1 and 1", len(f.mailer.sent), f.count(t, "users"))
	}
}

func TestAnUnrecordedEmailStillSucceeds(t *testing.T) {
	f := newFixture(t)
	accounts := f.on(&faultyStore{Store: f.store, completeErr: errors.New("database is gone")})
	if _, err := accounts.Register(context.Background(), request()); err != nil {
		t.Fatalf("register: %v", err)
	}
	if logs := f.logs.String(); !strings.Contains(logs, `"level":"ERROR","msg":"registration not marked complete"`) {
		t.Fatalf("the failure is not logged as an error: %s", logs)
	}
}

// The unique index decides between two requests that both saw no account.
func TestARequestThatLosesTheRaceSeesTheWinner(t *testing.T) {
	f := newFixture(t)
	r := request()
	r.IdempotencyKey = "key-1"
	first := f.register(t, r)
	if err := f.accounts.ConfirmEmail(context.Background(), f.mailer.sent[0].token, password); err != nil {
		t.Fatalf("confirm: %v", err)
	}

	_, err := f.on(&faultyStore{Store: f.store, misses: 1}).Register(context.Background(), request())
	wantFields(t, err, "/email auth.email_taken")
	again, err := f.on(&faultyStore{Store: f.store, misses: 1}).Register(context.Background(), r)
	if err != nil || again != first {
		t.Fatalf("replay after a lost race = %+v, %v", again, err)
	}
}

func TestTooLongAnIdempotencyKeyIsRefused(t *testing.T) {
	f := newFixture(t)
	r := request()
	r.IdempotencyKey = strings.Repeat("k", 256)
	_, err := f.accounts.Register(context.Background(), r)
	wantCode(t, err, apperr.RequestValidationFailed)
}
