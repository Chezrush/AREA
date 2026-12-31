package secondfactor_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"
	"uuid"

	"github.com/Chezrush/AREA/authkit/internal/pgtest"
	"github.com/Chezrush/AREA/authkit/secondfactor"
	"github.com/Chezrush/AREA/authkit/session"
	"github.com/Chezrush/AREA/authkit/storage"
	"github.com/Chezrush/AREA/authkit/storage/postgres"
)

func TestPendingGivesTheAccountOfALiveChallengeOnly(t *testing.T) {
	ctx := context.Background()
	store := postgres.New(pgtest.NewMigratedPool(t))
	now := clock{now: time.Date(2027, 1, 5, 12, 0, 0, 0, time.UTC)}
	user, err := store.CreateAccount(ctx, storage.NewAccount{
		ID: uuid.New(), Email: "a@area.example", PasswordHash: "h", ConfirmationID: uuid.New(),
		TokenHash: secrets{}.HashToken("t"), TokenExpiresAt: now.now.Add(time.Hour), CreatedAt: now.now,
	})
	if err != nil {
		t.Fatal(err)
	}
	token := secrets{}.NewToken()
	err = store.CreateLoginChallenge(ctx, storage.NewLoginChallenge{
		ID: uuid.NewV7(), UserID: user.ID, TokenHash: secrets{}.HashToken(token), CreatedAt: now.now, ExpiresAt: now.now.Add(time.Minute),
	})
	if err != nil {
		t.Fatal(err)
	}
	sessions := session.New(store, secrets{}, now, session.Settings{User: session.Lifetimes{Idle: time.Hour, Max: time.Hour}})
	login := secondfactor.New(store, sessions, secrets{}, now, slog.New(slog.DiscardHandler))
	over := func(what, challenge string) {
		t.Helper()
		if _, err := login.Pending(ctx, challenge); !errors.Is(err, secondfactor.ErrChallengeExpired) {
			t.Errorf("%s: %v", what, err)
		}
	}

	// Reading it is not an attempt.
	for range secondfactor.MaxAttempts + 1 {
		if got, err := login.Pending(ctx, token); err != nil || got.ID != user.ID {
			t.Fatalf("Pending() = %v, %v", got.ID, err)
		}
	}
	over("unknown", secrets{}.NewToken())
	over("not a token", "")
	later := secondfactor.New(store, sessions, secrets{}, clock{now: now.now.Add(time.Minute)}, slog.New(slog.DiscardHandler))
	if _, err := later.Pending(ctx, token); !errors.Is(err, secondfactor.ErrChallengeExpired) {
		t.Errorf("expired: %v", err)
	}
	for range secondfactor.MaxAttempts {
		_, _ = login.Complete(ctx, token, "totp", secondfactor.Proof{})
	}
	over("worn out", token)
}
