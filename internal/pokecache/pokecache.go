package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	cache    map[string]cacheEntry
	interval time.Duration
	mu       sync.Mutex
}

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

func NewCache(interval time.Duration) *Cache {
	cache := Cache{interval: interval, cache: map[string]cacheEntry{}}
	ticker := time.NewTicker(interval)
	go func() {
		for range ticker.C {
			cache.reapLoop()
		}
	}()
	return &cache
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cache[key] = cacheEntry{val: val, createdAt: time.Now()}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	value, hasKey := c.cache[key]
	if !hasKey {
		return nil, false
	}
	return value.val, true
}

func (c *Cache) reapLoop() {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := time.Now()
	for key, value := range c.cache {
		if now.Sub(value.createdAt) > c.interval {
			delete(c.cache, key)
		}
	}
}
