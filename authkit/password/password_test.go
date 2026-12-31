package password_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Chezrush/AREA/authkit/internal/pgtest"
	"github.com/Chezrush/AREA/authkit/password"
	"github.com/Chezrush/AREA/authkit/storage"
	"github.com/Chezrush/AREA/authkit/storage/postgres"
)

const (
	email    = "Ada@Example.org"
	secret   = "correct horse battery"
	ttl      = 24 * time.Hour
	resetTTL = time.Hour
	timeout  = 5 * time.Second
)

type sent struct{ to, locale, token string }

// mailer records the confirmation emails. It fails with err, and waits for
// release when it is set.
type mailer struct {
	mu      sync.Mutex
	sent    []sent
	resets  []sent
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

func (m *mailer) SendPasswordReset(_ context.Context, to, locale, token string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.err != nil {
		return m.err
	}
	m.resets = append(m.resets, sent{to, locale, token})
	return nil
}

// secrets stands for the cryptography of the server, with a password hash that costs nothing.
type secrets struct{ n atomic.Int64 }

func (*secrets) HashPassword(value string) string {
	return fmt.Sprintf("hashed:%x", sha256.Sum256([]byte(value)))
}

func (s *secrets) VerifyPassword(value, hash string) (bool, error) {
	return s.HashPassword(value) == hash, nil
}

func (s *secrets) NewToken() string { return fmt.Sprintf("token-%d", s.n.Add(1)) }

func (*secrets) HashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

type clock struct{ now time.Time }

func (c *clock) Now() time.Time { return c.now }

func (c *clock) Advance(d time.Duration) { c.now = c.now.Add(d) }

type fixture struct {
	accounts *password.Accounts
	store    *postgres.Store
	pool     *pgxpool.Pool
	secrets  *secrets
	mailer   *mailer
	clock    *clock
	logs     *bytes.Buffer
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	pool := pgtest.NewMigratedPool(t)
	f := &fixture{
		store:   postgres.New(pool),
		pool:    pool,
		secrets: &secrets{},
		mailer:  &mailer{},
		clock:   &clock{time.Date(2026, 12, 13, 12, 0, 0, 0, time.UTC)},
		logs:    &bytes.Buffer{},
	}
	f.accounts = f.on(f.store)
	return f
}

// on returns the use cases of the fixture on another store.
func (f *fixture) on(s password.Store) *password.Accounts {
	return password.New(s, f.secrets, f.mailer, f.clock, password.Settings{
		ConfirmationTTL: ttl, ResetTTL: resetTTL, SendTimeout: timeout, HashConcurrency: 4,
		Language: func(tag string) string {
			if tag == "fr" || tag == "fr-FR" {
				return "fr"
			}
			return "en"
		},
	},
		slog.New(slog.NewJSONHandler(f.logs, nil)))
}

// faultyStore fails where a test asks it to.
type faultyStore struct {
	password.Store
	removeErr, completeErr error
	misses                 int // reads that do not see the account yet
}

func (s *faultyStore) Account(ctx context.Context, email string) (storage.Account, error) {
	if s.misses > 0 {
		s.misses--
		return storage.Account{}, storage.ErrNotFound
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

func (f *fixture) register(t *testing.T, r password.Registration) storage.User {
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

func wantError(t *testing.T, err, want error) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Fatalf("err = %v, want %v", err, want)
	}
}

func wantFields(t *testing.T, err error, want ...string) {
	t.Helper()
	var invalid password.ValidationError
	if !errors.As(err, &invalid) {
		t.Fatalf("err = %v, want invalid values", err)
	}
	got := make([]string, len(invalid))
	for i, violation := range invalid {
		got[i] = string(violation.Field) + " " + string(violation.Reason)
	}
	if !slices.Equal(got, want) {
		t.Fatalf("fields = %v, want %v", got, want)
	}
}

func request() password.Registration {
	return password.Registration{Email: email, Password: secret, Locale: "fr"}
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
	if passwordHash != f.secrets.HashPassword(secret) {
		t.Fatalf("password_hash = %q, want what the hasher gives", passwordHash)
	}
	if !bytes.Equal(tokenHash, f.secrets.HashToken(f.mailer.sent[0].token)) {
		t.Fatal("the stored token is not the digest of the one sent")
	}
}

func TestRegisterRefusesInvalidValues(t *testing.T) {
	tests := map[string]struct {
		email, password string
		want            []string
	}{
		"nothing":        {"", "", []string{"email required", "password required"}},
		"no at sign":     {"ada", secret, []string{"email format"}},
		"display name":   {"Ada <ada@example.org>", secret, []string{"email format"}},
		"header in it":   {"ada@example.org\r\nBcc: x@example.org", secret, []string{"email format"}},
		"not ASCII":      {"adé@example.org", secret, []string{"email format"}},
		"long email":     {strings.Repeat("a", 250) + "@example.org", secret, []string{"email too_long"}},
		"short password": {email, "elevenchars", []string{"password too_short"}},
		"long password":  {email, strings.Repeat("a", 129), []string{"password too_long"}},
	}
	f := newFixture(t)
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			_, err := f.accounts.Register(context.Background(), password.Registration{Email: tt.email, Password: tt.password})
			wantFields(t, err, tt.want...)
		})
	}
	if f.count(t, "users") != 0 || len(f.mailer.sent) != 0 {
		t.Fatal("an invalid request left an account or an email")
	}
	// Lengths are in characters, not in bytes.
	f.register(t, password.Registration{Email: email, Password: strings.Repeat("é", 12)})
}

