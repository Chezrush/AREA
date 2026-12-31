package secondfactor_test

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"log/slog"
	"slices"
	"testing"
	"time"
	"uuid"

	"github.com/Chezrush/AREA/authkit/internal/pgtest"
	"github.com/Chezrush/AREA/authkit/principal"
	"github.com/Chezrush/AREA/authkit/secondfactor"
	"github.com/Chezrush/AREA/authkit/session"
	"github.com/Chezrush/AREA/authkit/storage"
	"github.com/Chezrush/AREA/authkit/storage/postgres"
)

type secrets struct{}

func (secrets) NewToken() string {
	b := make([]byte, 32)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func (secrets) HashToken(value string) []byte {
	sum := sha256.Sum256([]byte(value))
	return sum[:]
}

type clock struct{ now time.Time }

func (c clock) Now() time.Time { return c.now }

// key is a method that another package could add: it takes the code "open".
type key struct {
	name     string
	enrolled bool
}

func (k key) Name() string                                      { return k.name }
func (k key) Enrolled(context.Context, uuid.UUID) (bool, error) { return k.enrolled, nil }
func (k key) Pass(ctx context.Context, _ uuid.UUID, proof secondfactor.Proof, open secondfactor.Opener) error {
	if proof.Code != "open" {
		return secondfactor.ErrRefused
	}
	return open(ctx, nil)
}

func TestTheMethodsOfTheAccountMakeTheChallenge(t *testing.T) {
	ctx := context.Background()
	store := postgres.New(pgtest.NewMigratedPool(t))
	now := clock{time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)}
	user, err := store.CreateAccount(ctx, storage.NewAccount{
		ID: uuid.NewV7(), Email: "ada@example.org", PasswordHash: "hash", ConfirmationID: uuid.NewV7(),
		TokenHash: secrets{}.HashToken("t"), TokenExpiresAt: now.now.Add(time.Hour), CreatedAt: now.now,
	})
	if err != nil {
		t.Fatal(err)
	}
	sessions := session.New(store, secrets{}, now, session.Settings{User: session.Lifetimes{Idle: time.Hour, Max: time.Hour}})
	login := func(methods ...secondfactor.Method) *secondfactor.Login {
		return secondfactor.New(store, sessions, secrets{}, now, slog.New(slog.DiscardHandler), methods...)
	}

	// Without a factor, a usable method asks for no second step.
	spare := key{name: "spare", enrolled: true}
	if challenge, err := login(spare).Challenge(ctx, user.ID, false); err != nil || challenge != nil {
		t.Fatalf("Challenge() = %v, %v", challenge, err)
	}

	passkey := storage.Passkey{
		ID: uuid.NewV7(), UserID: user.ID, RPID: "localhost", CredentialID: []byte("credential"),
		PublicKey: []byte("key"), Transports: []string{}, Name: "key", CreatedAt: now.now,
	}
	if _, err := store.CreatePasskey(ctx, passkey, nil); err != nil {
		t.Fatal(err)
	}
	// A factor that no method offers gives a challenge that nothing passes, not a session.
	if challenge, err := login(key{name: "none"}).Challenge(ctx, user.ID, false); err != nil || challenge == nil || len(challenge.Methods) != 0 {
		t.Fatalf("Challenge() = %v, %v", challenge, err)
	}

	added := login(key{name: session.Passkey, enrolled: true}, spare)
	challenge, err := added.Challenge(ctx, user.ID, false)
	if err != nil || !slices.Equal(challenge.Methods, []string{"passkey", "spare"}) {
		t.Fatalf("Challenge() = %v, %v", challenge, err)
	}
	if _, err := added.Complete(ctx, challenge.Token, session.Passkey, secondfactor.Proof{Code: "shut"}); !errors.Is(err, secondfactor.ErrRefused) {
		t.Fatalf("a wrong proof: %v", err)
	}
	done, err := added.Complete(ctx, challenge.Token, session.Passkey, secondfactor.Proof{Code: "open"})
	if err != nil {
		t.Fatal(err)
	}
	live, err := sessions.Validate(ctx, done.Token)
	if err != nil || live.Level != session.TwoSteps || live.SecondFactor.Method != session.Passkey {
		t.Fatalf("Validate() = %+v, %v", live.SecondFactor, err)
	}
	if _, err := added.Complete(ctx, challenge.Token, session.Passkey, secondfactor.Proof{Code: "open"}); !errors.Is(err, secondfactor.ErrChallengeExpired) {
		t.Fatalf("a used challenge: %v", err)
	}
}

