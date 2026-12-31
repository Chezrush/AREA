package app_test

import (
	"context"
	"testing"
	"time"

	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

func TestASensitiveOperationAsksForARecentAuthentication(t *testing.T) {
	ctx := context.Background()
	f := newFixture(t)
	user := f.confirmed(t)
	token := f.login(t).Token
	allowed := func() {
		t.Helper()
		got, err := f.accounts.RequireRecentAuth(ctx, token)
		if err != nil || got.ID != user.ID {
			t.Fatalf("RequireRecentAuth() = %v, %v", got.ID, err)
		}
	}
	refused := func() {
		t.Helper()
		_, err := f.accounts.RequireRecentAuth(ctx, token)
		wantCode(t, err, apperr.AuthReauthenticationRequired)
	}
	reauthenticatedAt := func() (at *time.Time) {
		t.Helper()
		if err := f.pool.QueryRow(ctx, `SELECT reauthenticated_at FROM sessions`).Scan(&at); err != nil {
			t.Fatal(err)
		}
		return at
	}

	// The login counts, for ten minutes.
	allowed()
	f.clock.Advance(11 * time.Minute)
	refused()

	_, err := f.accounts.Reauthenticate(ctx, token, "not the password")
	wantCode(t, err, apperr.AuthInvalidCredentials)
	_, err = f.accounts.Reauthenticate(ctx, token, "")
	wantFields(t, err, "/password validation.required")
	if at := reauthenticatedAt(); at != nil {
		t.Fatalf("a refused password left reauthenticated_at = %v", at)
	}
	refused()

	until, err := f.accounts.Reauthenticate(ctx, token, password)
	if err != nil || !until.Equal(f.clock.Now().Add(reauthWindow)) {
		t.Fatalf("Reauthenticate() = %v, %v", until, err)
	}
	if at := reauthenticatedAt(); at == nil || !at.Equal(f.clock.Now()) {
		t.Fatalf("reauthenticated_at = %v", at)
	}
	f.clock.Advance(reauthWindow - time.Second)
	allowed()
	f.clock.Advance(time.Second)
	refused()

	_, err = f.accounts.Reauthenticate(ctx, "unknown", password)
	wantCode(t, err, apperr.AuthUnauthenticated)
	_, err = f.accounts.RequireRecentAuth(ctx, "unknown")
	wantCode(t, err, apperr.AuthUnauthenticated)
}
