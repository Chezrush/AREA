package app_test

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Chezrush/AREA/server/internal/connector/app"
	"github.com/Chezrush/AREA/server/internal/connector/store"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// hang makes the refreshes of the provider "fake" wait until release is called.
// "other" goes on: it is the one that sends its secret in the body.
func (f *fixture) hang(t *testing.T) (arrived chan struct{}, release func()) {
	t.Helper()
	arrived = make(chan struct{}, 100)
	hanging := make(chan struct{})
	release = sync.OnceFunc(func() { close(hanging) })
	t.Cleanup(release)
	f.provider.set(func() {
		f.provider.onRefresh = func(r *http.Request) {
			if !r.PostForm.Has("client_secret") {
				arrived <- struct{}{}
				<-hanging
			}
		}
	})
	return arrived, release
}

func TestAHangingProviderDoesNotExhaustThePool(t *testing.T) {
	f := newFixture(t)
	users := make([]uuid.UUID, 8)
	for i := range users {
		users[i] = uuid.NewV7()
		f.user = users[i]
		f.connect(t, "fake")
	}
	f.connect(t, "other")
	f.clock.Advance(2 * time.Hour)

	config := f.pool.Config()
	config.MaxConns = app.RefreshesPerProvider + 1
	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	connections := f.replica(store.New(pool, 5*time.Second), 10*time.Second)

	arrived, release := f.hang(t)
	tokens := make([]string, len(users))
	var wg sync.WaitGroup
	for i, user := range users {
		wg.Go(func() {
			token, err := connections.AccessToken(context.Background(), user, "fake")
			if err != nil {
				t.Errorf("AccessToken(): %v", err)
			}
			tokens[i] = token
		})
	}
	for range app.RefreshesPerProvider {
		<-arrived
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if _, _, err := connections.List(ctx, f.user, "", 0, ""); err != nil {
		t.Errorf("List() while a provider hangs: %v", err)
	}
	started := time.Now()
	if _, err := connections.AccessToken(ctx, f.user, "other"); err != nil || time.Since(started) > 3*time.Second {
		t.Errorf("another provider meanwhile: %v after %v", err, time.Since(started))
	}
	if extra := len(arrived); extra != 0 {
		t.Errorf("%d refreshes above the limit", extra)
	}

	release()
	wg.Wait()
	slices.Sort(tokens)
	if distinct := len(slices.Compact(tokens)); distinct != len(users) {
		t.Errorf("%d tokens for %d users", distinct, len(users))
	}
	used := f.provider.usedRefreshTokens()
	slices.Sort(used)
	if len(used) != len(users)+1 || len(slices.Compact(used)) != len(users)+1 {
		t.Errorf("refresh tokens used: %v", used)
	}
}

func TestAHangingRefreshTimesOutAndKeepsTheConnection(t *testing.T) {
	f := newFixture(t)
	f.connect(t, "fake")
	f.clock.Advance(2 * time.Hour)
	connections := f.replica(f.store, 300*time.Millisecond)
	_, release := f.hang(t)
	var wg sync.WaitGroup
	for range 6 {
		wg.Go(func() {
			if _, err := connections.AccessToken(context.Background(), f.user, "fake"); err == nil {
				t.Error("a hanging refresh gave a token")
			}
		})
	}
	wg.Wait()
	_, err := connections.AccessToken(context.Background(), f.user, "fake")
	wantCode(t, err, apperr.ProviderUnavailable)
	if logs := f.logs.String(); !strings.Contains(logs, `"cause":"timeout"`) || strings.Contains(logs, f.provider.URL) {
		t.Errorf("logs: %s", logs)
	}
	release()
	f.token(t)
	if c := f.list(t)[0]; c.Status != app.StatusConnected {
		t.Errorf("status %q", c.Status)
	}
}

// The row lock covers what the slots of one process cannot.
func TestTwoReplicasRefreshOnce(t *testing.T) {
	f := newFixture(t)
	f.connect(t, "fake")
	f.clock.Advance(2 * time.Hour)
	replicas := []*app.Connections{f.connections, f.replica(f.store, 10*time.Second)}
	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() {
			if token, err := replicas[i%2].AccessToken(context.Background(), f.user, "fake"); err != nil || token != "access-2" {
				t.Errorf("AccessToken() = %q, %v", token, err)
			}
		})
	}
	wg.Wait()
	if used := f.provider.usedRefreshTokens(); len(used) != 1 {
		t.Errorf("refreshes: %v", used)
	}
}
