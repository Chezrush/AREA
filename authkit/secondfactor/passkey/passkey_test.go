package passkey_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Chezrush/AREA/authkit/internal/pgtest"
	"github.com/Chezrush/AREA/authkit/principal"
	"github.com/Chezrush/AREA/authkit/secondfactor/passkey"
	"github.com/Chezrush/AREA/authkit/secondfactor/recovery"
	"github.com/Chezrush/AREA/authkit/secondfactor/totp"
	"github.com/Chezrush/AREA/authkit/storage"
	"github.com/Chezrush/AREA/authkit/storage/postgres"
)

const (
	rpID   = "area.example"
	origin = "https://area.example"
	// The origin of an Android app signed by a certificate whose SHA-256 is 32 bytes of 0x07.
	androidOrigin = "android:apk-key-hash:BwcHBwcHBwcHBwcHBwcHBwcHBwcHBwcHBwcHBwcHBwc"
)

// secrets stands in for platform/crypto, which authkit cannot import.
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

type clock struct{ now time.Time }

func (c *clock) Now() time.Time { return c.now }

type fixture struct {
	pool     *pgxpool.Pool
	store    *postgres.Store
	clock    *clock
	passkeys *passkey.Passkeys
	logs     *bytes.Buffer
}

func newFixture(t *testing.T) fixture {
	t.Helper()
	pool := pgtest.NewMigratedPool(t)
	f := fixture{pool: pool, store: postgres.New(pool), clock: &clock{now: time.Date(2027, 1, 5, 12, 0, 0, 0, time.UTC)}, logs: &bytes.Buffer{}}
	f.passkeys = f.relyingParty(t, rpID, origin)
	return f
}

func (f fixture) relyingParty(t *testing.T, id string, origins ...string) *passkey.Passkeys {
	t.Helper()
	rp := passkey.RelyingParty{ID: id, Name: "AREA", Origins: origins}
	service, err := passkey.New(rp, f.store, secrets{}, f.clock, slog.New(slog.NewTextHandler(f.logs, nil)))
	if err != nil {
		t.Fatal(err)
	}
	return service
}

func (f fixture) user(t *testing.T, email string) storage.User {
	t.Helper()
	user, err := f.store.CreateAccount(context.Background(), storage.NewAccount{
		ID: uuid.New(), Email: email, PasswordHash: "h", ConfirmationID: uuid.New(), TokenHash: secrets{}.HashToken(email),
		TokenExpiresAt: f.clock.now.Add(time.Hour), CreatedAt: f.clock.now,
	})
	if err != nil {
		t.Fatal(err)
	}
	return user
}

func (f fixture) staff(t *testing.T, user storage.User) {
	t.Helper()
	_, err := f.store.GrantRole(context.Background(), storage.StaffRole{UserID: user.ID, Role: principal.Support, GrantedAt: f.clock.now})
	if err != nil {
		t.Fatal(err)
	}
}

// totp gives the account a confirmed TOTP secret, without going through an application.
func (f fixture) totp(t *testing.T, user storage.User) {
	t.Helper()
	_, err := f.pool.Exec(context.Background(),
		`INSERT INTO totp_credentials (user_id, secret_sealed, key_id, confirmed_at) VALUES ($1, 'sealed', 'k', $2)`,
		user.ID.String(), f.clock.now)
	if err != nil {
		t.Fatal(err)
	}
}

func (f fixture) register(t *testing.T, user storage.User, a *authenticator) passkey.Registered {
	t.Helper()
	ctx := context.Background()
	ceremony, err := f.passkeys.BeginRegistration(ctx, user, "session")
	if err != nil {
		t.Fatal(err)
	}
	registered, err := f.passkeys.FinishRegistration(ctx, user.ID, "session", "Key", a.create(t, ceremony))
	if err != nil {
		t.Fatalf("%v\n%s", err, f.logs)
	}
	return registered
}

func (f fixture) codes(t *testing.T, user storage.User, want int) {
	t.Helper()
	got, err := f.store.CountRecoveryCodes(context.Background(), user.ID)
	if err != nil || got != want {
		t.Fatalf("recovery codes = %d, %v, want %d", got, err, want)
	}
}

