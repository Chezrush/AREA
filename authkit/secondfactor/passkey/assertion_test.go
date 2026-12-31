package passkey_test

import (
	"context"
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"log/slog"
	"slices"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Chezrush/AREA/authkit/secondfactor/passkey"
	"github.com/Chezrush/AREA/authkit/session"
	"github.com/Chezrush/AREA/authkit/storage"
	"github.com/Chezrush/AREA/authkit/storage/postgres"
)

var _ session.Proof = passkey.Proof{}

// get answers navigator.credentials.get, counting one use more unless the counter stays at 0.
func (a *authenticator) get(t *testing.T, ceremony passkey.Ceremony) []byte {
	t.Helper()
	if a.counter > 0 {
		a.counter++
	}
	clientData := a.clientData(t, "webauthn.get", read(t, ceremony).Challenge)
	authData := a.data(a.flags)
	clientHash := sha256.Sum256(clientData)
	signed := sha256.Sum256(slices.Concat(authData, clientHash[:]))
	signature, err := ecdsa.SignASN1(rand.Reader, a.key, signed[:])
	if err != nil {
		t.Fatal(err)
	}
	return a.credential(t, map[string]any{
		"clientDataJSON":    b64(clientData),
		"authenticatorData": b64(authData),
		"signature":         b64(signature),
		"userHandle":        b64(a.userHandle),
	})
}

// signIn runs a second step with the authenticator.
func (f fixture) signIn(t *testing.T, user storage.User, a *authenticator) error {
	t.Helper()
	ceremony, err := f.passkeys.BeginSecondStep(context.Background(), user.ID, "challenge")
	if err != nil {
		t.Fatal(err)
	}
	return f.passkeys.VerifySecondStep(context.Background(), user.ID, "challenge", a.get(t, ceremony))
}

