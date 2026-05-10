package pokecache

import (
	"time"
	"sync"
)

type cacheEntry struct {
	createdAt time.Time
	val []byte
}

type Cache struct {
	entries map[string]cacheEntry
	mu sync.Mutex
}


func (c *Cache) Add(key string, val []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	var ce cacheEntry
	ce.createdAt = time.Now()
	ce.val = val
	c.entries[key] = ce
	return nil
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	ce, prs := c.entries[key]
	return ce.val, prs
}

func (c *Cache) reapLoop(interval time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for key, val := range c.entries {
		if(time.Since(val.createdAt) >= interval){
			delete(c.entries, key)
		}
	}
}

func NewCache(interval time.Duration) Cache {
	c := Cache{ entries: make(map[string]cacheEntry),
	}

	var cTimer = time.NewTicker(interval)
	go func() {
        	for range cTimer.C {
			c.reapLoop(interval)
		}
        	
    	}()
	return c
}