func TestRegisterListRenameDelete(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	user, other := f.user(t, "a@area.example"), f.user(t, "b@area.example")

	ceremony, err := f.passkeys.BeginRegistration(ctx, user, "session")
	if err != nil {
		t.Fatal(err)
	}
	o := read(t, ceremony)
	if o.AuthenticatorSelection.UserVerification != "preferred" || o.AuthenticatorSelection.ResidentKey != "preferred" || o.Attestation != "none" {
		t.Errorf("options = %s", ceremony.Options)
	}
	if o.User.ID == "" || strings.Contains(o.User.ID, user.ID.String()) || !ceremony.ExpiresAt.Equal(f.clock.now.Add(5*time.Minute)) {
		t.Errorf("handle = %q, expires at %v", o.User.ID, ceremony.ExpiresAt)
	}

	key := newAuthenticator(t)
	key.flags |= backupEligible | backedUp
	registered := f.register(t, user, key)
	if len(registered.RecoveryCodes) != recovery.Count || !registered.Passkey.Synced {
		t.Errorf("first factor = %+v", registered)
	}
	f.codes(t, user, recovery.Count)
	second := f.register(t, user, newAuthenticator(t))
	if second.RecoveryCodes != nil || second.Passkey.Synced {
		t.Errorf("second passkey = %+v", second)
	}
	// The handle stays, and the passkeys are excluded from the next registration.
	next, err := f.passkeys.BeginRegistration(ctx, user, "session")
	if err != nil {
		t.Fatal(err)
	}
	if again := read(t, next); again.User.ID != o.User.ID || len(again.ExcludeCredentials) != 2 || again.Challenge == o.Challenge {
		t.Errorf("next options = %s", next.Options)
	}
	var transports []string
	if err := f.pool.QueryRow(ctx, `SELECT transports FROM webauthn_credentials LIMIT 1`).Scan(&transports); err != nil || strings.Join(transports, ",") != "usb" {
		t.Errorf("transports = %v, %v", transports, err)
	}

	id := registered.Passkey.ID
	for name, err := range map[string]error{
		"rename another's": f.passkeys.Rename(ctx, other.ID, id, "Mine"),
		"delete another's": f.passkeys.Delete(ctx, other.ID, id),
		"another host":     f.relyingParty(t, "admin.area.example", "https://admin.area.example").Delete(ctx, user.ID, id),
	} {
		if !errors.Is(err, passkey.ErrNotFound) {
			t.Errorf("%s: %v", name, err)
		}
	}
	for _, name := range []string{"", "  ", strings.Repeat("é", 65), "a\nb"} {
		if err := f.passkeys.Rename(ctx, user.ID, id, name); !errors.Is(err, passkey.ErrName) {
			t.Errorf("rename to %q: %v", name, err)
		}
	}
	if err := f.passkeys.Rename(ctx, user.ID, id, " Laptop "); err != nil {
		t.Fatal(err)
	}
	list, err := f.passkeys.List(ctx, user.ID)
	if err != nil || len(list) != 2 || list[0].Name != "Laptop" || !list[0].CreatedAt.Equal(f.clock.now) || !list[0].LastUsedAt.IsZero() {
		t.Fatalf("list = %+v, %v", list, err)
	}

	if err := f.passkeys.Delete(ctx, user.ID, id); err != nil {
		t.Fatal(err)
	}
	f.codes(t, user, recovery.Count)
	if err := f.passkeys.Delete(ctx, user.ID, second.Passkey.ID); err != nil {
		t.Fatal(err)
	}
	f.codes(t, user, 0) // no factor left
}

