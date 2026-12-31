package session_test

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Chezrush/AREA/authkit/internal/pgtest"
	"github.com/Chezrush/AREA/authkit/principal"
	"github.com/Chezrush/AREA/authkit/session"
	"github.com/Chezrush/AREA/authkit/storage"
	"github.com/Chezrush/AREA/authkit/storage/postgres"
)

const day = 24 * time.Hour

var settings = session.Settings{
	User:       session.Lifetimes{Idle: 30 * day, Max: 90 * day},
	BackOffice: session.Lifetimes{Idle: 30 * time.Minute, Max: 8 * time.Hour},
}

type secrets struct{}

func (secrets) NewToken() string { return rand.Text() + rand.Text() }

func (secrets) HashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

type clock struct{ now time.Time }

func (c *clock) Now() time.Time { return c.now }

func (c *clock) advance(d time.Duration) { c.now = c.now.Add(d) }

type fixture struct {
	sessions *session.Sessions
	store    *postgres.Store
	pool     *pgxpool.Pool
	clock    *clock
	user     storage.User
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	pool := pgtest.NewMigratedPool(t)
	f := &fixture{store: postgres.New(pool), pool: pool, clock: &clock{time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)}}
	user, err := f.store.CreateAccount(context.Background(), storage.NewAccount{
		ID: uuid.NewV7(), Email: "ada@example.org", PasswordHash: "hash", ConfirmationID: uuid.NewV7(),
		TokenHash: secrets{}.HashToken("confirmation"), TokenExpiresAt: f.clock.now, CreatedAt: f.clock.now,
	})
	if err != nil {
		t.Fatal(err)
	}
	f.user = user
	f.sessions = f.on(f.store)
	return f
}

func (f *fixture) on(store storage.Sessions) *session.Sessions {
	return session.New(store, secrets{}, f.clock, settings)
}

// open opens a session of the fixture user.
func (f *fixture) open(t *testing.T, opening session.Opening) session.Opened {
	t.Helper()
	opening.UserID = f.user.ID
	opened, err := f.sessions.Open(context.Background(), opening)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	return opened
}

func (f *fixture) valid(t *testing.T, token string) session.Session {
	t.Helper()
	got, err := f.sessions.Validate(context.Background(), token)
	if err != nil {
		t.Fatalf("validate at %v: %v", f.clock.now, err)
	}
	return got
}

func (f *fixture) refused(t *testing.T, token string) {
	t.Helper()
	if _, err := f.sessions.Validate(context.Background(), token); !errors.Is(err, session.ErrNoSession) {
		t.Fatalf("validate at %v = %v, want no session", f.clock.now, err)
	}
}

func TestASessionSlidesWithItsUse(t *testing.T) {
	f := newFixture(t)
	start := f.clock.now
	opened := f.open(t, session.Opening{})
	if !opened.ExpiresAt.Equal(start.Add(30*day)) || !opened.MaxExpiresAt.Equal(start.Add(90*day)) {
		t.Fatalf("opened until %v, at most %v", opened.ExpiresAt, opened.MaxExpiresAt)
	}
	f.clock.advance(29 * day)
	got := f.valid(t, opened.Token)
	if got.User.ID != f.user.ID || got.Level != session.OneStep || got.SecondFactor != nil || !got.ExpiresAt.Equal(f.clock.now.Add(30*day)) {
		t.Fatalf("session = %+v", got)
	}
	f.clock.advance(30*day - time.Second)
	f.valid(t, opened.Token)
}

func TestAnUnusedSessionEnds(t *testing.T) {
	f := newFixture(t)
	opened := f.open(t, session.Opening{})
	f.clock.advance(30 * day)
	f.refused(t, opened.Token)
}

func TestASessionUsedEveryDayEndsAfterTheMaximum(t *testing.T) {
	f := newFixture(t)
	start := f.clock.now
	opened := f.open(t, session.Opening{})
	for range 89 {
		f.clock.advance(day)
		f.valid(t, opened.Token)
	}
	f.clock.advance(day - time.Second)
	if got := f.valid(t, opened.Token); !got.ExpiresAt.Equal(start.Add(90 * day)) {
		t.Fatalf("expires at %v, want the maximum", got.ExpiresAt)
	}
	f.clock.advance(time.Second)
	f.refused(t, opened.Token)
}