func TestOneAccountPerAddressWhateverItsCase(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	f.register(t, request())
	f.register(t, password.Registration{Email: "ada@example.ORG", Password: secret})
	if f.count(t, "users") != 1 {
		t.Fatalf("%d users for one address", f.count(t, "users"))
	}
	if err := f.accounts.ConfirmEmail(ctx, f.mailer.sent[1].token, secret); err != nil {
		t.Fatalf("confirm: %v", err)
	}
	_, err := f.accounts.Register(ctx, request())
	wantFields(t, err, "email taken")
}

func TestOnlyAConfirmedAccountKeepsItsAddress(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	first := f.register(t, request())
	f.clock.Advance(ttl)

	second := f.register(t, password.Registration{Email: email, Password: "another password"})
	if second.ID == first.ID || f.count(t, "users") != 1 {
		t.Fatalf("the abandoned account is still there: %d users", f.count(t, "users"))
	}
	wantError(t, f.accounts.ConfirmEmail(ctx, f.mailer.sent[0].token, secret), password.ErrInvalidToken)

	if err := f.accounts.ConfirmEmail(ctx, f.mailer.sent[1].token, "another password"); err != nil {
		t.Fatalf("confirm: %v", err)
	}
	f.clock.Advance(365 * 24 * time.Hour)
	_, err := f.accounts.Register(ctx, request())
	wantFields(t, err, "email taken")
}

func TestConfirmEmailAsksForThePasswordOfTheRegistration(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	f.register(t, request())
	token := f.mailer.sent[0].token

	wantFields(t, f.accounts.ConfirmEmail(ctx, token, ""), "password required")
	wantFields(t, f.accounts.ConfirmEmail(ctx, token, strings.Repeat("a", 129)), "password too_long")
	wantFields(t, f.accounts.ConfirmEmail(ctx, token, "not the password"), "password wrong")
	if err := f.accounts.ConfirmEmail(ctx, token, secret); err != nil {
		t.Fatalf("confirm after a wrong password: %v", err)
	}
}