func TestABackOfficeSignInIsOnlyForTheStaff(t *testing.T) {
	ctx := context.Background()
	store := postgres.New(pgtest.NewMigratedPool(t))
	now := clock{time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)}
	user, err := store.CreateAccount(ctx, storage.NewAccount{
		ID: uuid.NewV7(), Email: "ada@example.org", PasswordHash: "hash", ConfirmationID: uuid.NewV7(),
		TokenHash: secrets{}.HashToken("t"), TokenExpiresAt: now.now.Add(time.Hour), CreatedAt: now.now,
	})
	if err != nil {
		t.Fatal(err)
	}
	short := session.Lifetimes{Idle: time.Minute, Max: 2 * time.Minute}
	sessions := session.New(store, secrets{}, now, session.Settings{User: session.Lifetimes{Idle: time.Hour, Max: time.Hour}, BackOffice: short})
	login := secondfactor.New(store, sessions, secrets{}, now, slog.New(slog.DiscardHandler), key{name: session.TOTP, enrolled: true})
	refused := func(what string) {
		t.Helper()
		if challenge, err := login.Challenge(ctx, user.ID, true); challenge != nil || !errors.Is(err, session.ErrBackOfficeRefused) {
			t.Fatalf("%s: %v, %v", what, challenge, err)
		}
	}
	passkey := func() {
		t.Helper()
		_, err := store.CreatePasskey(ctx, storage.Passkey{
			ID: uuid.NewV7(), UserID: user.ID, RPID: "localhost", CredentialID: []byte(uuid.NewV7().String()),
			PublicKey: []byte("key"), Transports: []string{}, Name: "key", CreatedAt: now.now,
		}, nil)
		if err != nil {
			t.Fatal(err)
		}
	}
	grant := func() {
		t.Helper()
		if _, err := store.GrantRole(ctx, storage.StaffRole{UserID: user.ID, Role: principal.Support, GrantedAt: now.now}); err != nil {
			t.Fatal(err)
		}
	}
	complete := func(challenge string) (secondfactor.Completed, error) {
		return login.Complete(ctx, challenge, session.TOTP, secondfactor.Proof{Code: "open"})
	}

	refused("a user without a factor")
	passkey()
	refused("a user with a factor")
	grant() // drops the passkey
	refused("a staff member without a factor")

	// TOTP is what makes a session of a staff account count.
	pending := storage.TOTPCredential{UserID: user.ID, SecretSealed: []byte("s"), KeyID: "k", CreatedAt: now.now}
	if err := store.SavePendingTOTP(ctx, pending); err != nil {
		t.Fatal(err)
	}
	if err := store.ConfirmTOTP(ctx, pending, 1, nil, now.now); err != nil {
		t.Fatal(err)
	}
	challenge, err := login.Challenge(ctx, user.ID, true)
	if err != nil {
		t.Fatal(err)
	}
	// The completion says nothing about the kind of session: the challenge does.
	done, err := complete(challenge.Token)
	if err != nil || !done.BackOffice || !done.MaxExpiresAt.Equal(now.now.Add(short.Max)) {
		t.Fatalf("Complete() = %+v, %v", done.BackOffice, err)
	}
	if live, err := sessions.Validate(ctx, done.Token); err != nil || !live.BackOffice {
		t.Fatalf("Validate() = %v", err)
	}
	ordinary, err := login.Challenge(ctx, user.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	if done, err := complete(ordinary.Token); err != nil || done.BackOffice {
		t.Fatalf("Complete() = %v, %v", done.BackOffice, err)
	}

	// The role goes between the password and the second step.
	challenge, err = login.Challenge(ctx, user.ID, true)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.RemoveRole(ctx, user.ID, principal.Support); err != nil {
		t.Fatal(err)
	}
	if _, err := complete(challenge.Token); !errors.Is(err, secondfactor.ErrChallengeExpired) {
		t.Fatalf("after the role was removed: %v", err)
	}
}
