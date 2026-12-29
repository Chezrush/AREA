package recovery_test

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"log/slog"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Chezrush/AREA/authkit/internal/pgtest"
	"github.com/Chezrush/AREA/authkit/principal"
	"github.com/Chezrush/AREA/authkit/secondfactor/recovery"
	"github.com/Chezrush/AREA/authkit/session"
	"github.com/Chezrush/AREA/authkit/storage"
	"github.com/Chezrush/AREA/authkit/storage/postgres"
)

var now = time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)

type secrets struct{}

func (secrets) RandomBytes(n int) []byte {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return b
}

func (secrets) HashToken(value string) []byte {
	sum := sha256.Sum256([]byte(value))
	return sum[:]
}

type clock struct{}

func (clock) Now() time.Time { return now }

// enrolled returns an account with TOTP enabled and no code yet.
func enrolled(t *testing.T, store *postgres.Store) uuid.UUID {
	t.Helper()
	ctx := context.Background()
	id := uuid.NewV7()
	_, err := store.CreateAccount(ctx, storage.NewAccount{
		ID: id, Email: id.String() + "@example.org", PasswordHash: "hash", ConfirmationID: uuid.NewV7(),
		TokenHash: secrets{}.HashToken(id.String()), TokenExpiresAt: now.Add(time.Hour), CreatedAt: now,
	})
	if err != nil {
		t.Fatal(err)
	}
	enable(t, store, id)
	return id
}

// enable gives an account a confirmed TOTP secret.
func enable(t *testing.T, store *postgres.Store, id uuid.UUID) {
	t.Helper()
	ctx := context.Background()
	credential := storage.TOTPCredential{UserID: id, SecretSealed: []byte("sealed"), KeyID: "key-1", CreatedAt: now}
	if err := store.SavePendingTOTP(ctx, credential); err != nil {
		t.Fatal(err)
	}
	if err := store.ConfirmTOTP(ctx, credential, 1, nil, now); err != nil {
		t.Fatal(err)
	}
}

func newCodes(t *testing.T) (*pgxpool.Pool, *postgres.Store, *recovery.Codes) {
	t.Helper()
	pool := pgtest.NewMigratedPool(t)
	store := postgres.New(pool)
	return pool, store, recovery.New(store, secrets{}, clock{}, slog.New(slog.DiscardHandler))
}

func opened(context.Context, storage.SessionCreator) error { return nil }

func TestCodes(t *testing.T) {
	ctx := context.Background()
	pool, store, service := newCodes(t)
	ada, bob := enrolled(t, store), enrolled(t, store)

	codes, err := service.Regenerate(ctx, ada)
	if err != nil || len(codes) != recovery.Count {
		t.Fatalf("Regenerate() = %d codes, %v", len(codes), err)
	}
	shape := regexp.MustCompile(`^[A-Z2-7]{4}(-[A-Z2-7]{4}){3}$`)
	seen := map[string]bool{}
	for _, code := range codes {
		if !shape.MatchString(code) || seen[code] {
			t.Fatalf("code %q: wrong shape or repeated", code)
		}
		seen[code] = true
	}
	var digests int
	err = pool.QueryRow(ctx, "SELECT count(*) FROM recovery_codes WHERE code_hash = $1",
		secrets{}.HashToken(strings.ReplaceAll(codes[0], "-", ""))).Scan(&digests)
	if err != nil || digests != 1 {
		t.Fatalf("stored digests of the first code = %d, %v", digests, err)
	}

	use := func(user uuid.UUID, code string, want error) {
		t.Helper()
		if err := service.Use(ctx, user, code, opened); !errors.Is(err, want) {
			t.Fatalf("Use(%q) = %v, want %v", code, err, want)
		}
	}
	use(bob, codes[0], recovery.ErrInvalidCode)
	use(ada, codes[0], nil)
	use(ada, codes[0], recovery.ErrInvalidCode)
	use(ada, "  "+strings.ToLower(strings.ReplaceAll(codes[1], "-", " "))+"\t", nil)
	use(ada, strings.ReplaceAll(codes[2], "-", ""), nil)
	use(ada, strings.ReplaceAll(codes[3], "-", "\u2013"), nil)
	for _, bad := range []string{"", "AAAA", codes[4] + "A", "0000-1111-8888-9999", strings.Repeat("=", 16)} {
		use(ada, bad, recovery.ErrInvalidCode)
	}
	if left, err := service.Remaining(ctx, ada); err != nil || left != recovery.Count-4 {
		t.Fatalf("Remaining() = %d, %v", left, err)
	}

	again, err := service.Regenerate(ctx, ada)
	if err != nil {
		t.Fatal(err)
	}
	use(ada, codes[5], recovery.ErrInvalidCode)
	use(ada, again[0], nil)
}