func TestRegistrationRefused(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	user := f.user(t, "a@area.example")

	for name, change := range map[string]func(*authenticator){
		"wrong origin": func(a *authenticator) { a.origin = "https://evil.example" },
		"wrong host":   func(a *authenticator) { a.rpID = "evil.example" },
		"not present":  func(a *authenticator) { a.flags = 0 },
	} {
		ceremony, err := f.passkeys.BeginRegistration(ctx, user, "session")
		if err != nil {
			t.Fatal(err)
		}
		key := newAuthenticator(t)
		change(key)
		if _, err := f.passkeys.FinishRegistration(ctx, user.ID, "session", "Key", key.create(t, ceremony)); !errors.Is(err, passkey.ErrRejected) {
			t.Errorf("%s: %v", name, err)
		}
	}

	old, err := f.passkeys.BeginRegistration(ctx, user, "session")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.passkeys.BeginRegistration(ctx, user, "session"); err != nil {
		t.Fatal(err)
	}
	key := newAuthenticator(t)
	if _, err := f.passkeys.FinishRegistration(ctx, user.ID, "session", "Key", key.create(t, old)); !errors.Is(err, passkey.ErrRejected) {
		t.Errorf("wrong challenge: %v", err)
	}
	for name, response := range map[string]string{"not JSON": "nope", "too large": strings.Repeat(" ", 1<<17)} {
		if _, err := f.passkeys.BeginRegistration(ctx, user, "session"); err != nil {
			t.Fatal(err)
		}
		if _, err := f.passkeys.FinishRegistration(ctx, user.ID, "session", "Key", []byte(response)); !errors.Is(err, passkey.ErrRejected) {
			t.Errorf("%s: %v", name, err)
		}
	}

	ceremony, err := f.passkeys.BeginRegistration(ctx, user, "session")
	if err != nil {
		t.Fatal(err)
	}
	answer := key.create(t, ceremony)
	finish := func(userID uuid.UUID, binding string) error {
		_, err := f.passkeys.FinishRegistration(ctx, userID, binding, "Key", answer)
		return err
	}
	if err := finish(user.ID, "another session"); !errors.Is(err, passkey.ErrNoCeremony) {
		t.Errorf("another session: %v", err)
	}
	if err := finish(f.user(t, "b@area.example").ID, "session"); !errors.Is(err, passkey.ErrNoCeremony) {
		t.Errorf("another account: %v", err)
	}
	if err := finish(user.ID, "session"); err != nil {
		t.Fatal(err)
	}
	if err := finish(user.ID, "session"); !errors.Is(err, passkey.ErrNoCeremony) {
		t.Errorf("replayed: %v", err)
	}

	// The same credential again.
	ceremony, err = f.passkeys.BeginRegistration(ctx, user, "session")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.passkeys.FinishRegistration(ctx, user.ID, "session", "Key", key.create(t, ceremony)); !errors.Is(err, passkey.ErrAlreadyRegistered) {
		t.Errorf("same credential: %v", err)
	}

	ceremony, err = f.passkeys.BeginRegistration(ctx, user, "session")
	if err != nil {
		t.Fatal(err)
	}
	answer = newAuthenticator(t).create(t, ceremony)
	f.clock.now = f.clock.now.Add(5 * time.Minute)
	if err := finish(user.ID, "session"); !errors.Is(err, passkey.ErrNoCeremony) {
		t.Errorf("expired: %v", err)
	}
}

