// Package ratelimit counts attempts in Redis, so that every replica of the
// gateway shares the same counters.
package ratelimit

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/redis/go-redis/v9/maintnotifications"
)

// Rule bounds how many attempts one key may count during a window. The window
// starts with the first attempt and is never extended.
type Rule struct {
	Key    string
	Limit  int
	Window time.Duration
}

// take counts one attempt on every key, or on none when one of them is full, and
// then answers the milliseconds left before all of them have room again. A
// script, so that concurrent attempts cannot pass the same free place. A
// refused attempt changes nothing: hammering does not prolong the wait.
var take = redis.NewScript(`
local wait = 0
for i, key in ipairs(KEYS) do
  if tonumber(redis.call('GET', key) or '0') >= tonumber(ARGV[2*i-1]) then
    wait = math.max(wait, redis.call('PTTL', key))
  end
end
if wait > 0 then return wait end
for i, key in ipairs(KEYS) do
  if redis.call('INCR', key) == 1 then redis.call('PEXPIRE', key, ARGV[2*i]) end
end
return 0
`)

// refund gives one attempt back. It never creates a key: a counter without an
// expiry would stay for ever.
var refund = redis.NewScript(`
for _, key in ipairs(KEYS) do
  if redis.call('EXISTS', key) == 1 and redis.call('DECR', key) <= 0 then redis.call('DEL', key) end
end
return 0
`)

// Redis keeps the counters. Every key expires with its window, which bounds the
// memory that attempts can take.
type Redis struct {
	client  *redis.Client
	timeout time.Duration
}

// NewRedis returns a limiter on the Redis at addr. The connection is opened on
// first use. timeout bounds each operation.
func NewRedis(addr string, timeout time.Duration) *Redis {
	return &Redis{timeout: timeout, client: redis.NewClient(&redis.Options{
		Addr:                  addr,
		ContextTimeoutEnabled: true,
		// A notification of managed Redis services, which this server does not
		// have: asking for it only logs a warning.
		MaintNotificationsConfig: &maintnotifications.Config{Mode: maintnotifications.ModeDisabled},
	})}
}

// Close releases the connections.
func (r *Redis) Close() error { return r.client.Close() }

// Take counts one attempt against every rule. When one rule is already at its
// limit, nothing is counted and the result says how long to wait; otherwise it
// is zero.
func (r *Redis) Take(ctx context.Context, rules ...Rule) (time.Duration, error) {
	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()
	keys := make([]string, len(rules))
	args := make([]any, 0, 2*len(rules))
	for i, rule := range rules {
		keys[i] = rule.Key
		args = append(args, rule.Limit, rule.Window.Milliseconds())
	}
	wait, err := take.Run(ctx, r.client, keys, args...).Int64()
	if err != nil {
		return 0, fmt.Errorf("count an attempt: %w", err)
	}
	return time.Duration(wait) * time.Millisecond, nil
}

// Refund takes back one attempt that Take counted.
func (r *Redis) Refund(ctx context.Context, rules ...Rule) error {
	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()
	keys := make([]string, len(rules))
	for i, rule := range rules {
		keys[i] = rule.Key
	}
	if err := refund.Run(ctx, r.client, keys).Err(); err != nil {
		return fmt.Errorf("refund an attempt: %w", err)
	}
	return nil
}

// Clear forgets what keys have counted.
func (r *Redis) Clear(ctx context.Context, keys ...string) error {
	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()
	if err := r.client.Del(ctx, keys...).Err(); err != nil {
		return fmt.Errorf("clear counters: %w", err)
	}
	return nil
}
