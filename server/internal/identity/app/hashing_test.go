package app

import (
	"context"
	"errors"
	"testing"

	"github.com/Chezrush/AREA/server/internal/platform/apperr"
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
