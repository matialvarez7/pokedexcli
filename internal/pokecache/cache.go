package pokecache

import (
	"sync"
	"time"
)

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

type Cache struct {
	mu         *sync.Mutex
	CacheEntry map[string]cacheEntry
}

func NewCache(interval time.Duration) Cache {
	cache := Cache{
		CacheEntry: map[string]cacheEntry{},
		mu:         &sync.Mutex{},
	}

	go cache.reapLoop(interval)

	return cache
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.CacheEntry[key] = cacheEntry{
		val:       val,
		createdAt: time.Now(),
	}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	cacheElem, ok := c.CacheEntry[key]
	if !ok {
		return nil, false
	}

	return cacheElem.val, true
}

func (c *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	for range ticker.C {
		c.mu.Lock()
		for key, element := range c.CacheEntry {
			elapsed := time.Since(element.createdAt)
			if elapsed > interval {
				delete(c.CacheEntry, key)
			}
		}
		c.mu.Unlock()
	}
}