func TestStaff(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	user := f.user(t, "a@area.example")
	f.staff(t, user)

	if _, err := f.passkeys.BeginRegistration(ctx, user, "session"); !errors.Is(err, passkey.ErrStaffNeedsTOTP) {
		t.Fatalf("without TOTP: %v", err)
	}
	f.totp(t, user)
	ceremony, err := f.passkeys.BeginRegistration(ctx, user, "session")
	if err != nil {
		t.Fatal(err)
	}
	if got := read(t, ceremony).AuthenticatorSelection.UserVerification; got != "required" {
		t.Errorf("registration verification = %q", got)
	}
	unverified := newAuthenticator(t)
	unverified.flags = userPresent
	if _, err := f.passkeys.FinishRegistration(ctx, user.ID, "session", "Key", unverified.create(t, ceremony)); !errors.Is(err, passkey.ErrRejected) {
		t.Errorf("registration without verification: %v", err)
	}

	key := newAuthenticator(t)
	registered := f.register(t, user, key)
	if registered.RecoveryCodes != nil {
		t.Error("a passkey added to TOTP gave recovery codes")
	}
	if err := f.passkeys.Delete(ctx, user.ID, registered.Passkey.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.store.TOTPCredential(ctx, user.ID); err != nil {
		t.Errorf("TOTP went with the passkey: %v", err)
	}
}

// pending puts the TOTP secret of an account back to unconfirmed, as a reopened enrollment does,
// or confirms it again.
func (f fixture) pending(t *testing.T, user storage.User, pending bool) {
	t.Helper()
	_, err := f.pool.Exec(context.Background(),
		`UPDATE totp_credentials SET confirmed_at = CASE WHEN $2 THEN NULL ELSE $3::timestamptz END WHERE user_id = $1`,
		user.ID.String(), pending, f.clock.now)
	if err != nil {
		t.Fatal(err)
	}
}

// A member of the staff whose enrollment is reopened keeps their passkeys, unusable until then.
func TestStaffWithoutTOTPCannotRemoveAPasskey(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	user := f.user(t, "a@area.example")
	f.staff(t, user)
	f.totp(t, user)
	registered := f.register(t, user, newAuthenticator(t))
	f.pending(t, user, true)

	if err := f.passkeys.Delete(ctx, user.ID, registered.Passkey.ID); !errors.Is(err, passkey.ErrStaffNeedsTOTP) {
		t.Fatalf("delete without TOTP: %v", err)
	}
	f.pending(t, user, false)
	if err := f.passkeys.Delete(ctx, user.ID, registered.Passkey.ID); err != nil {
		t.Fatal(err)
	}
}

// A passkey of a former relying party does not show, but still asks for a second step.
func TestSecondFactorOnAnyHost(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	user := f.user(t, "a@area.example")
	moved := f.relyingParty(t, "new.example", "https://new.example")
	has := func(want bool) {
		t.Helper()
		if got, err := moved.HasSecondFactor(ctx, user.ID); err != nil || got != want {
			t.Fatalf("HasSecondFactor() = %v, %v, want %v", got, err, want)
		}
	}
	has(false)
	f.register(t, user, newAuthenticator(t))
	has(true)
	if list, err := moved.List(ctx, user.ID); err != nil || len(list) != 0 {
		t.Fatalf("list on the new host = %+v, %v", list, err)
	}
}

func TestRecoveryCodesLastAsLongAsAFactor(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	user := f.user(t, "a@area.example")
	logger := slog.New(slog.DiscardHandler)
	codes := recovery.New(f.store, secrets{}, f.clock, logger)
	authenticatorApp := totp.New(f.store, nil, secrets{}, f.clock, "AREA", logger)

	registered := f.register(t, user, newAuthenticator(t))
	if _, err := codes.Regenerate(ctx, user.ID); err != nil {
		t.Fatalf("regenerate with a passkey only: %v", err)
	}
	f.totp(t, user)
	if err := authenticatorApp.Disable(ctx, user.ID); err != nil {
		t.Fatal(err)
	}
	f.codes(t, user, recovery.Count)

	f.totp(t, user)
	if err := f.passkeys.Delete(ctx, user.ID, registered.Passkey.ID); err != nil {
		t.Fatal(err)
	}
	f.codes(t, user, recovery.Count)
	if err := authenticatorApp.Disable(ctx, user.ID); err != nil {
		t.Fatal(err)
	}
	f.codes(t, user, 0)
	if _, err := codes.Regenerate(ctx, user.ID); !errors.Is(err, recovery.ErrNotEnabled) {
		t.Errorf("regenerate without a factor: %v", err)
	}
}

func TestRelyingParty(t *testing.T) {
	valid := []passkey.RelyingParty{
		{ID: "localhost", Name: "AREA", Origins: []string{"http://localhost:8080"}},
		{ID: "area.example", Name: "AREA", Origins: []string{"https://area.example", "https://www.area.example:8443"}},
		{ID: rpID, Name: "AREA", Origins: []string{origin, androidOrigin}},
	}
	for _, rp := range valid {
		if err := rp.Validate(); err != nil {
			t.Errorf("%+v: %v", rp, err)
		}
	}
	for name, rp := range map[string]passkey.RelyingParty{
		"no ID":           {Name: "AREA", Origins: []string{origin}},
		"an address":      {ID: "127.0.0.1", Name: "AREA", Origins: []string{"https://127.0.0.1"}},
		"a URL as ID":     {ID: origin, Name: "AREA", Origins: []string{origin}},
		"no name":         {ID: rpID, Origins: []string{origin}},
		"no origin":       {ID: rpID, Name: "AREA"},
		"a path":          {ID: rpID, Name: "AREA", Origins: []string{origin + "/"}},
		"plain http":      {ID: rpID, Name: "AREA", Origins: []string{"http://area.example"}},
		"another domain":  {ID: rpID, Name: "AREA", Origins: []string{"https://evilarea.example"}},
		"the parent":      {ID: "admin.area.example", Name: "AREA", Origins: []string{origin}},
		"not an origin":   {ID: rpID, Name: "AREA", Origins: []string{"area.example"}},
		"an upper case":   {ID: rpID, Name: "AREA", Origins: []string{"https://Area.example"}},
		"user in the URL": {ID: rpID, Name: "AREA", Origins: []string{"https://a@area.example"}},
		"an app alone":    {ID: rpID, Name: "AREA", Origins: []string{androidOrigin}},
		"a short hash":    {ID: rpID, Name: "AREA", Origins: []string{origin, "android:apk-key-hash:abc"}},
		"a padded hash":   {ID: rpID, Name: "AREA", Origins: []string{origin, androidOrigin + "="}},
		"a hex hash":      {ID: rpID, Name: "AREA", Origins: []string{origin, "android:apk-key-hash:" + strings.Repeat("ab", 32)}},
	} {
		if rp.Validate() == nil {
			t.Errorf("%s was accepted", name)
		}
	}
}

// The removal of TOTP is reported, and says whether a passkey keeps the second step.
func TestRemovingTOTPSaysWhetherAPasskeyRemains(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	reporting := f.store.WithOutbox(postgres.NewOutbox(noQueue{}))
	authenticatorApp := totp.New(reporting, nil, secrets{}, f.clock, "AREA", slog.New(slog.DiscardHandler))
	alone, both := f.user(t, "a@area.example"), f.user(t, "b@area.example")
	f.register(t, both, newAuthenticator(t))

	for user, remains := range map[uuid.UUID]bool{alone.ID: false, both.ID: true} {
		f.totp(t, storage.User{ID: user})
		if err := authenticatorApp.Disable(ctx, user); err != nil {
			t.Fatal(err)
		}
		var id string
		err := f.pool.QueryRow(ctx, `SELECT id::text FROM outbox_events WHERE user_id = $1 AND kind = 'factor_disabled'`, user.String()).Scan(&id)
		if err != nil {
			t.Fatal(err)
		}
		pending, err := f.store.Event(ctx, uuid.MustParse(id))
		if err != nil || pending.FactorRemains != remains {
			t.Errorf("event = %+v, %v, want remains %v", pending, err, remains)
		}
	}
}

// noQueue drops the jobs: the events are read from the table.
type noQueue struct{}

func (noQueue) EnqueueTx(context.Context, pgx.Tx, uuid.UUID) error { return nil }

// joining gives the account its first role while its passkey is being stored.
type joining struct {
	*postgres.Store
	join func()
}

func (j joining) CreatePasskey(ctx context.Context, p storage.Passkey, codeHashes [][]byte) (bool, error) {
	j.join()
	return j.Store.CreatePasskey(ctx, p, codeHashes)
}

func TestAPasskeyRegisteredWhileTheFirstRoleIsGivenIsNotKept(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	user := f.user(t, "a@area.example")
	rp := passkey.RelyingParty{ID: rpID, Name: "AREA", Origins: []string{origin}}
	service, err := passkey.New(rp, joining{Store: f.store, join: func() { f.staff(t, user) }}, secrets{}, f.clock, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	ceremony, err := service.BeginRegistration(ctx, user, "session")
	if err != nil {
		t.Fatal(err)
	}
	_, err = service.FinishRegistration(ctx, user.ID, "session", "Key", newAuthenticator(t).create(t, ceremony))
	if !errors.Is(err, passkey.ErrStaffNeedsTOTP) {
		t.Fatalf("FinishRegistration() = %v", err)
	}
	if kept, err := f.store.HasSecondFactor(ctx, user.ID); err != nil || kept {
		t.Fatalf("a factor was kept: %v", err)
	}
	f.codes(t, user, 0)
}

// An Android app signs with the origin of its certificate, not with that of the site.
func TestAndroidAppOrigin(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	f.passkeys = f.relyingParty(t, rpID, origin, androidOrigin)
	user := f.user(t, "a@area.example")
	app := newAuthenticator(t)
	app.origin = androidOrigin
	f.register(t, user, app)

	ceremony, err := f.passkeys.BeginSecondStep(ctx, user.ID, "challenge")
	if err != nil {
		t.Fatal(err)
	}
	if err := f.passkeys.VerifySecondStep(ctx, user.ID, "challenge", app.get(t, ceremony)); err != nil {
		t.Fatalf("%v\n%s", err, f.logs)
	}

	// An app signed by another certificate has another origin.
	app.origin = "android:apk-key-hash:CAgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAg"
	ceremony, err = f.passkeys.BeginSecondStep(ctx, user.ID, "other challenge")
	if err != nil {
		t.Fatal(err)
	}
	if err := f.passkeys.VerifySecondStep(ctx, user.ID, "other challenge", app.get(t, ceremony)); !errors.Is(err, passkey.ErrRejected) {
		t.Errorf("another app: %v, want ErrRejected", err)
	}
}
