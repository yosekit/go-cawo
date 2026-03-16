package carbon

import (
	"sync"
	"time"
)

type cacheEntry struct {
	data      *CarbonIntensity
	expiresAt time.Time
}

type Cache struct {
	mu      sync.RWMutex
	entries map[string]*cacheEntry
	ttl     time.Duration
}

func NewCache(ttl time.Duration) *Cache {
	cache := &Cache{
		entries: make(map[string]*cacheEntry),
		ttl:     ttl,
	}
	
	go cache.cleanup()
	
	return cache
}

func (c *Cache) Get(zone string) *CarbonIntensity {
	c.mu.RLock()
	defer c.mu.RUnlock()
	
	entry, exists := c.entries[zone]
	if !exists || time.Now().After(entry.expiresAt) {
		return nil
	}
	
	return entry.data
}

func (c *Cache) Set(zone string, data *CarbonIntensity) {
	c.mu.Lock()
	defer c.mu.Unlock()
	
	c.entries[zone] = &cacheEntry{
		data:      data,
		expiresAt: time.Now().Add(c.ttl),
	}
}

func (c *Cache) cleanup() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()
	
	for range ticker.C {
		c.mu.Lock()
		now := time.Now()
		for zone, entry := range c.entries {
			if now.After(entry.expiresAt) {
				delete(c.entries, zone)
			}
		}
		c.mu.Unlock()
	}
}
