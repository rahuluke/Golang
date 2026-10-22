package ttlcache

import (
	"sync"
	"time"
)

type TTLCache struct {
	mu    sync.RWMutex
	items map[string]cacheItem
	ttl   time.Duration
}

type cacheItem struct {
	value     any
	expiresAt time.Time
}

func NewTTLCache(ttl time.Duration) *TTLCache {
	return &TTLCache{
		items: make(map[string]cacheItem),
		ttl:   ttl,
	}
}

func (c *TTLCache) Set(key string, value any) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items[key] = cacheItem{
		value:     value,
		expiresAt: time.Now().Add(c.ttl),
	}
}

func (c *TTLCache) Get(key string) (any, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	item, ok := c.items[key]
	if !ok {
		return nil, false
	}
	if time.Now().After(item.expiresAt) {
		return nil, false
	}
	return item.value, true
}

func (c *TTLCache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.items, key)
}

func (c *TTLCache) Len() int {
	c.mu.RLock()
	defer c.mu.RUnlock()

	count := 0
	now := time.Now()
	for _, item := range c.items {
		if now.Before(item.expiresAt) {
			count++
		}
	}
	return count
}

type SyncMapTTLCache struct {
	items sync.Map
	ttl   time.Duration
}

func NewSyncMapTTLCache(ttl time.Duration) *SyncMapTTLCache {
	return &SyncMapTTLCache{ttl: ttl}
}

func (c *SyncMapTTLCache) Set(key string, value any) {
	c.items.Store(key, cacheItem{
		value:     value,
		expiresAt: time.Now().Add(c.ttl),
	})
}

func (c *SyncMapTTLCache) Get(key string) (any, bool) {
	v, ok := c.items.Load(key)
	if !ok {
		return nil, false
	}
	item := v.(cacheItem)
	if time.Now().After(item.expiresAt) {
		c.items.Delete(key)
		return nil, false
	}
	return item.value, true
}

func (c *SyncMapTTLCache) Delete(key string) {
	c.items.Delete(key)
}

func (c *SyncMapTTLCache) Len() int {
	count := 0
	now := time.Now()
	c.items.Range(func(_, v any) bool {
		item := v.(cacheItem)
		if now.Before(item.expiresAt) {
			count++
		}
		return true
	})
	return count
}
