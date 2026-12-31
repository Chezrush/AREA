package app_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/Chezrush/AREA/authkit/storage"

	"github.com/Chezrush/AREA/server/internal/identity/app"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/crypto"
)

// confirmed registers the account of the tests and confirms it.
func (f *fixture) confirmed(t *testing.T) app.User {
	t.Helper()
	user := f.register(t, app.Registration{Email: email, Password: password})
	if err := f.accounts.ConfirmEmail(context.Background(), f.mailer.sent[len(f.mailer.sent)-1].token, password); err != nil {
		t.Fatalf("confirm: %v", err)
	}
	return user
}

func (f *fixture) login(t *testing.T) app.Session {
	t.Helper()
	session, err := f.accounts.Login(context.Background(), email, password, false)
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	return session
}

func codeOf(err error) apperr.Code {
	if err == nil {
		return ""
	}
	return apperr.From(err).Code
}

func TestLoginOpensASessionThatLogoutCloses(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	user := f.confirmed(t)

	// The address is found whatever its case.
	session, err := f.accounts.Login(ctx, strings.ToUpper(email), password, false)
	if err != nil {
		t.Fatal(err)
	}
	if session.User.ID != user.ID || session.User.Email != email || !session.User.Confirmed ||
		!session.ExpiresAt.Equal(f.clock.Now().Add(idleTTL)) || !session.MaxExpiresAt.Equal(f.clock.Now().Add(maxTTL)) {
		t.Fatalf("session of %+v until %v", session.User, session.ExpiresAt)
	}
	other := f.login(t)
	if other.Token == session.Token || len(session.Token) < 43 {
		t.Fatal("the tokens of two sessions are not distinct 256-bit secrets")
	}
	var stored int
	if err := f.pool.QueryRow(ctx, `SELECT count(*) FROM sessions WHERE token_hash = $1`, crypto.HashToken(session.Token)).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if stored != 1 || f.count(t, "sessions") != 2 {
		t.Fatalf("%d sessions, %d found by the hash of the token", f.count(t, "sessions"), stored)
	}

	valid, err := f.accounts.ValidateSession(ctx, session.Token)
	if err != nil || valid.User.ID != user.ID || valid.Token != "" || !valid.ExpiresAt.Equal(session.ExpiresAt) {
		t.Fatalf("ValidateSession() = %+v, %v", valid.User, err)
	}

	for range 2 {
		if err := f.accounts.Logout(ctx, session.Token); err != nil {
			t.Fatalf("logout: %v", err)
		}
	}
	if _, err := f.accounts.ValidateSession(ctx, session.Token); codeOf(err) != apperr.AuthUnauthenticated {
		t.Fatalf("closed session: %v", err)
	}
	if _, err := f.accounts.ValidateSession(ctx, other.Token); err != nil {
		t.Fatalf("logout closed another session: %v", err)
	}
	if logs := f.logs.String(); strings.Contains(logs, session.Token) || strings.Contains(logs, password) {
		t.Fatal("a secret is in the logs")
	}
}

func TestEveryLoginIsRecorded(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	f.confirmed(t)
	lastLogin := func() *time.Time {
		t.Helper()
		var at *time.Time
		if err := f.pool.QueryRow(ctx, `SELECT last_login_at FROM users`).Scan(&at); err != nil {
			t.Fatal(err)
		}
		return at
	}
	if at := lastLogin(); at != nil {
		t.Fatalf("an account that never logged in: %v", at)
	}

	for range 2 {
		f.clock.Advance(time.Hour)
		f.login(t)
		if at := lastLogin(); at == nil || !at.Equal(f.clock.Now()) {
			t.Fatalf("last login = %v, want %v", at, f.clock.Now())
		}
	}

	recorded := f.clock.Now()
	f.clock.Advance(time.Hour)
	if _, err := f.accounts.Login(ctx, email, "wrong password!", false); codeOf(err) != apperr.AuthInvalidCredentials {
		t.Fatalf("wrong password: %v", err)
	}
	if at := lastLogin(); at == nil || !at.Equal(recorded) {
		t.Fatalf("a refused login moved the last login to %v", at)
	}
}

