package cache

import (
	"context"
	"sync"
	"time"
)

// Cache defines the caching contract.
// Current implementation: in-memory with TTL.
// Future: swap to Redis by implementing this interface.
type Cache interface {
	Get(ctx context.Context, key string) ([]byte, bool)
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
	Flush(ctx context.Context) error
}

// entry holds a cached value with its expiration time.
type entry struct {
	value     []byte
	expiresAt time.Time
}

type inMemory struct {
	mu    sync.RWMutex
	items map[string]entry
}

// NewInMemory creates a thread-safe in-memory cache.
// For production at scale, replace with NewRedis(redisClient).
func NewInMemory() Cache {
	c := &inMemory{
		items: make(map[string]entry),
	}
	// Background goroutine cleans expired entries every minute
	go c.evict()
	return c
}

func (c *inMemory) Get(_ context.Context, key string) ([]byte, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	e, ok := c.items[key]
	if !ok || time.Now().After(e.expiresAt) {
		return nil, false
	}
	return e.value, true
}

func (c *inMemory) Set(_ context.Context, key string, value []byte, ttl time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.items[key] = entry{
		value:     value,
		expiresAt: time.Now().Add(ttl),
	}
	return nil
}

func (c *inMemory) Delete(_ context.Context, key string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.items, key)
	return nil
}

func (c *inMemory) Flush(_ context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items = make(map[string]entry)
	return nil
}

func (c *inMemory) evict() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		c.mu.Lock()
		now := time.Now()
		for k, e := range c.items {
			if now.After(e.expiresAt) {
				delete(c.items, k)
			}
		}
		c.mu.Unlock()
	}
}
