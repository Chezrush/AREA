package queue

import (
	"errors"
	"fmt"
	"testing"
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
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.cfg.Validate(); (err == nil) != tt.ok {
				t.Fatalf("Validate() = %v, want ok=%v", err, tt.ok)
			}
		})
	}
}