func TestSessionExpires(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	f.confirmed(t)
	session := f.login(t)

	f.clock.Advance(idleTTL - time.Second)
	valid, err := f.accounts.ValidateSession(ctx, session.Token)
	if err != nil || valid.Level != 1 || !valid.SecondFactorAt.IsZero() || !valid.ExpiresAt.Equal(f.clock.Now().Add(idleTTL)) {
		t.Fatalf("before the expiry: %v, until %v", err, valid.ExpiresAt)
	}
	f.clock.Advance(idleTTL)
	if _, err := f.accounts.ValidateSession(ctx, session.Token); codeOf(err) != apperr.AuthUnauthenticated {
		t.Fatalf("at the expiry: %v", err)
	}
}

func TestValidateSessionRefusesAnUnknownToken(t *testing.T) {
	f := newFixture(t)
	for _, token := range []string{"", "unknown", strings.Repeat("a", 257)} {
		if _, err := f.accounts.ValidateSession(context.Background(), token); codeOf(err) != apperr.AuthUnauthenticated {
			t.Errorf("token of %d bytes: %v", len(token), err)
		}
		if err := f.accounts.Logout(context.Background(), token); err != nil {
			t.Errorf("logout of a token of %d bytes: %v", len(token), err)
		}
	}
}

func TestLoginRefusals(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	f.register(t, app.Registration{Email: email, Password: password})

	for name, tt := range map[string]struct {
		email, password string
		want            apperr.Code
	}{
		"unconfirmed account":            {email, password, apperr.AuthEmailNotConfirmed},
		"unconfirmed and wrong password": {email, "wrong password!", apperr.AuthInvalidCredentials},
		"unknown email":                  {"nobody@example.org", password, apperr.AuthInvalidCredentials},
		"no email":                       {"", password, apperr.RequestValidationFailed},
		"no password":                    {email, "", apperr.RequestValidationFailed},
		"long email":                     {strings.Repeat("a", 250) + "@x.org", password, apperr.RequestValidationFailed},
		"long password":                  {email, strings.Repeat("a", 129), apperr.RequestValidationFailed},
		"NUL byte":                       {"ada\x00@example.org", password, apperr.RequestValidationFailed},
	} {
		t.Run(name, func(t *testing.T) {
			session, err := f.accounts.Login(ctx, tt.email, tt.password, false)
			if codeOf(err) != tt.want || session.Token != "" {
				t.Fatalf("Login() = %v, want %s", err, tt.want)
			}
		})
	}
	if f.count(t, "sessions") != 0 {
		t.Fatal("a refused login opened a session")
	}
}

var accountHash = crypto.HashPassword(password)

// failingSessions cannot store or delete a session.
type failingSessions struct {
	app.Store
	err error
}

func (s failingSessions) CreateSession(context.Context, storage.NewSession) error { return s.err }

func (s failingSessions) Session(context.Context, []byte, time.Time) (storage.Session, error) {
	return storage.Session{}, s.err
}

func (s failingSessions) UseSession(context.Context, []byte, time.Time, time.Time) error {
	return s.err
}

func (s failingSessions) DeleteSession(context.Context, []byte) error { return s.err }

func (s failingSessions) Account(_ context.Context, email string) (storage.Account, error) {
	if email == "down@example.org" {
		return storage.Account{}, s.err
	}
	return storage.Account{ID: uuid.NewV7(), Confirmed: true, PasswordHash: accountHash}, nil
}

func TestAStoreFailureIsNotARefusal(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	down := errors.New("database is gone")
	accounts := f.on(failingSessions{Store: f.store, err: down})

	for _, address := range []string{"down@example.org", email} {
		if _, err := accounts.Login(ctx, address, password, false); !errors.Is(err, down) {
			t.Fatalf("Login(%s) = %v", address, err)
		}
	}
	if _, err := accounts.ValidateSession(ctx, "token"); !errors.Is(err, down) {
		t.Fatalf("ValidateSession() = %v", err)
	}
	if err := accounts.Logout(ctx, "token"); !errors.Is(err, down) {
		t.Fatalf("Logout() = %v", err)
	}
}
