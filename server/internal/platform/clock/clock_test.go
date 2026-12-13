package clock_test

import (
	"testing"
	"time"

	"github.com/Chezrush/AREA/server/internal/platform/clock"
)

func TestSystemIsUTCAndCurrent(t *testing.T) {
	before := time.Now()
	got := clock.System{}.Now()
	if got.Location() != time.UTC || got.Before(before.Add(-time.Second)) || got.After(time.Now().Add(time.Second)) {
		t.Fatalf("Now() = %v", got)
	}
}

func TestFakeMovesOnlyWhenAdvanced(t *testing.T) {
	start := time.Date(2026, 12, 13, 10, 0, 0, 0, time.FixedZone("CET", 3600))
	c := clock.NewFake(start)
	if got := c.Now(); !got.Equal(start) || got.Location() != time.UTC {
		t.Fatalf("Now() = %v, want %v in UTC", got, start)
	}
	c.Advance(90 * time.Second)
	if got := c.Now(); !got.Equal(start.Add(90 * time.Second)) {
		t.Fatalf("Now() after Advance = %v", got)
	}
}
