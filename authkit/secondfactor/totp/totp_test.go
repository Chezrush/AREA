package totp_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base32"
	"errors"
	"log/slog"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"
	library "github.com/pquerna/otp/totp"

	"github.com/Chezrush/AREA/authkit/internal/pgtest"
	"github.com/Chezrush/AREA/authkit/principal"
	"github.com/Chezrush/AREA/authkit/secondfactor/recovery"
	"github.com/Chezrush/AREA/authkit/secondfactor/totp"
	"github.com/Chezrush/AREA/authkit/storage"
	"github.com/Chezrush/AREA/authkit/storage/postgres"
)

// secrets and cipher stand in for platform/crypto, which authkit cannot import.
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

// cipher keeps the property that matters here: a value opens only unaltered and with its aad.
type cipher struct{ keyID string }

func (c cipher) Seal(plaintext, aad []byte) []byte {
	sum := sha256.Sum256(slices.Concat(aad, plaintext))
	sealed := slices.Clone(plaintext)
	for i := range sealed {
		sealed[i] ^= 0x5a
	}
	return append(sealed, sum[:]...)
}

func (c cipher) Open(sealed, aad []byte) ([]byte, error) {
	plaintext := slices.Clone(sealed[:len(sealed)-sha256.Size])
	for i := range plaintext {
		plaintext[i] ^= 0x5a
	}
	if !bytes.Equal(c.Seal(plaintext, aad), sealed) {
		return nil, errors.New("cannot decrypt")
	}
	return plaintext, nil
}

func (c cipher) KeyID() string { return c.keyID }

type clock struct{ now time.Time }

func (c *clock) Now() time.Time { return c.now }

type fixture struct {
	pool  *pgxpool.Pool
	store *postgres.Store
	clock *clock
	totp  *totp.Authenticator
	codes *recovery.Codes
	logs  *bytes.Buffer
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	pool := pgtest.NewMigratedPool(t)
	f := fixture{pool: pool, store: postgres.New(pool), clock: &clock{time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)}, logs: &bytes.Buffer{}}
	logger := slog.New(slog.NewJSONHandler(f.logs, nil))
	f.totp = totp.New(f.store, cipher{"key-1"}, secrets{}, f.clock, "AREA", logger)
	f.codes = recovery.New(f.store, secrets{}, f.clock, logger)
	return f
}

func (f fixture) user(t *testing.T, email string) uuid.UUID {
	t.Helper()
	user, err := f.store.CreateAccount(context.Background(), storage.NewAccount{
		ID: uuid.NewV7(), Email: email, PasswordHash: "hash", ConfirmationID: uuid.NewV7(),
		TokenHash: secrets{}.HashToken(email), TokenExpiresAt: f.clock.now.Add(time.Hour), CreatedAt: f.clock.now,
	})
	if err != nil {
		t.Fatal(err)
	}
	return user.ID
}

// code is what an authenticator application would show.
func code(t *testing.T, secret string, at time.Time) string {
	t.Helper()
	value, err := library.GenerateCode(secret, at)
	if err != nil {
		t.Fatal(err)
	}
	return value
}

// wrong is a code that no accepted time step gives.
func wrong(t *testing.T, secret string, at time.Time) string {
	t.Helper()
	accepted := []string{code(t, secret, at.Add(-30*time.Second)), code(t, secret, at), code(t, secret, at.Add(30*time.Second))}
	for _, candidate := range []string{"000000", "111111", "222222", "333333"} {
		if !slices.Contains(accepted, candidate) {
			return candidate
		}
	}
	t.Fatal("no wrong code")
	return ""
}

func (f fixture) enroll(t *testing.T, user uuid.UUID) (secret string, codes []string) {
	t.Helper()
	ctx := context.Background()
	enrolment, err := f.totp.Start(ctx, user, "ada@example.org")
	if err != nil {
		t.Fatal(err)
	}
	codes, err = f.totp.Confirm(ctx, user, code(t, enrolment.Secret, f.clock.now))
	if err != nil {
		t.Fatal(err)
	}
	return enrolment.Secret, codes
}