// staff makes the fixture user a member of the staff with TOTP, and returns the opening of a
// back-office session.
func (f *fixture) staff(t *testing.T) session.Opening {
	t.Helper()
	for _, insert := range []string{
		"INSERT INTO staff_roles (user_id, role) VALUES ($1, 'support')",
		"INSERT INTO totp_credentials (user_id, secret_sealed, key_id, confirmed_at) VALUES ($1, 's', 'k', now())",
	} {
		if _, err := f.pool.Exec(context.Background(), insert, f.user.ID.String()); err != nil {
			t.Fatal(err)
		}
	}
	return session.Opening{BackOffice: true, SecondFactor: &session.SecondFactor{Method: session.TOTP, At: f.clock.now}}
}

func TestABackOfficeSessionHasItsOwnLifetimes(t *testing.T) {
	t.Run("idle", func(t *testing.T) {
		f := newFixture(t)
		start := f.clock.now
		opened := f.open(t, f.staff(t))
		if !opened.ExpiresAt.Equal(start.Add(30*time.Minute)) || !opened.MaxExpiresAt.Equal(start.Add(8*time.Hour)) {
			t.Fatalf("opened until %v, at most %v", opened.ExpiresAt, opened.MaxExpiresAt)
		}
		f.clock.advance(29 * time.Minute)
		if got := f.valid(t, opened.Token); !got.BackOffice {
			t.Fatalf("session = %+v", got)
		}
		f.clock.advance(30 * time.Minute)
		f.refused(t, opened.Token)
	})
	t.Run("maximum", func(t *testing.T) {
		f := newFixture(t)
		opened := f.open(t, f.staff(t))
		for range 23 {
			f.clock.advance(20 * time.Minute)
			f.valid(t, opened.Token)
		}
		f.clock.advance(20 * time.Minute)
		f.refused(t, opened.Token)
	})
	t.Run("other sessions of the account keep theirs", func(t *testing.T) {
		f := newFixture(t)
		backOffice := f.staff(t)
		short := f.open(t, backOffice)
		long := f.open(t, session.Opening{SecondFactor: backOffice.SecondFactor})
		f.clock.advance(31 * time.Minute)
		f.refused(t, short.Token)
		if got := f.valid(t, long.Token); got.BackOffice {
			t.Fatalf("session = %+v", got)
		}
	})
}

func TestASecondStepIsKept(t *testing.T) {
	f := newFixture(t)
	at := f.clock.now.Add(-time.Minute)
	for _, method := range []string{session.TOTP, session.Passkey, session.RecoveryCode} {
		opened := f.open(t, session.Opening{SecondFactor: &session.SecondFactor{Method: method, At: at}})
		got := f.valid(t, opened.Token)
		if got.Level != session.TwoSteps || got.SecondFactor == nil || got.SecondFactor.Method != method || !got.SecondFactor.At.Equal(at) {
			t.Fatalf("session = %+v", got)
		}
	}
	if _, err := f.sessions.Open(context.Background(), session.Opening{UserID: f.user.ID, SecondFactor: &session.SecondFactor{Method: "email", At: at}}); err == nil {
		t.Fatal("an e-mail code was taken for a second factor")
	}
}

// A use is written once a minute at most: the check runs on every request.
func TestAUseIsNotWrittenEveryTime(t *testing.T) {
	f := newFixture(t)
	start := f.clock.now
	opened := f.open(t, session.Opening{})
	lastUsed := func() time.Time {
		t.Helper()
		var at time.Time
		if err := f.pool.QueryRow(context.Background(), `SELECT last_used_at FROM sessions`).Scan(&at); err != nil {
			t.Fatal(err)
		}
		return at
	}
	f.clock.advance(time.Minute - time.Second)
	f.valid(t, opened.Token)
	if at := lastUsed(); !at.Equal(start) {
		t.Fatalf("last use = %v, want the opening", at)
	}
	f.clock.advance(time.Second)
	f.valid(t, opened.Token)
	if at := lastUsed(); !at.Equal(f.clock.now) {
		t.Fatalf("last use = %v, want %v", at, f.clock.now)
	}
}

