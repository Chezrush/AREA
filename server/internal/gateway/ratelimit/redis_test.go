package ratelimit_test

import (
	"context"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"

	"github.com/Chezrush/AREA/server/internal/gateway/ratelimit"
)

// start runs a Redis for one test and returns its address.
func start(t *testing.T) string {
	t.Helper()
	container, err := testcontainers.Run(t.Context(), "redis:8-alpine",
		testcontainers.WithExposedPorts("6379/tcp"),
		testcontainers.WithWaitStrategy(wait.ForLog("Ready to accept connections")))
	testcontainers.CleanupContainer(t, container)
	if err != nil {
		t.Fatal(err)
	}
	addr, err := container.PortEndpoint(t.Context(), "6379/tcp", "")
	if err != nil {
		t.Fatal(err)
	}
	return addr
}

func newLimiter(t *testing.T, addr string) *ratelimit.Redis {
	t.Helper()
	limiter := ratelimit.NewRedis(addr, 5*time.Second)
	t.Cleanup(func() { _ = limiter.Close() })
	return limiter
}

func take(t *testing.T, limiter *ratelimit.Redis, rules ...ratelimit.Rule) time.Duration {
	t.Helper()
	wait, err := limiter.Take(t.Context(), rules...)
	if err != nil {
		t.Fatal(err)
	}
	return wait
}

func TestRedis(t *testing.T) {
	addr := start(t)
	limiter := newLimiter(t, addr)
	client := redis.NewClient(&redis.Options{Addr: addr})
	t.Cleanup(func() { _ = client.Close() })

	t.Run("refuses after the limit, then allows again when the window ends", func(t *testing.T) {
		rule := ratelimit.Rule{Key: "window", Limit: 2, Window: time.Second}
		for range 2 {
			if wait := take(t, limiter, rule); wait != 0 {
				t.Fatalf("refused under the limit, for %s", wait)
			}
		}
		// Refused attempts must not push the end of the window back.
		for range 5 {
			if wait := take(t, limiter, rule); wait <= 0 || wait > time.Second {
				t.Fatalf("wait = %s, want within the window", wait)
			}
		}
		time.Sleep(1100 * time.Millisecond)
		if wait := take(t, limiter, rule); wait != 0 {
			t.Fatalf("still refused after the window, for %s", wait)
		}
	})

	t.Run("a full rule counts on no rule", func(t *testing.T) {
		full := ratelimit.Rule{Key: "full", Limit: 1, Window: time.Minute}
		other := ratelimit.Rule{Key: "other", Limit: 1, Window: time.Hour}
		take(t, limiter, full)
		if wait := take(t, limiter, other, full); wait <= 0 || wait > time.Minute {
			t.Fatalf("wait = %s, want that of the full rule", wait)
		}
		if wait := take(t, limiter, other); wait != 0 {
			t.Fatalf("the refused attempt was counted: %s", wait)
		}
		// With two full rules, the longer wait is the one that helps.
		if wait := take(t, limiter, full, other); wait <= time.Minute {
			t.Fatalf("wait = %s, want that of the longer window", wait)
		}
	})

	t.Run("every key expires", func(t *testing.T) {
		take(t, limiter, ratelimit.Rule{Key: "expires", Limit: 3, Window: time.Minute})
		ttl, err := client.PTTL(t.Context(), "expires").Result()
		if err != nil || ttl <= 0 || ttl > time.Minute {
			t.Fatalf("ttl = %s, %v", ttl, err)
		}
	})

	t.Run("a refund frees one place and never creates a key", func(t *testing.T) {
		rule := ratelimit.Rule{Key: "refund", Limit: 1, Window: time.Minute}
		take(t, limiter, rule)
		for range 2 {
			if err := limiter.Refund(t.Context(), rule); err != nil {
				t.Fatal(err)
			}
		}
		if n, err := client.Exists(t.Context(), "refund").Result(); err != nil || n != 0 {
			t.Fatalf("exists = %d, %v", n, err)
		}
		if wait := take(t, limiter, rule); wait != 0 {
			t.Fatalf("refused after a refund: %s", wait)
		}
	})

	t.Run("concurrent attempts do not pass the limit", func(t *testing.T) {
		rule := ratelimit.Rule{Key: "concurrent", Limit: 5, Window: time.Minute}
		var allowed atomic.Int32
		var group sync.WaitGroup
		for range 50 {
			group.Go(func() {
				if wait, err := limiter.Take(context.Background(), rule); err == nil && wait == 0 {
					allowed.Add(1)
				}
			})
		}
		group.Wait()
		if got := allowed.Load(); got != 5 {
			t.Fatalf("%d attempts allowed, want 5", got)
		}
	})
}

func TestRedisUnreachable(t *testing.T) {
	limiter := ratelimit.NewRedis("127.0.0.1:1", time.Second)
	t.Cleanup(func() { _ = limiter.Close() })
	rule := ratelimit.Rule{Key: "k", Limit: 1, Window: time.Minute}
	if _, err := limiter.Take(t.Context(), rule); err == nil {
		t.Fatal("Take succeeded without a server")
	}
	if err := limiter.Refund(t.Context(), rule); err == nil {
		t.Fatal("Refund succeeded without a server")
	}
}

func TestClear(t *testing.T) {
	limiter := newLimiter(t, start(t))
	rule := ratelimit.Rule{Key: "cleared", Limit: 1, Window: time.Minute}
	take(t, limiter, rule)
	if err := limiter.Clear(t.Context(), rule.Key, "never counted"); err != nil {
		t.Fatal(err)
	}
	if wait := take(t, limiter, rule); wait != 0 {
		t.Fatalf("got a wait of %s after Clear", wait)
	}
}