func TestACodeIsKeptWhenNoSessionOpens(t *testing.T) {
	ctx := context.Background()
	_, store, service := newCodes(t)
	ada := enrolled(t, store)
	codes, err := service.Regenerate(ctx, ada)
	if err != nil {
		t.Fatal(err)
	}
	failure := errors.New("no session")
	if err := service.Use(ctx, ada, codes[0], func(context.Context, storage.SessionCreator) error { return failure }); !errors.Is(err, failure) {
		t.Fatalf("Use() = %v", err)
	}
	if err := service.Use(ctx, ada, codes[0], opened); err != nil {
		t.Fatalf("Use() after a failure = %v", err)
	}
	if err := service.Use(ctx, ada, codes[0], func(context.Context, storage.SessionCreator) error {
		t.Fatal("a used code opened a session")
		return nil
	}); !errors.Is(err, recovery.ErrInvalidCode) {
		t.Fatalf("Use() of a used code = %v", err)
	}
}

func TestACodeOpensOneSessionOnly(t *testing.T) {
	ctx := context.Background()
	_, store, service := newCodes(t)
	ada := enrolled(t, store)
	codes, err := service.Regenerate(ctx, ada)
	if err != nil {
		t.Fatal(err)
	}
	results := make(chan error, 3)
	for range cap(results) {
		go func() { results <- service.Use(ctx, ada, codes[0], opened) }()
	}
	passed := 0
	for range cap(results) {
		switch err := <-results; {
		case err == nil:
			passed++
		case !errors.Is(err, recovery.ErrInvalidCode):
			t.Fatal(err)
		}
	}
	if passed != 1 {
		t.Fatalf("%d sessions for one code, want 1", passed)
	}
}

// realSecrets gives session the tokens it asks for.
type realSecrets struct{ secrets }

func (realSecrets) NewToken() string { return rand.Text() }

