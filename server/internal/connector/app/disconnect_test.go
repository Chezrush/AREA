package app_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"
	"uuid"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

func (f *fixture) countTokens(t *testing.T) int {
	t.Helper()
	var n int
	if err := f.pool.QueryRow(context.Background(), "SELECT count(*) FROM connection_tokens").Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestDisconnect(t *testing.T) {
	f := newFixture(t)
	f.connect(t, "fake")
	f.connect(t, "other")
	id := f.list(t)[0].ID.String()

	wantCode(t, f.connections.Disconnect(context.Background(), uuid.NewV7(), id), apperr.ConnectionNotFound)
	wantCode(t, f.connections.Disconnect(context.Background(), f.user, "not an id"), apperr.ConnectionNotFound)
	if len(f.revoked) != 0 || f.countTokens(t) != 2 {
		t.Fatalf("someone else disconnected it: %d revocations, %d rows of tokens", len(f.revoked), f.countTokens(t))
	}

	// The answer does not wait for the provider, and the access is still revoked
	// once the request is over.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	answered := make(chan struct{})
	f.onRevoke = func() { <-answered }
	if err := f.connections.Disconnect(ctx, f.user, id); err != nil {
		t.Fatalf("Disconnect(): %v", err)
	}
	cancel()
	close(answered)
	f.connections.Wait()
	if len(f.revoked) != 1 || strings.Contains(f.logs.String(), "revocation failed") {
		t.Fatalf("%d revocations, logs: %s", len(f.revoked), f.logs)
	}
	got := f.revoked[0]
	if got.Client == nil || got.ClientID != "id" || got.ClientSecret != clientSecret ||
		got.AccessToken != "access-1" || got.RefreshToken != "refresh-1" || got.Secret != webhookURL {
		t.Errorf("revoked %+v", got)
	}
	if left := f.list(t); len(left) != 1 || left[0].ProviderID != "other" || f.countTokens(t) != 1 {
		t.Errorf("left: %+v, %d rows of tokens", left, f.countTokens(t))
	}
	_, err := f.connections.AccessToken(context.Background(), f.user, "fake")
	wantCode(t, err, apperr.ConnectionNotFound)

	wantCode(t, f.connections.Disconnect(context.Background(), f.user, id), apperr.ConnectionNotFound)
	f.connections.Wait()
	if len(f.revoked) != 1 {
		t.Error("revoked twice")
	}
}

// Whatever the provider does, no token stays, and none reaches the logs.
func TestAFailedRevocationDeletesTheConnection(t *testing.T) {
	for name, test := range map[string]struct {
		err  error
		logs string
	}{
		"refused": {catalog.StatusError(503), `"status":503`},
		"quoting": {errors.New("cannot send access-1 and refresh-1 to " + webhookURL), "revocation failed"},
	} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			f.connect(t, "fake")
			f.revokeErr = test.err
			if err := f.connections.Disconnect(context.Background(), f.user, f.list(t)[0].ID.String()); err != nil {
				t.Fatalf("Disconnect(): %v", err)
			}
			f.connections.Wait()
			if len(f.list(t)) != 0 || f.countTokens(t) != 0 {
				t.Error("the connection is still there")
			}
			logs := f.logs.String()
			if !strings.Contains(logs, test.logs) || !strings.Contains(logs, f.user.String()) {
				t.Errorf("logs: %s", logs)
			}
			for _, secret := range []string{"access-1", "refresh-1", webhookURL, clientSecret} {
				if strings.Contains(logs, secret) {
					t.Errorf("the logs hold %q", secret)
				}
			}
		})
	}
}

func TestDisconnectWithoutRevocation(t *testing.T) {
	f := newFixture(t)
	f.connect(t, "other")
	if err := f.connections.Disconnect(context.Background(), f.user, f.list(t)[0].ID.String()); err != nil {
		t.Fatalf("Disconnect(): %v", err)
	}
	f.connections.Wait()
	if len(f.list(t)) != 0 || f.countTokens(t) != 0 || !strings.Contains(f.logs.String(), "no revocation") {
		t.Errorf("logs: %s", f.logs)
	}
}

// The tokens that a running refresh is about to replace are of no use: the new
// ones have to be revoked.
func TestDisconnectingDuringARefresh(t *testing.T) {
	f := newFixture(t)
	f.connect(t, "fake")
	id := f.list(t)[0].ID.String()
	f.clock.Advance(2 * time.Hour)
	arrived, release := f.hang(t)
	var both sync.WaitGroup
	both.Go(func() {
		if _, err := f.connections.AccessToken(context.Background(), f.user, "fake"); err != nil {
			t.Errorf("AccessToken(): %v", err)
		}
	})
	<-arrived
	both.Go(func() {
		if err := f.connections.Disconnect(context.Background(), f.user, id); err != nil {
			t.Errorf("Disconnect(): %v", err)
		}
	})
	f.waitForABlockedQuery(t)
	release()
	both.Wait()
	f.connections.Wait()
	if len(f.revoked) != 1 || f.revoked[0].AccessToken != "access-2" || f.revoked[0].RefreshToken != "refresh-2" {
		t.Errorf("revoked %+v", f.revoked)
	}
	if f.countTokens(t) != 0 {
		t.Error("the refresh stored tokens again")
	}
}

func (f *fixture) waitForABlockedQuery(t *testing.T) {
	t.Helper()
	const blocked = `SELECT count(*) FROM pg_stat_activity WHERE datname = current_database() AND wait_event_type = 'Lock'`
	for range 500 {
		var n int
		if err := f.pool.QueryRow(context.Background(), blocked).Scan(&n); err != nil {
			t.Fatal(err)
		}
		if n > 0 {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("no query waits for the refresh")
}