func (f fixture) sealed(t *testing.T, user uuid.UUID) []byte {
	t.Helper()
	var sealed []byte
	if err := f.pool.QueryRow(context.Background(), "SELECT secret_sealed FROM totp_credentials WHERE user_id = $1", user.String()).Scan(&sealed); err != nil {
		t.Fatal(err)
	}
	return sealed
}

func (f fixture) enabled(t *testing.T, user uuid.UUID, want bool) {
	t.Helper()
	status, err := f.totp.Status(context.Background(), user)
	if err != nil || status.Enabled != want || status.Since.IsZero() == want {
		t.Fatalf("Status() = %+v, %v, want enabled %v", status, err, want)
	}
}

func (f fixture) left(t *testing.T, user uuid.UUID, want int) {
	t.Helper()
	got, err := f.codes.Remaining(context.Background(), user)
	if err != nil || got != want {
		t.Fatalf("Remaining() = %d, %v, want %d", got, err, want)
	}
}

func TestEnrolment(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	ada := f.user(t, "ada@example.org")
	f.enabled(t, ada, false)
	if _, err := f.totp.Confirm(ctx, ada, "123456"); !errors.Is(err, totp.ErrNotEnrolled) {
		t.Fatalf("confirm without enrolment: %v", err)
	}

	first, err := f.totp.Start(ctx, ada, "ada@example.org")
	if err != nil {
		t.Fatal(err)
	}
	enrolment, err := f.totp.Start(ctx, ada, "ada@example.org")
	if err != nil || enrolment.Secret == first.Secret {
		t.Fatalf("a second start gives a new secret: %v", err)
	}
	uri, err := url.Parse(enrolment.URI)
	if err != nil || uri.Scheme != "otpauth" || uri.Host != "totp" || uri.Query().Get("secret") != enrolment.Secret || uri.Query().Get("issuer") != "AREA" {
		t.Fatalf("URI = %q, %v", enrolment.URI, err)
	}
	raw, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(enrolment.Secret)
	if err != nil || len(raw) != 20 {
		t.Fatalf("secret of %d bytes, %v, want 20", len(raw), err)
	}
	if stored := f.sealed(t, ada); bytes.Contains(stored, []byte(enrolment.Secret)) || bytes.Contains(stored, raw) {
		t.Fatal("the database holds the secret in clear")
	}
	f.enabled(t, ada, false)
	if err := f.totp.Verify(ctx, ada, code(t, enrolment.Secret, f.clock.now)); !errors.Is(err, totp.ErrNotEnabled) {
		t.Fatalf("verify while pending: %v", err)
	}

	for _, bad := range []string{wrong(t, enrolment.Secret, f.clock.now), "", "12345", "abcdef"} {
		if _, err := f.totp.Confirm(ctx, ada, bad); !errors.Is(err, totp.ErrInvalidCode) {
			t.Fatalf("confirm with %q: %v", bad, err)
		}
	}
	f.enabled(t, ada, false)
	f.left(t, ada, 0)

	current := code(t, enrolment.Secret, f.clock.now)
	codes, err := f.totp.Confirm(ctx, ada, current[:3]+" "+current[3:])
	if err != nil || len(codes) != recovery.Count {
		t.Fatalf("Confirm() = %d codes, %v", len(codes), err)
	}
	f.enabled(t, ada, true)
	f.left(t, ada, recovery.Count)
	if _, err := f.totp.Confirm(ctx, ada, current); !errors.Is(err, totp.ErrAlreadyEnabled) {
		t.Fatalf("confirm twice: %v", err)
	}
	if _, err := f.totp.Start(ctx, ada, "ada@example.org"); !errors.Is(err, totp.ErrAlreadyEnabled) {
		t.Fatalf("start while enabled: %v", err)
	}
	if !strings.Contains(f.logs.String(), `"msg":"totp.enabled"`) || strings.Contains(f.logs.String(), enrolment.Secret) || strings.Contains(f.logs.String(), current) {
		t.Fatalf("logs = %s", f.logs)
	}
}

