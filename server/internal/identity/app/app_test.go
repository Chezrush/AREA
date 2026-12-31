package app_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Chezrush/AREA/authkit/secondfactor/passkey"
	"github.com/Chezrush/AREA/authkit/session"
	"github.com/Chezrush/AREA/authkit/storage/postgres"
	"github.com/Chezrush/AREA/authkit/storage/postgres/migrations"

	"github.com/Chezrush/AREA/server/internal/identity/app"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/clock"
	"github.com/Chezrush/AREA/server/internal/platform/crypto"
	"github.com/Chezrush/AREA/server/internal/platform/migrate"
	"github.com/Chezrush/AREA/server/internal/platform/pgtest"
)

const (
	email    = "Ada@Example.org"
	password = "correct horse battery"
	ttl      = 24 * time.Hour
	idleTTL  = 30 * 24 * time.Hour
	maxTTL   = 90 * 24 * time.Hour

	reauthWindow = 10 * time.Minute
	timeout      = 5 * time.Second
)

var sessionSettings = session.Settings{
	User:       session.Lifetimes{Idle: idleTTL, Max: maxTTL},
	BackOffice: session.Lifetimes{Idle: 30 * time.Minute, Max: 8 * time.Hour},
}

type sent struct{ to, locale, token string }

// mailer records the confirmation emails. It fails with err.
type mailer struct {
	mu     sync.Mutex
	sent   []sent
	resets []sent
	err    error
}

func (m *mailer) SendConfirmation(_ context.Context, to, locale, token string) error {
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
	m.resets = append(m.resets, sent{to, locale, token})
	return m.err
}

type fixture struct {
	accounts *app.Accounts
	store    *postgres.Store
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
		store:  postgres.New(pool),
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
	envelope, err := crypto.NewEnvelope(bytes.Repeat([]byte{1}, crypto.KeySize))
	if err != nil {
		panic(err)
	}
	accounts, err := app.New(s, envelope, f.mailer, f.clock, app.Settings{
		Sessions: sessionSettings, ConfirmationTTL: ttl, ResetTTL: time.Hour, SendTimeout: timeout, HashConcurrency: 4, ReauthWindow: reauthWindow,
		RelyingParty: passkey.RelyingParty{ID: "localhost", Name: "AREA", Origins: []string{origin}},
	}, slog.New(slog.NewJSONHandler(f.logs, nil)))
	if err != nil {
		panic(err)
	}
	return accounts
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

// The adapter gives authkit the cryptography of platform/crypto: the database holds no secret.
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

// An error of authkit reaches the caller with its code of the API.
func TestARefusalKeepsItsAPICode(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	_, err := f.accounts.Register(ctx, app.Registration{Email: "ada"})
	wantFields(t, err, "/email validation.format", "/password validation.required")
	wantCode(t, f.accounts.ConfirmEmail(ctx, "unknown", password), apperr.AuthInvalidConfirmationToken)

	f.mailer.err = errors.New("mail: connect: connection refused")
	_, err = f.accounts.Register(ctx, app.Registration{Email: email, Password: password})
	wantCode(t, err, apperr.ServerUnavailable)
}