func TestANewRegistrationReplacesAPendingOne(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	f.register(t, password.Registration{Email: email, Password: "another password"})
	f.register(t, request())
	if f.count(t, "users") != 1 {
		t.Fatalf("%d users, want the last one only", f.count(t, "users"))
	}

	wantError(t, f.accounts.ConfirmEmail(ctx, f.mailer.sent[0].token, "another password"), password.ErrInvalidToken)
	wantFields(t, f.accounts.ConfirmEmail(ctx, f.mailer.sent[1].token, "another password"), "password wrong")
	if err := f.accounts.ConfirmEmail(ctx, f.mailer.sent[1].token, secret); err != nil {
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
	password.Store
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

	err := accounts.ConfirmEmail(context.Background(), f.mailer.sent[0].token, secret)
	wantError(t, err, password.ErrInvalidToken)
	if err := f.accounts.ConfirmEmail(context.Background(), f.mailer.sent[1].token, secret); err != nil {
		t.Fatalf("confirm the replacement: %v", err)
	}
}

func TestConfirmEmailWorksOnceAndUntilExpiry(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	f.register(t, request())
	token := f.mailer.sent[0].token

	for _, bad := range []string{"", "unknown", strings.Repeat("a", 257)} {
		wantError(t, f.accounts.ConfirmEmail(ctx, bad, secret), password.ErrInvalidToken)
	}
	f.clock.Advance(ttl - time.Second)
	if err := f.accounts.ConfirmEmail(ctx, token, secret); err != nil {
		t.Fatalf("confirm: %v", err)
	}
	wantError(t, f.accounts.ConfirmEmail(ctx, token, secret), password.ErrInvalidToken)

	other := request()
	other.Email = "grace@example.org"
	f.register(t, other)
	f.clock.Advance(ttl)
	wantError(t, f.accounts.ConfirmEmail(ctx, f.mailer.sent[1].token, secret), password.ErrInvalidToken)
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
	if err := f.accounts.ConfirmEmail(ctx, f.mailer.sent[0].token, secret); err != nil {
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
	wantError(t, err, password.ErrKeyReused)

	otherKey := r
	otherKey.IdempotencyKey = "key-2"
	_, err = f.accounts.Register(ctx, otherKey)
	wantFields(t, err, "email taken")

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
	wantError(t, err, password.ErrInProgress)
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
	_, err := f.store.CreateAccount(ctx, storage.NewAccount{
		Email: r.Email, PasswordHash: f.secrets.HashPassword(r.Password), RegistrationKey: r.IdempotencyKey,
		TokenHash: f.secrets.HashToken("lost"), TokenExpiresAt: f.clock.Now().Add(ttl), CreatedAt: f.clock.Now(),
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
	wantError(t, err, password.ErrEmailNotSent)
	if f.count(t, "users") != 0 || f.count(t, "email_confirmations") != 0 {
		t.Fatal("an account was left behind")
	}
	logs := f.logs.String()
	if !strings.Contains(logs, "confirmation email not sent") {
		t.Fatalf("the failure is not logged: %s", logs)
	}
	for _, leak := range []string{secret, "Ada@", "ada@"} {
		if strings.Contains(logs, leak) {
			t.Fatalf("the logs contain %q: %s", leak, logs)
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
			wantFields(t, err, "email taken")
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
	wantError(t, err, password.ErrEmailNotSent)
	f.mailer.err = nil

	_, err = f.accounts.Register(ctx, request())
	wantFields(t, err, "email taken")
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
	if err := f.accounts.ConfirmEmail(context.Background(), f.mailer.sent[0].token, secret); err != nil {
		t.Fatalf("confirm: %v", err)
	}

	_, err := f.on(&faultyStore{Store: f.store, misses: 1}).Register(context.Background(), request())
	wantFields(t, err, "email taken")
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
	wantError(t, err, password.ErrKeyTooLong)
}

func TestTheAccountKeepsItsLanguage(t *testing.T) {
	f := newFixture(t)
	unset := password.New(f.store, f.secrets, f.mailer, f.clock,
		password.Settings{ConfirmationTTL: ttl, SendTimeout: timeout, HashConcurrency: 4}, slog.New(slog.DiscardHandler))
	for _, tt := range []struct {
		accounts            *password.Accounts
		email, locale, want string
	}{
		{f.accounts, "fr@example.org", "fr-FR", "fr"},
		{f.accounts, "de@example.org", "de", "en"},
		{f.accounts, "none@example.org", "", "en"},
		{unset, "unset@example.org", "fr", "en"},
	} {
		if _, err := tt.accounts.Register(t.Context(), password.Registration{Email: tt.email, Password: secret, Locale: tt.locale}); err != nil {
			t.Fatal(err)
		}
		var got string
		if err := f.pool.QueryRow(t.Context(), "SELECT locale FROM users WHERE email = $1", tt.email).Scan(&got); err != nil {
			t.Fatal(err)
		}
		if got != tt.want {
			t.Errorf("%q: locale %q, want %q", tt.locale, got, tt.want)
		}
	}
}
