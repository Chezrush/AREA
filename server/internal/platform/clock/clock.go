// Package clock is the time source that domain code receives instead of
// calling time.Now (contract § 6). The consumer declares the interface it
// needs, usually only Now() time.Time.
package clock

import (
	"sync"
	"time"
)

// System is the wall clock, in UTC. Its times carry no monotonic reading: they
// are dates to store and compare, not a way to measure a duration.
type System struct{}

// Now returns the current time.
func (System) Now() time.Time { return time.Now().UTC() }

// Fake is a clock that moves only when a test tells it to. It is safe for
// concurrent use.
type Fake struct {
	mu  sync.Mutex
	now time.Time
}

// NewFake returns a clock stopped at now.
func NewFake(now time.Time) *Fake {
	return &Fake{now: now.UTC()}
}

// Now returns the time of the fake clock.
func (f *Fake) Now() time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.now
}

// Advance moves the clock forward by d.
func (f *Fake) Advance(d time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.now = f.now.Add(d)
}