func TestSecondStep(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	user, other := f.user(t, "a@area.example"), f.user(t, "b@area.example")
	key, otherKey := newAuthenticator(t), newAuthenticator(t)
	key.counter = 5
	f.register(t, user, key)
	f.register(t, other, otherKey)

	f.clock.now = f.clock.now.Add(time.Hour)
	if err := f.signIn(t, user, key); err != nil {
		t.Fatalf("%v\n%s", err, f.logs)
	}
	list, err := f.passkeys.List(ctx, user.ID)
	if err != nil || !list[0].LastUsedAt.Equal(f.clock.now) {
		t.Errorf("last use = %+v, %v", list, err)
	}

	wrong := map[string]func(*authenticator){
		"wrong origin": func(a *authenticator) { a.origin = "https://evil.example" },
		"wrong host":   func(a *authenticator) { a.rpID = "evil.example" },
		"wrong handle": func(a *authenticator) { a.userHandle = []byte("someone") },
		"wrong key":    func(a *authenticator) { a.key = otherKey.key },
		"unknown ID":   func(a *authenticator) { a.id = []byte("unknown") },
	}
	for name, change := range wrong {
		changed := *key
		change(&changed)
		if err := f.signIn(t, user, &changed); !errors.Is(err, passkey.ErrRejected) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if err := f.signIn(t, user, otherKey); !errors.Is(err, passkey.ErrRejected) {
		t.Errorf("credential of another account: %v", err)
	}

	begin := func() passkey.Ceremony {
		ceremony, err := f.passkeys.BeginSecondStep(ctx, user.ID, "challenge")
		if err != nil {
			t.Fatal(err)
		}
		return ceremony
	}
	verify := func(challenge string, answer []byte) error {
		return f.passkeys.VerifySecondStep(ctx, user.ID, challenge, answer)
	}
	key.counter = 20
	old := begin()
	begin()
	if err := verify("challenge", key.get(t, old)); !errors.Is(err, passkey.ErrRejected) {
		t.Errorf("assertion of another challenge: %v", err)
	}
	answer := key.get(t, begin())
	if err := verify("another challenge", answer); !errors.Is(err, passkey.ErrNoCeremony) {
		t.Errorf("another sign-in: %v", err)
	}
	if err := f.passkeys.Reauthentication("challenge", answer).Verify(ctx, user); !errors.Is(err, passkey.ErrNoCeremony) {
		t.Errorf("used for re-authentication: %v", err)
	}
	if err := verify("challenge", answer); err != nil {
		t.Fatal(err)
	}
	if err := verify("challenge", answer); !errors.Is(err, passkey.ErrNoCeremony) {
		t.Errorf("replayed: %v", err)
	}
	answer = key.get(t, begin())
	f.clock.now = f.clock.now.Add(5 * time.Minute)
	if err := verify("challenge", answer); !errors.Is(err, passkey.ErrNoCeremony) {
		t.Errorf("expired: %v", err)
	}
}

func TestSignCounter(t *testing.T) {
	f := newFixture(t)
	user := f.user(t, "a@area.example")

	// An authenticator without a counter stays at 0.
	without := newAuthenticator(t)
	f.register(t, user, without)
	for range 2 {
		if err := f.signIn(t, user, without); err != nil {
			t.Fatal(err)
		}
	}

	key := newAuthenticator(t)
	key.counter = 10
	f.register(t, user, key)
	clone := *key
	if err := f.signIn(t, user, key); err != nil { // 11
		t.Fatal(err)
	}
	for _, counter := range []uint32{10, 4} { // gives 11 again, then 5
		clone.counter = counter
		if err := f.signIn(t, user, &clone); !errors.Is(err, passkey.ErrCloned) || !errors.Is(err, passkey.ErrRejected) {
			t.Errorf("counter after %d: %v", counter, err)
		}
	}
	clone.counter = 0
	if err := f.signIn(t, user, &clone); !errors.Is(err, passkey.ErrCloned) {
		t.Errorf("back to 0: %v", err)
	}
	if !strings.Contains(f.logs.String(), "passkey.possible_clone") {
		t.Errorf("not logged: %s", f.logs)
	}
	if err := f.signIn(t, user, key); err != nil {
		t.Fatalf("the refusals changed the counter: %v", err)
	}
}

// Staff are verified by their authenticator, and need TOTP to use it.
func TestStaffAssertion(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	user := f.user(t, "a@area.example")
	key := newAuthenticator(t)
	f.staff(t, user)
	f.totp(t, user)
	f.register(t, user, key)
	ceremony, err := f.passkeys.BeginSecondStep(ctx, user.ID, "challenge")
	if err != nil {
		t.Fatal(err)
	}
	f.pending(t, user, true)
	if err := f.passkeys.VerifySecondStep(ctx, user.ID, "challenge", key.get(t, ceremony)); !errors.Is(err, passkey.ErrStaffNeedsTOTP) {
		t.Errorf("verify without TOTP: %v", err)
	}
	if _, err := f.passkeys.BeginSecondStep(ctx, user.ID, "challenge"); !errors.Is(err, passkey.ErrStaffNeedsTOTP) {
		t.Errorf("begin without TOTP: %v", err)
	}

	f.pending(t, user, false)
	ceremony, err = f.passkeys.BeginSecondStep(ctx, user.ID, "challenge")
	if err != nil {
		t.Fatal(err)
	}
	if got := read(t, ceremony).UserVerification; got != "required" {
		t.Errorf("assertion verification = %q", got)
	}
	key.flags = userPresent
	if err := f.signIn(t, user, key); !errors.Is(err, passkey.ErrRejected) {
		t.Errorf("assertion without verification: %v", err)
	}
}

// removing deletes the passkey just before its use is recorded.
type removing struct {
	*postgres.Store
	pool *pgxpool.Pool
}

func (r removing) UsePasskey(ctx context.Context, passkeyID uuid.UUID, signCount uint32, backupState bool, at time.Time) error {
	if _, err := r.pool.Exec(ctx, `DELETE FROM webauthn_credentials WHERE id = $1`, passkeyID.String()); err != nil {
		return err
	}
	return r.Store.UsePasskey(ctx, passkeyID, signCount, backupState, at)
}

func TestAPasskeyRemovedDuringItsAssertionIsNoClone(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	user := f.user(t, "a@area.example")
	key := newAuthenticator(t)
	f.register(t, user, key)
	rp := passkey.RelyingParty{ID: rpID, Name: "AREA", Origins: []string{origin}}
	service, err := passkey.New(rp, removing{f.store, f.pool}, secrets{}, f.clock, slog.New(slog.NewTextHandler(f.logs, nil)))
	if err != nil {
		t.Fatal(err)
	}
	ceremony, err := service.BeginSecondStep(ctx, user.ID, "challenge")
	if err != nil {
		t.Fatal(err)
	}
	err = service.VerifySecondStep(ctx, user.ID, "challenge", key.get(t, ceremony))
	if !errors.Is(err, passkey.ErrRejected) || errors.Is(err, passkey.ErrCloned) {
		t.Errorf("removed meanwhile: %v", err)
	}
	if strings.Contains(f.logs.String(), "possible_clone") {
		t.Errorf("logged as a clone: %s", f.logs)
	}
}

func TestReauthentication(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	user := f.user(t, "a@area.example")
	key := newAuthenticator(t)
	f.register(t, user, key)

	ceremony, err := f.passkeys.BeginReauthentication(ctx, user.ID, "token")
	if err != nil {
		t.Fatal(err)
	}
	var proof session.Proof = f.passkeys.Reauthentication("token", key.get(t, ceremony))
	if err := proof.Verify(ctx, user); err != nil {
		t.Fatalf("%v\n%s", err, f.logs)
	}
	if err := proof.Verify(ctx, user); !errors.Is(err, passkey.ErrNoCeremony) {
		t.Errorf("replayed: %v", err)
	}
}

func TestAStaffPasskeyIsUsableOnlyBesideTOTP(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	user := f.user(t, "staff@area.example")
	usable := func(want bool) {
		t.Helper()
		if got, err := f.passkeys.Usable(ctx, user.ID); err != nil || got != want {
			t.Fatalf("Usable() = %t, %v, want %t", got, err, want)
		}
	}
	f.staff(t, user)
	f.totp(t, user)
	usable(false)
	f.register(t, user, newAuthenticator(t))
	usable(true)
	f.pending(t, user, true)
	usable(false)
}

func TestReauthenticationRequiresAVerifiedUser(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	user := f.user(t, "a@area.example")
	key := newAuthenticator(t)
	f.register(t, user, key)

	ceremony, err := f.passkeys.BeginReauthentication(ctx, user.ID, "session")
	if err != nil {
		t.Fatal(err)
	}
	if got := read(t, ceremony).UserVerification; got != "required" {
		t.Fatalf("userVerification = %q", got)
	}
	key.flags = userPresent
	err = f.passkeys.Reauthentication("session", key.get(t, ceremony)).Verify(ctx, user)
	if !errors.Is(err, passkey.ErrRejected) {
		t.Fatalf("Verify() without user verification = %v", err)
	}
}
