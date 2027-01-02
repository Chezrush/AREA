package shareimage

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestCacheDrawsAContentOnce(t *testing.T) {
	c := newCache()
	var drawings atomic.Int32
	draw := func() (Image, error) {
		drawings.Add(1)
		return Image{Version: "a"}, nil
	}
	var asking sync.WaitGroup
	for range 20 {
		asking.Go(func() {
			if got, err := c.get(t.Context(), "same", draw); err != nil || got.Version != "a" {
				t.Errorf("%v, %v", got, err)
			}
		})
	}
	asking.Wait()
	// Two requests may have found an empty cache and drawn side by side.
	if n := drawings.Load(); n > maxDrawings {
		t.Errorf("%d drawings of one card", n)
	}
	before := drawings.Load()
	if _, err := c.get(t.Context(), "other", draw); err != nil || drawings.Load() != before+1 {
		t.Errorf("another content is not drawn: %v", err)
	}
}

func TestCacheIsBounded(t *testing.T) {
	c := newCache()
	for i := range maxKept + 10 {
		if _, err := c.get(t.Context(), i, func() (Image, error) { return Image{}, nil }); err != nil {
			t.Fatal(err)
		}
	}
	if len(c.kept) != maxKept {
		t.Errorf("%d cards are kept", len(c.kept))
	}
}

func TestCacheForgetsAFailure(t *testing.T) {
	c := newCache()
	broken := errors.New("broken")
	if _, err := c.get(t.Context(), "a", func() (Image, error) { return Image{}, broken }); !errors.Is(err, broken) {
		t.Errorf("error %v", err)
	}
	if got, err := c.get(t.Context(), "a", func() (Image, error) { return Image{Version: "a"}, nil }); err != nil || got.Version != "a" {
		t.Errorf("%v, %v", got, err)
	}
}

func TestCacheDoesNotWaitForever(t *testing.T) {
	c := newCache()
	for range maxDrawings {
		c.slots <- struct{}{}
	}
	ctx, cancel := context.WithTimeout(t.Context(), time.Millisecond)
	defer cancel()
	if _, err := c.get(ctx, "a", nil); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("error %v", err)
	}
}