func TestVerifyRefusesAUsedTimeStep(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	ada := f.user(t, "ada@example.org")
	secret, _ := f.enroll(t, ada)

	if err := f.totp.Verify(ctx, ada, code(t, secret, f.clock.now)); !errors.Is(err, totp.ErrInvalidCode) {
		t.Fatalf("the code of the confirmation: %v", err)
	}
	f.clock.now = f.clock.now.Add(2 * time.Minute)
	if err := f.totp.Verify(ctx, ada, wrong(t, secret, f.clock.now)); !errors.Is(err, totp.ErrInvalidCode) {
		t.Fatalf("wrong code: %v", err)
	}
	for _, offset := range []time.Duration{-time.Minute, time.Minute} {
		if err := f.totp.Verify(ctx, ada, code(t, secret, f.clock.now.Add(offset))); !errors.Is(err, totp.ErrInvalidCode) {
			t.Fatalf("code of %s away: %v", offset, err)
		}
	}
	// One step of clock difference is accepted, then nothing at or before an accepted step.
	before := code(t, secret, f.clock.now.Add(-30*time.Second))
	current := code(t, secret, f.clock.now)
	after := code(t, secret, f.clock.now.Add(30*time.Second))
	for i, attempt := range []struct {
		code string
		want error
	}{
		{before, nil},
		{before, totp.ErrInvalidCode},
		{after, nil},
		{after, totp.ErrInvalidCode},
		{current, totp.ErrInvalidCode},
	} {
		if err := f.totp.Verify(ctx, ada, attempt.code); !errors.Is(err, attempt.want) {
			t.Fatalf("attempt %d: %v, want %v", i, err, attempt.want)
		}
	}
}

func TestOneCodeCannotPassTwiceAtOnce(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	ada := f.user(t, "ada@example.org")
	secret, _ := f.enroll(t, ada)
	f.clock.now = f.clock.now.Add(time.Minute)
	current := code(t, secret, f.clock.now)

	results := make(chan error, 8)
	for range cap(results) {
		go func() { results <- f.totp.Verify(ctx, ada, current) }()
	}
	passed := 0
	for range cap(results) {
		switch err := <-results; {
		case err == nil:
			passed++
		case !errors.Is(err, totp.ErrInvalidCode):
			t.Fatal(err)
		}
	}
	if passed != 1 {
		t.Fatalf("%d requests passed with one code, want 1", passed)
	}
}

