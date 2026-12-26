package queue

import (
	"errors"
	"fmt"
	"testing"
	"time"
)

func TestCancel(t *testing.T) {
	base := errors.New("bad params")
	err := fmt.Errorf("execute: %w", Cancel(base))
	if !IsCancel(err) {
		t.Fatal("IsCancel(wrapped Cancel) = false")
	}
	if !errors.Is(err, base) {
		t.Fatal("Cancel hides the original error")
	}
	if IsCancel(base) {
		t.Fatal("IsCancel(plain error) = true")
	}
	if Cancel(nil) != nil {
		t.Fatal("Cancel(nil) != nil")
	}
	if Cancel(base).Error() == "" {
		t.Fatal("empty message")
	}
}

func TestConfigValidate(t *testing.T) {
	tests := []struct {
		name string
		cfg  Config
		ok   bool
	}{
		{"valid", Config{Concurrency: 1, DefaultMaxAttempts: 1}, true},
		{"no concurrency", Config{Concurrency: 0, DefaultMaxAttempts: 3}, false},
		{"negative concurrency", Config{Concurrency: -1, DefaultMaxAttempts: 3}, false},
		{"no attempt", Config{Concurrency: 4, DefaultMaxAttempts: 0}, false},
		{"named queue", Config{Concurrency: 1, DefaultMaxAttempts: 1, Queues: map[string]int{"poll": 1}}, true},
		{"named queue without worker", Config{Concurrency: 1, DefaultMaxAttempts: 1, Queues: map[string]int{"poll": 0}}, false},
		{"queue without name", Config{Concurrency: 1, DefaultMaxAttempts: 1, Queues: map[string]int{"": 1}}, false},
		{"rescue after the timeout", Config{Concurrency: 1, DefaultMaxAttempts: 1, JobTimeout: time.Minute, RescueAfter: 2 * time.Minute}, true},
		{"rescue at the timeout", Config{Concurrency: 1, DefaultMaxAttempts: 1, JobTimeout: time.Minute, RescueAfter: time.Minute}, false},
		{"rescue without a timeout", Config{Concurrency: 1, DefaultMaxAttempts: 1, RescueAfter: time.Minute}, false},
		{"negative timeout", Config{Concurrency: 1, DefaultMaxAttempts: 1, JobTimeout: -1}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.cfg.Validate(); (err == nil) != tt.ok {
				t.Fatalf("Validate() = %v, want ok=%v", err, tt.ok)
			}
		})
	}
}