// More uses than the pool has connections, each inserting a session: a use that needed a second
// connection would never end.
func TestSessionsOpenInTheTransactionOfTheirCode(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	pool, store, _ := newCodes(t)
	config := pool.Config()
	config.MaxConns = 2
	small, err := pgxpool.NewWithConfig(ctx, config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(small.Close)
	smallStore := postgres.New(small)
	service := recovery.New(smallStore, secrets{}, clock{}, slog.New(slog.DiscardHandler))
	sessions := session.New(smallStore, realSecrets{}, clock{}, session.Settings{
		User: session.Lifetimes{Idle: time.Hour, Max: time.Hour},
	})
	ada := enrolled(t, store)
	codes, err := service.Regenerate(ctx, ada)
	if err != nil {
		t.Fatal(err)
	}
	count := func() (n int) {
		t.Helper()
		if err := pool.QueryRow(ctx, "SELECT count(*) FROM sessions").Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	open := func(code string, after error) (token string, err error) {
		err = service.Use(ctx, ada, code, func(ctx context.Context, tx storage.SessionCreator) error {
			opened, err := sessions.In(tx).Open(ctx, session.Opening{UserID: ada})
			if err != nil {
				return err
			}
			token = opened.Token
			return after
		})
		return token, err
	}

	failure := errors.New("failure after the insert")
	if _, err := open(codes[0], failure); !errors.Is(err, failure) || count() != 0 {
		t.Fatalf("Use() = %v with %d sessions, want the failure and none", err, count())
	}

	type result struct {
		token string
		err   error
	}
	results := make(chan result, 2*len(codes))
	for _, code := range codes {
		for range 2 {
			go func() {
				token, err := open(code, nil)
				results <- result{token, err}
			}()
		}
	}
	passed := 0
	for range cap(results) {
		switch got := <-results; {
		case got.err == nil:
			passed++
			if _, err := sessions.Validate(ctx, got.token); err != nil {
				t.Fatalf("Validate() = %v", err)
			}
		case !errors.Is(got.err, recovery.ErrInvalidCode):
			t.Fatal(got.err)
		}
	}
	if passed != len(codes) || count() != len(codes) {
		t.Fatalf("%d uses passed and %d sessions, want %d of each", passed, count(), len(codes))
	}
}

// A use updates the account to open its session, a new set locks it: they must not deadlock.
func TestUsingACodeWhileRegenerating(t *testing.T) {
	ctx := context.Background()
	_, store, service := newCodes(t)
	ada := enrolled(t, store)
	for range 30 {
		codes, err := service.Regenerate(ctx, ada)
		if err != nil {
			t.Fatal(err)
		}
		var group sync.WaitGroup
		var used, regenerated error
		group.Go(func() {
			used = service.Use(ctx, ada, codes[0], func(ctx context.Context, tx storage.SessionCreator) error {
				return tx.CreateSession(ctx, storage.NewSession{
					ID: uuid.NewV7(), UserID: ada, TokenHash: secrets{}.HashToken(codes[0]),
					CreatedAt: now, ExpiresAt: now.Add(time.Hour),
				})
			})
		})
		group.Go(func() { _, regenerated = service.Regenerate(ctx, ada) })
		group.Wait()
		// The code may be replaced before it is used; nothing else may fail.
		if regenerated != nil || (used != nil && !errors.Is(used, recovery.ErrInvalidCode)) {
			t.Fatalf("use = %v, regenerate = %v", used, regenerated)
		}
	}
}

func TestStaffAndMissingFactor(t *testing.T) {
	ctx := context.Background()
	_, store, service := newCodes(t)
	ada := enrolled(t, store)
	if _, err := store.GrantRole(ctx, storage.StaffRole{UserID: ada, Role: principal.Ops, GrantedAt: now}); err != nil {
		t.Fatal(err)
	}
	enable(t, store, ada) // the first role removed the former factor
	codes, err := service.Regenerate(ctx, ada)
	if err != nil {
		t.Fatal(err)
	}
	if err := service.Use(ctx, ada, codes[0], opened); !errors.Is(err, recovery.ErrStaff) {
		t.Fatalf("Use() by staff = %v", err)
	}
	if left, err := service.Remaining(ctx, ada); err != nil || left != recovery.Count {
		t.Fatalf("Remaining() = %d, %v", left, err)
	}
	if _, err := service.Regenerate(ctx, uuid.NewV7()); !errors.Is(err, recovery.ErrNotEnabled) {
		t.Fatalf("Regenerate() without a factor = %v", err)
	}
}

func TestAStoreFailureIsNotAWrongCode(t *testing.T) {
	ctx := context.Background()
	pool, store, service := newCodes(t)
	ada := enrolled(t, store)
	pool.Close()
	if err := service.Use(ctx, ada, "AAAA-AAAA-AAAA-AAAA", opened); err == nil || errors.Is(err, recovery.ErrInvalidCode) {
		t.Fatalf("Use() = %v", err)
	}
	if _, err := service.Regenerate(ctx, ada); err == nil || errors.Is(err, recovery.ErrNotEnabled) {
		t.Fatalf("Regenerate() = %v", err)
	}
	if _, err := service.Remaining(ctx, ada); err == nil {
		t.Fatal("Remaining() hid the failure")
	}
}