func TestASecretOpensOnlyWhereItWasSealed(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	ada, bob := f.user(t, "ada@example.org"), f.user(t, "bob@example.org")
	secret, _ := f.enroll(t, ada)
	f.enroll(t, bob)
	f.clock.now = f.clock.now.Add(time.Minute)

	mustFail := func(user uuid.UUID, service *totp.Authenticator) {
		t.Helper()
		err := service.Verify(ctx, user, code(t, secret, f.clock.now))
		if err == nil || errors.Is(err, totp.ErrInvalidCode) || errors.Is(err, totp.ErrNotEnabled) {
			t.Fatalf("Verify() = %v, want a failure to open the secret", err)
		}
	}
	mustFail(ada, totp.New(f.store, cipher{"key-2"}, secrets{}, f.clock, "AREA", slog.New(slog.DiscardHandler)))
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := f.pool.Exec(ctx, query, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec("UPDATE totp_credentials SET secret_sealed = $1 WHERE user_id = $2", f.sealed(t, ada), bob.String())
	mustFail(bob, f.totp)
	exec("UPDATE totp_credentials SET secret_sealed = set_byte(secret_sealed, 0, get_byte(secret_sealed, 0) # 1) WHERE user_id = $1", ada.String())
	mustFail(ada, f.totp)
}

func TestDisable(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	ada := f.user(t, "ada@example.org")
	if err := f.totp.Disable(ctx, ada); !errors.Is(err, totp.ErrNotEnabled) {
		t.Fatalf("disable without totp: %v", err)
	}
	if _, err := f.totp.Start(ctx, ada, "ada@example.org"); err != nil {
		t.Fatal(err)
	}
	if err := f.totp.Disable(ctx, ada); !errors.Is(err, totp.ErrNotEnabled) {
		t.Fatalf("disable a pending enrolment: %v", err)
	}
	grant := storage.StaffRole{UserID: ada, Role: principal.Support, GrantedAt: f.clock.now}
	if _, err := f.store.GrantRole(ctx, grant); err != nil {
		t.Fatal(err)
	}
	f.enroll(t, ada)
	if err := f.totp.Disable(ctx, ada); !errors.Is(err, totp.ErrStaffFactor) {
		t.Fatalf("disable as staff: %v", err)
	}
	f.enabled(t, ada, true)
	f.left(t, ada, recovery.Count)

	if err := f.store.RemoveRole(ctx, ada, principal.Support); err != nil {
		t.Fatal(err)
	}
	if err := f.totp.Disable(ctx, ada); err != nil {
		t.Fatal(err)
	}
	f.enabled(t, ada, false)
	f.left(t, ada, 0)
}

func TestReopen(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	ada := f.user(t, "ada@example.org")
	_, codes := f.enroll(t, ada)
	f.clock.now = f.clock.now.Add(time.Minute)

	if _, err := f.totp.Reopen(ctx, ada, "ada@example.org", codes[0]); !errors.Is(err, totp.ErrNotStaff) {
		t.Fatalf("reopen by a user of the product: %v", err)
	}
	f.enabled(t, ada, true)
	f.left(t, ada, recovery.Count)
	if _, err := f.store.GrantRole(ctx, storage.StaffRole{UserID: ada, Role: principal.Support, GrantedAt: f.clock.now}); err != nil {
		t.Fatal(err)
	}
	old, codes := f.enroll(t, ada) // the first role removed the former factor

	if _, err := f.totp.Reopen(ctx, ada, "ada@example.org", "AAAA-AAAA-AAAA-AAAA"); !errors.Is(err, recovery.ErrInvalidCode) {
		t.Fatalf("unknown code: %v", err)
	}
	if _, err := f.totp.Reopen(ctx, ada, "ada@example.org", "nope"); !errors.Is(err, recovery.ErrInvalidCode) {
		t.Fatalf("malformed code: %v", err)
	}
	f.enabled(t, ada, true)

	enrolment, err := f.totp.Reopen(ctx, ada, "ada@example.org", strings.ToLower(codes[0]))
	if err != nil || enrolment.Secret == old {
		t.Fatalf("Reopen() = %v", err)
	}
	f.enabled(t, ada, false)
	f.left(t, ada, recovery.Count-1)
	if err := f.totp.Verify(ctx, ada, code(t, old, f.clock.now)); !errors.Is(err, totp.ErrNotEnabled) {
		t.Fatalf("the old secret: %v", err)
	}
	if _, err := f.totp.Reopen(ctx, ada, "ada@example.org", codes[0]); !errors.Is(err, recovery.ErrInvalidCode) {
		t.Fatalf("the same code again: %v", err)
	}
	newCodes, err := f.totp.Confirm(ctx, ada, code(t, enrolment.Secret, f.clock.now))
	if err != nil || slices.Contains(newCodes, codes[1]) {
		t.Fatalf("confirm after a recovery: %v", err)
	}
	if _, err := f.totp.Reopen(ctx, ada, "ada@example.org", codes[1]); !errors.Is(err, recovery.ErrInvalidCode) {
		t.Fatalf("a code of the replaced set: %v", err)
	}
}