func TestAClosedSessionIsRefusedAtTheNextCheck(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	opened, other := f.open(t, session.Opening{}), f.open(t, session.Opening{})
	f.valid(t, opened.Token)
	for range 2 {
		if err := f.sessions.Close(ctx, opened.Token); err != nil {
			t.Fatalf("close: %v", err)
		}
	}
	f.refused(t, opened.Token)
	f.valid(t, other.Token)
}

func TestAnUnknownTokenIsNoSession(t *testing.T) {
	f := newFixture(t)
	for _, token := range []string{"", "unknown", strings.Repeat("a", 257)} {
		f.refused(t, token)
		if err := f.sessions.Close(context.Background(), token); err != nil {
			t.Errorf("close a token of %d bytes: %v", len(token), err)
		}
	}
}

// failing is a store whose calls fail with err, when set.
type failing struct {
	storage.Sessions
	read, use, write error
}

func (s failing) CreateSession(context.Context, storage.NewSession) error { return s.write }

func (s failing) Session(ctx context.Context, hash []byte, now time.Time) (storage.Session, error) {
	if s.read != nil {
		return storage.Session{}, s.read
	}
	return s.Sessions.Session(ctx, hash, now)
}

func (s failing) UseSession(context.Context, []byte, time.Time, time.Time) error { return s.use }

func (s failing) DeleteSession(context.Context, []byte) error { return s.write }

func TestAFailureIsNotARefusal(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	opened := f.open(t, session.Opening{})
	f.clock.advance(time.Hour)
	down := errors.New("database is gone")

	broken := f.on(failing{Sessions: f.store, write: down})
	if _, err := broken.Open(ctx, session.Opening{UserID: f.user.ID}); !errors.Is(err, down) {
		t.Fatalf("Open() = %v", err)
	}
	if err := broken.Close(ctx, opened.Token); !errors.Is(err, down) {
		t.Fatalf("Close() = %v", err)
	}
	for name, store := range map[string]failing{"read": {Sessions: f.store, read: down}, "use": {Sessions: f.store, use: down}} {
		if _, err := f.on(store).Validate(ctx, opened.Token); !errors.Is(err, down) {
			t.Fatalf("Validate(), failing %s = %v", name, err)
		}
	}
	// Closed between the read and the write of its use.
	gone := f.on(failing{Sessions: f.store, use: storage.ErrNotFound})
	if _, err := gone.Validate(ctx, opened.Token); !errors.Is(err, session.ErrNoSession) {
		t.Fatalf("Validate() = %v", err)
	}
}

// Closing wins over a use that was already running.
func TestAUseNeverBringsASessionBack(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	f.open(t, session.Opening{})
	err := f.store.UseSession(ctx, secrets{}.HashToken("closed"), f.clock.now, f.clock.now.Add(time.Hour))
	if !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("UseSession() = %v", err)
	}
}

func TestABackOfficeSessionIsOnlyForTheStaffAfterASecondStep(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	refused := func(what string, opening session.Opening) {
		t.Helper()
		opening.UserID = f.user.ID
		if _, err := f.sessions.Open(ctx, opening); !errors.Is(err, session.ErrBackOfficeRefused) {
			t.Fatalf("%s: %v", what, err)
		}
	}
	second := &session.SecondFactor{Method: session.TOTP, At: f.clock.now}
	refused("a user of the product", session.Opening{BackOffice: true, SecondFactor: second})

	opening := f.staff(t)
	refused("one step", session.Opening{BackOffice: true})
	opened := f.open(t, opening)
	if !opened.BackOffice {
		t.Fatalf("opened = %+v", opened.BackOffice)
	}
	if got := f.valid(t, opened.Token); !got.BackOffice || got.Level != session.TwoSteps || !slices.Equal(got.Roles, []principal.Role{principal.Support}) {
		t.Fatalf("session = %+v", got)
	}

	// Without a role, the back-office session is over.
	if err := f.store.RemoveRole(ctx, f.user.ID, principal.Support); err != nil {
		t.Fatal(err)
	}
	f.refused(t, opened.Token)
}
