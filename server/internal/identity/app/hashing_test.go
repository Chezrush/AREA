package app

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Chezrush/AREA/server/internal/platform/apperr"
	"github.com/Chezrush/AREA/server/internal/platform/clock"
)

// With every slot taken, a request waits, then gives up instead of hashing.
func TestHashingIsBounded(t *testing.T) {
	accounts := New(nil, nil, nil, Settings{HashConcurrency: 1}, nil)
	release, err := accounts.hashSlot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = accounts.hashPassword(ctx, "correct horse battery")
	var e *apperr.Error
	if !errors.As(err, &e) || e.Code != apperr.ServerUnavailable {
		t.Fatalf("err = %v, want server.unavailable", err)
	}
	release()
	if _, err := accounts.hashPassword(context.Background(), "correct horse battery"); err != nil {
		t.Fatalf("after the release: %v", err)
	}
}

type noAccount struct{ Store }

func (noAccount) Account(context.Context, string, time.Time) (Account, error) {
	return Account{}, ErrNotFound
}

// An unknown email is refused only after a password verification, so that the
// time of a login does not tell which addresses have an account.
func TestAnUnknownEmailCostsAVerification(t *testing.T) {
	accounts := New(noAccount{}, nil, clock.System{}, Settings{HashConcurrency: 1}, nil)
	release, err := accounts.hashSlot(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err = accounts.Login(ctx, "nobody@example.org", "correct horse battery")
	var e *apperr.Error
	if !errors.As(err, &e) || e.Code != apperr.ServerUnavailable {
		t.Fatalf("err = %v, want server.unavailable: no verification was waited for", err)
	}
}
