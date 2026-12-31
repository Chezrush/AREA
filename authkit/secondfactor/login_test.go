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
	if challenge, err := login(spare).Challenge(ctx, user.ID); err != nil || challenge != nil {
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
	if challenge, err := login(key{name: "none"}).Challenge(ctx, user.ID); err != nil || challenge == nil || len(challenge.Methods) != 0 {
		t.Fatalf("Challenge() = %v, %v", challenge, err)
	}

	added := login(key{name: session.Passkey, enrolled: true}, spare)
	challenge, err := added.Challenge(ctx, user.ID)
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
