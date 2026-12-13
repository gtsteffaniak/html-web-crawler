package fetch

import (
	"sync"
	"time"
)

type cacheEntry struct {
	result    *FetchResult
	expiresAt time.Time
	bytes     int64
}

// boundedCache is a mutex-protected LRU with TTL and total byte budget.
type boundedCache struct {
	mu         sync.Mutex
	maxEntries int
	maxBytes   int64
	ttl        time.Duration
	usedBytes  int64
	order      []cacheKey
	items      map[cacheKey]*cacheEntry
}

func newBoundedCache(maxEntries int, maxBytes int64, ttl time.Duration) *boundedCache {
	if maxEntries <= 0 || maxBytes <= 0 || ttl <= 0 {
		return nil
	}
	return &boundedCache{
		maxEntries: maxEntries,
		maxBytes:   maxBytes,
		ttl:        ttl,
		items:      make(map[cacheKey]*cacheEntry),
	}
}

func (c *boundedCache) Get(key cacheKey) (*FetchResult, bool) {
	if c == nil {
		return nil, false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.items[key]
	if !ok {
		return nil, false
	}
	if time.Now().After(e.expiresAt) {
		c.removeLocked(key)
		return nil, false
	}
	c.touchLocked(key)
	cp := *e.result
	return &cp, true
}

func (c *boundedCache) Put(key cacheKey, res *FetchResult) {
	if c == nil || res == nil {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	size := int64(len(res.Content) + len(res.Title) + len(res.Note))
	if size > c.maxBytes {
		return
	}
	if old, ok := c.items[key]; ok {
		c.usedBytes -= old.bytes
		c.removeKeyLocked(key)
	}
	for c.usedBytes+size > c.maxBytes || len(c.items) >= c.maxEntries {
		if len(c.order) == 0 {
			break
		}
		oldest := c.order[0]
		c.removeLocked(oldest)
	}
	cp := *res
	c.items[key] = &cacheEntry{
		result:    &cp,
		expiresAt: time.Now().Add(c.ttl),
		bytes:     size,
	}
	c.order = append(c.order, key)
	c.usedBytes += size
}

func (c *boundedCache) touchLocked(key cacheKey) {
	for i, k := range c.order {
		if k == key {
			c.order = append(c.order[:i], c.order[i+1:]...)
			c.order = append(c.order, key)
			return
		}
	}
}

func (c *boundedCache) removeLocked(key cacheKey) {
	if e, ok := c.items[key]; ok {
		c.usedBytes -= e.bytes
	}
	c.removeKeyLocked(key)
}

func (c *boundedCache) removeKeyLocked(key cacheKey) {
	delete(c.items, key)
	for i, k := range c.order {
		if k == key {
			c.order = append(c.order[:i], c.order[i+1:]...)
			break
		}
	}
}
