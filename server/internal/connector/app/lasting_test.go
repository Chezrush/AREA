package app_test

import (
	"context"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"uuid"

	"github.com/Chezrush/AREA/server/internal/connector/app"
	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

func (f *fixture) disconnect(t *testing.T) {
	t.Helper()
	if err := f.connections.Disconnect(context.Background(), f.user, f.list(t)[0].ID.String()); err != nil {
		t.Fatalf("Disconnect(): %v", err)
	}
}

// A provider may withdraw everything when it is given one token: nothing new may
// be granted, nor exchanged, before the end of the revocation.
func TestConnectingAgainWaitsForTheRevocation(t *testing.T) {
	for name, startedBefore := range map[string]bool{"a new flow": false, "a flow started before": true} {
		t.Run(name, func(t *testing.T) {
			f := newFixture(t)
			f.connect(t, "fake")
			state := ""
			if startedBefore {
				state = f.start(t, "fake").Get("state")
			}
			var started, early atomic.Bool
			f.onRevoke = func() {
				time.Sleep(200 * time.Millisecond)
				f.provider.set(func() { early.Store(started.Load() || f.provider.requests != 1) })
			}
			f.disconnect(t)
			if !startedBefore {
				state = f.start(t, "fake").Get("state")
				started.Store(true)
			}
			if _, err := f.connections.Complete(context.Background(), f.user, state, "good-code", ""); err != nil {
				t.Fatalf("Complete(): %v", err)
			}
			f.connections.Wait()
			if early.Load() {
				t.Error("the user connected again before the end of the revocation")
			}
			if len(f.revoked) != 1 || f.revoked[0].AccessToken != "access-1" || f.token(t) != "access-2" {
				t.Errorf("revoked %+v", f.revoked)
			}
		})
	}
}

// A revocation that ignores its deadline delays one service, and not for ever.
func TestTheWaitForARevocationIsBounded(t *testing.T) {
	f := newFixture(t)
	f.connect(t, "fake")
	release := make(chan struct{})
	f.onRevoke = func() { <-release }
	f.disconnect(t)
	started := time.Now()
	f.connect(t, "other")
	if waited := time.Since(started); waited > 900*time.Millisecond {
		t.Errorf("another service waited %v", waited)
	}
	f.connect(t, "fake")
	close(release)
	f.connections.Wait()
}

type panicking struct{ value string }

func (p panicking) RoundTrip(*http.Request) (*http.Response, error) {
	panic(p.value)
}

// No interceptor recovers a panic in the work that outlives its call. It must not
// stop the process, and its value may be a token.
func TestAPanicInBackgroundWork(t *testing.T) {
	f := newFixture(t)
	f.connect(t, "fake")
	f.clock.Advance(2 * time.Hour)
	working := f.provider.Client().Transport
	f.provider.Client().Transport = panicking{"refresh-1"}
	// More than the slots of a provider: each is given back.
	for range app.RefreshesPerProvider + 1 {
		_, err := f.connections.AccessToken(context.Background(), f.user, "fake")
		wantCode(t, err, apperr.ServerInternal)
	}
	f.provider.Client().Transport = working
	if token := f.token(t); token != "access-2" {
		t.Errorf("token %q", token)
	}

	f.onRevoke = func() { panicking{"access-2"}.RoundTrip(nil) } //nolint:errcheck,bodyclose // it panics
	f.disconnect(t)
	f.connections.Wait()
	// The revocation is over, even if it failed: nothing waits for it any more.
	start := time.Now()
	f.connect(t, "fake")
	if waited := time.Since(start); waited >= time.Second {
		t.Errorf("connecting again took %v", waited)
	}
	logs := f.logs.String()
	if strings.Count(logs, "panic in background work") != app.RefreshesPerProvider+2 {
		t.Errorf("logs: %s", logs)
	}
	for _, secret := range []string{"refresh-1", "access-2"} {
		if strings.Contains(logs, secret) {
			t.Errorf("the logs hold %q", secret)
		}
	}
}

// The answers of the provider are stored before the process stops, and nothing
// new starts.
func TestClosingWaitsForWhatRuns(t *testing.T) {
	f := newFixture(t)
	users := make([]uuid.UUID, app.RefreshesPerProvider+1)
	for i := range users {
		users[i] = uuid.NewV7()
		f.user = users[i]
		f.connect(t, "fake")
	}
	f.clock.Advance(2 * time.Hour)
	arrived, release := f.hang(t)
	var calls sync.WaitGroup
	for i, user := range users {
		calls.Go(func() {
			_, err := f.connections.AccessToken(context.Background(), user, "fake")
			// The last one waits for a slot: it has sent nothing yet.
			if last := i == len(users)-1; (err != nil) != last {
				t.Errorf("AccessToken() of the user %d: %v", i, err)
			}
		})
		if i < app.RefreshesPerProvider {
			<-arrived
		}
	}
	// Time for it to reach the slots.
	time.Sleep(500 * time.Millisecond)

	closed := make(chan struct{})
	go func() {
		defer close(closed)
		f.connections.Close(context.Background())
	}()
	for apperr.From(f.connections.Disconnect(context.Background(), f.user, uuid.NewV7().String())).Code != apperr.ServerUnavailable {
		time.Sleep(time.Millisecond)
	}
	wantCode(t, f.connections.Disconnect(context.Background(), f.user, f.list(t)[0].ID.String()), apperr.ServerUnavailable)
	if len(f.list(t)) != 1 {
		t.Error("a connection that could not be revoked was deleted")
	}
	select {
	case <-closed:
		t.Fatal("closed while refreshes were running")
	default:
	}
	release()
	calls.Wait()
	<-closed
	if used := f.provider.usedRefreshTokens(); len(used) != app.RefreshesPerProvider {
		t.Errorf("refreshes: %v", used)
	}
	_, err := f.connections.AccessToken(context.Background(), f.user, "fake")
	wantCode(t, err, apperr.ProviderUnavailable)
}

func TestClosingIsBounded(t *testing.T) {
	f := newFixture(t)
	f.connect(t, "fake")
	f.clock.Advance(2 * time.Hour)
	arrived, _ := f.hang(t)
	ctx, giveUp := context.WithCancel(context.Background())
	go func() {
		<-arrived
		giveUp()
	}()
	_, err := f.connections.AccessToken(ctx, f.user, "fake")
	wantCode(t, err, apperr.ProviderUnavailable)

	started := time.Now()
	closing, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	f.connections.Close(closing)
	// What was still running is cut, and gives its database connection back.
	f.connections.Wait()
	if waited := time.Since(started); waited > 5*time.Second {
		t.Errorf("closed after %v", waited)
	}
	if !strings.Contains(f.logs.String(), "still running when the service stopped") {
		t.Errorf("logs: %s", f.logs)
	}
}

// A request that would be cut short could have its effect without an answer, and
// be sent again under the same key.
func TestAReactionDoesNotStartWithoutTheTimeToEnd(t *testing.T) {
	short := limits
	// Three seconds more than the ProviderTimeout of the fixture, twice.
	short.Lease = 26 * time.Second
	r := newRunning(t, short)
	r.connect(t, "fake")
	var done []string
	r.execute = func(ctx context.Context, call catalog.Call, _ string) (map[string]any, error) {
		if call.AccessToken == "access-1" {
			deadline, _ := ctx.Deadline()
			time.Sleep(time.Until(deadline.Add(-9900 * time.Millisecond)))
			return nil, catalog.ErrTokenRejected
		}
		done = append(done, call.AccessToken)
		return map[string]any{"message_id": "m"}, nil
	}
	_, err := r.runner.Execute(context.Background(), r.reaction(), "k")
	wantCode(t, err, apperr.ProviderUnavailable)
	if len(done) != 0 || r.sent.Load() != 1 {
		t.Fatalf("%d calls, done %q", r.sent.Load(), done)
	}
	// Nothing was done: the key is free, and the new token was kept.
	if _, err := r.runner.Execute(context.Background(), r.reaction(), "k"); err != nil {
		t.Fatalf("Execute() again: %v", err)
	}
	if len(done) != 1 || r.sent.Load() != 2 || len(r.provider.usedRefreshTokens()) != 1 {
		t.Errorf("%d calls, done %q", r.sent.Load(), done)
	}
}
