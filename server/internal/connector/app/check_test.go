package app_test

import (
	"context"
	"net/http"
	"slices"
	"testing"
	"time"
	"uuid"

	"github.com/Chezrush/AREA/server/internal/connector/app"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

func TestCheckTellsWhatTheUserCanUse(t *testing.T) {
	f := newFixture(t)
	f.connect(t, "fake")
	ctx := context.Background()
	// "weather" is not declared with OAuth, as a provider that takes no account.
	providers := []string{"other", "weather", "fake", "unregistered"}
	check := func(user uuid.UUID, want ...app.Status) {
		t.Helper()
		got, err := f.connections.Check(ctx, user, providers)
		if err != nil || !slices.Equal(got, want) {
			t.Errorf("Check() = %v, %v, want %v", got, err, want)
		}
	}
	check(f.user, app.StatusMissing, app.StatusConnected, app.StatusConnected, app.StatusMissing)
	check(uuid.NewV7(), app.StatusMissing, app.StatusConnected, app.StatusMissing, app.StatusMissing)

	f.clock.Advance(2 * time.Hour)
	f.provider.set(func() { f.provider.status, f.provider.errorCode = http.StatusBadRequest, "invalid_grant" })
	_, err := f.connections.AccessToken(ctx, f.user, "fake")
	wantCode(t, err, apperr.ConnectionNeedsReauth)
	check(f.user, app.StatusMissing, app.StatusConnected, app.StatusNeedsReauth, app.StatusMissing)

	_, err = f.connections.Check(ctx, f.user, make([]string, 101))
	wantCode(t, err, apperr.RequestInvalid)
	f.pool.Close()
	_, err = f.connections.Check(ctx, f.user, providers)
	wantCode(t, err, apperr.ServerUnavailable)
}
