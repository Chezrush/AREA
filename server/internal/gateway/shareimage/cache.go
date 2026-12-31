package shareimage

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"

	"github.com/Chezrush/AREA/server/internal/platform/crypto"
)

// Anyone can ask for a drawing, which takes some processor time, and a kept image takes about 90 KB: both
// are bounded to protect the gateway, whatever the traffic.
const (
	maxKept     = 200
	maxDrawings = 2
)

// cache keeps the drawn cards by content: a card whose title changes is another card.
type cache struct {
	slots chan struct{}

	mu   sync.Mutex
	kept map[string]Image
}

func newCache() *cache {
	return &cache{slots: make(chan struct{}, maxDrawings), kept: map[string]Image{}}
}

// get returns the card of a content, drawn the first time it is asked for. It fails when ctx ends
// before its turn to draw.
func (c *cache) get(ctx context.Context, content any, draw func() (Image, error)) (Image, error) {
	data, err := json.Marshal(content)
	if err != nil {
		return Image{}, fmt.Errorf("share image: %w", err)
	}
	key := string(crypto.Digest(data))
	if image, ok := c.find(key); ok {
		return image, nil
	}

	select {
	case c.slots <- struct{}{}:
		defer func() { <-c.slots }()
	case <-ctx.Done():
		return Image{}, fmt.Errorf("wait to draw a share image: %w", ctx.Err())
	}
	// Another request may have drawn it meanwhile.
	if image, ok := c.find(key); ok {
		return image, nil
	}
	image, err := draw()
	if err != nil {
		return Image{}, err
	}
	c.keep(key, image)
	return image, nil
}

func (c *cache) find(key string) (Image, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	image, ok := c.kept[key]
	return image, ok
}

func (c *cache) keep(key string, image Image) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.kept) >= maxKept {
		// Any of them: the cards in use come back at the cost of one drawing.
		for other := range c.kept {
			delete(c.kept, other)
			break
		}
	}
	c.kept[key] = image
}
