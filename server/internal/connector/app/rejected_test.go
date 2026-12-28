package app_test

import (
	"context"
	"net/http"
	"slices"
	"strconv"
	"sync"
	"testing"

	"github.com/Chezrush/AREA/server/internal/connector/app"
	"github.com/Chezrush/AREA/server/internal/connector/catalog"
	"github.com/Chezrush/AREA/server/internal/platform/apperr"
)

// The provider ended the token before its time: the user sees nothing of it, and
// the effect happens once, since the first request was refused.
func TestAReactionWhoseTokenIsRefusedRunsWithANewOne(t *testing.T) {
	r := newRunning(t, limits)
	r.connect(t, "fake")
	var refused, done []string
	r.execute = func(_ context.Context, call catalog.Call, key string) (map[string]any, error) {
		used := call.AccessToken + " " + call.Secret + " " + key
		if call.AccessToken == "access-1" {
			refused = append(refused, used)
			return nil, catalog.ErrTokenRejected
		}
		done = append(done, used)
		return map[string]any{"message_id": "m"}, nil
	}
	for range 2 {
		outputs, err := r.runner.Execute(context.Background(), r.reaction(), "k")
		if err != nil || outputs.AsMap()["message_id"] != "m" {
			t.Fatalf("Execute() = %v, %v", outputs, err)
		}
	}
	if !slices.Equal(refused, []string{"access-1 " + webhookURL + " k"}) || !slices.Equal(done, []string{"access-2 " + webhookURL + " k"}) {
		t.Errorf("refused %q, done %q", refused, done)
	}
	if c := r.list(t)[0]; c.Status != app.StatusConnected || r.token(t) != "access-2" {
		t.Errorf("connection: %+v", c)
	}
}

// Only a refused token is worth a second call: any other failure may come after
// the effect.
func TestNoOtherFailureIsRetried(t *testing.T) {
	r := newRunning(t, limits)
	r.connect(t, "fake")
	for i, failure := range []error{
		apperr.New(apperr.ProviderRejected, "no"), apperr.New(apperr.ProviderUnavailable, "down"),
		catalog.RateLimitedError{},
		context.DeadlineExceeded,
	} {
		r.sent.Store(0)
		r.execute = func(context.Context, catalog.Call, string) (map[string]any, error) { return nil, failure }
		if _, err := r.runner.Execute(context.Background(), r.reaction(), strconv.Itoa(i)); err == nil || r.sent.Load() != 1 {
			t.Errorf("%v: %v after %d calls", failure, err, r.sent.Load())
		}
	}
	if used := r.provider.usedRefreshTokens(); len(used) != 0 {
		t.Errorf("refreshes: %v", used)
	}
}

func TestARefusedTokenThatCannotBeReplaced(t *testing.T) {
	for name, test := range map[string]struct {
		arrange func(*fakeProvider)
		want    apperr.Code
		status  app.Status
	}{
		"the refresh is refused": {
			func(p *fakeProvider) { p.status, p.errorCode = http.StatusBadRequest, "invalid_grant" },
			apperr.ConnectionNeedsReauth, app.StatusNeedsReauth,
		},
		"an outage": {
			func(p *fakeProvider) { p.status = http.StatusInternalServerError },
			apperr.ProviderUnavailable, app.StatusConnected,
		},
		"a rate limit": {
			func(p *fakeProvider) { p.status = http.StatusTooManyRequests },
			apperr.ProviderRateLimited, app.StatusConnected,
		},
	} {
		t.Run(name, func(t *testing.T) {
			r := newRunning(t, limits)
			r.connect(t, "fake")
			r.provider.set(func() { test.arrange(r.provider) })
			r.execute = func(context.Context, catalog.Call, string) (map[string]any, error) {
				return nil, catalog.ErrTokenRejected
			}
			_, err := r.runner.Execute(context.Background(), r.reaction(), "k")
			wantCode(t, err, test.want)
			if c := r.list(t)[0]; c.Status != test.status || r.sent.Load() != 1 {
				t.Errorf("status %q after %d calls", c.Status, r.sent.Load())
			}
		})
	}
}

func TestARefusedTokenWithoutRefreshToken(t *testing.T) {
	r := newRunning(t, limits)
	r.provider.set(func() { r.provider.withoutRefresh = true })
	r.connect(t, "fake")
	r.execute = func(context.Context, catalog.Call, string) (map[string]any, error) {
		return nil, catalog.ErrTokenRejected
	}
	_, err := r.runner.Execute(context.Background(), r.reaction(), "k")
	wantCode(t, err, apperr.ConnectionNeedsReauth)
	// It was refused, not expired.
	if c := r.list(t)[0]; c.StatusReason != app.ReasonRevoked || r.sent.Load() != 1 {
		t.Errorf("connection %+v after %d calls", c, r.sent.Load())
	}
}

// Every call that was refused the same token takes the one that the first of them
// obtained.
func TestCallsRefusedTogetherRefreshOnce(t *testing.T) {
	r := newRunning(t, limits)
	r.connect(t, "fake")
	const calls = 6
	var together sync.WaitGroup
	together.Add(calls)
	r.poll = func(call catalog.Call, _ []byte) (catalog.Batch, error) {
		if call.AccessToken == "access-1" {
			together.Done()
			together.Wait()
			return catalog.Batch{}, catalog.ErrTokenRejected
		}
		return catalog.Batch{Cursor: []byte("c")}, nil
	}
	var polls sync.WaitGroup
	for range calls {
		polls.Go(func() {
			if _, err := r.runner.Poll(context.Background(), r.trigger(), nil); err != nil {
				t.Errorf("Poll(): %v", err)
			}
		})
	}
	polls.Wait()
	if used := r.provider.usedRefreshTokens(); !slices.Equal(used, []string{"refresh-1"}) {
		t.Errorf("refreshes: %v", used)
	}
}

// The call was prepared for the first account: it does not run on the second.
func TestARefusedCallDoesNotMoveToAnotherAccount(t *testing.T) {
	r := newRunning(t, limits)
	r.connect(t, "fake")
	polled := 0
	r.poll = func(catalog.Call, []byte) (catalog.Batch, error) {
		polled++
		r.account = "43"
		r.connect(t, "fake")
		return catalog.Batch{}, catalog.ErrTokenRejected
	}
	_, err := r.runner.Poll(context.Background(), r.trigger(), nil)
	wantCode(t, err, apperr.ProviderUnavailable)
	if used := r.provider.usedRefreshTokens(); polled != 1 || len(used) != 0 {
		t.Errorf("%d polls, refreshes %v", polled, used)
	}
}

// Without the name of an account, only the connection tells that the user
// disconnected and authorized the service again, maybe with another account.
func TestARefusedCallDoesNotMoveToAnotherConnection(t *testing.T) {
	r := newRunning(t, limits)
	r.account = ""
	r.connect(t, "fake")
	polled := 0
	r.poll = func(catalog.Call, []byte) (catalog.Batch, error) {
		polled++
		if polled == 1 {
			r.disconnect(t)
			r.connect(t, "fake")
			return catalog.Batch{}, catalog.ErrTokenRejected
		}
		return catalog.Batch{Cursor: []byte("c")}, nil
	}
	_, err := r.runner.Poll(context.Background(), r.trigger(), nil)
	wantCode(t, err, apperr.ProviderUnavailable)
	if used := r.provider.usedRefreshTokens(); polled != 1 || len(used) != 0 {
		t.Errorf("%d polls, refreshes %v", polled, used)
	}
	if c := r.list(t)[0]; c.Status != app.StatusConnected {
		t.Errorf("connection: %+v", c)
	}
}
