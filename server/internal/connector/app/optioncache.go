package app

import (
	"sync"
	"time"

	"github.com/Chezrush/AREA/server/internal/connector/catalog"
)

// optionCache keeps the pages of choices that providers gave, for a short time.
// It is private to the process: another replica asks the provider again.
type optionCache struct {
	ttl time.Duration
	// capacity bounds the choices kept. An empty page counts as one.
	capacity int

	mu    sync.Mutex
	pages map[string]cachedPage
	// order lists the keys of pages from the oldest, which expires first.
	order []string
	size  int
}

type cachedPage struct {
	page    catalog.OptionPage
	expires time.Time
}

func newOptionCache(ttl time.Duration, capacity int) *optionCache {
	return &optionCache{ttl: ttl, capacity: capacity, pages: map[string]cachedPage{}}
}

func (c *optionCache) get(key string, now time.Time) (catalog.OptionPage, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	cached, ok := c.pages[key]
	if !ok || !now.Before(cached.expires) {
		return catalog.OptionPage{}, false
	}
	return cached.page, true
}

// put keeps page, and forgets what expired, then the oldest pages when there is
// no room.
func (c *optionCache) put(key string, page catalog.OptionPage, now time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	weight := weigh(page)
	for len(c.order) > 0 && (c.size+weight > c.capacity || !now.Before(c.pages[c.order[0]].expires)) {
		oldest := c.order[0]
		c.size -= weigh(c.pages[oldest].page)
		delete(c.pages, oldest)
		c.order = c.order[1:]
	}
	// A page that a concurrent request has just kept stays as it is.
	if _, kept := c.pages[key]; kept || weight > c.capacity {
		return
	}
	c.pages[key] = cachedPage{page: page, expires: now.Add(c.ttl)}
	c.order = append(c.order, key)
	c.size += weight
}

func weigh(page catalog.OptionPage) int { return len(page.Options) + 1 }
