package cache

import (
	"sync"
	"time"
)

type Item struct {
	Value      interface{}
	ExpireAt   time.Time
	IsForever  bool
}

func (i *Item) IsExpired() bool {
	if i.IsForever {
		return false
	}
	return time.Now().After(i.ExpireAt)
}

type MemoryCache struct {
	items map[string]*Item
	mu    sync.RWMutex
	cap   int
	ttl   time.Duration
}

func NewMemoryCache(capacity int, ttlSeconds int) *MemoryCache {
	c := &MemoryCache{
		items: make(map[string]*Item),
		cap:   capacity,
		ttl:   time.Duration(ttlSeconds) * time.Second,
	}
	go c.cleanup()
	return c
}

func (c *MemoryCache) Set(key string, value interface{}) {
	c.SetWithTTL(key, value, c.ttl)
}

func (c *MemoryCache) SetWithTTL(key string, value interface{}, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if len(c.items) >= c.cap {
		c.evict()
	}

	c.items[key] = &Item{
		Value:     value,
		ExpireAt:  time.Now().Add(ttl),
		IsForever: ttl == 0,
	}
}

func (c *MemoryCache) SetForever(key string, value interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if len(c.items) >= c.cap {
		c.evict()
	}

	c.items[key] = &Item{
		Value:     value,
		IsForever: true,
	}
}

func (c *MemoryCache) Get(key string) (interface{}, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	item, exists := c.items[key]
	if !exists || item.IsExpired() {
		return nil, false
	}
	return item.Value, true
}

func (c *MemoryCache) Delete(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.items, key)
}

func (c *MemoryCache) Clear() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items = make(map[string]*Item)
}

func (c *MemoryCache) Size() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.items)
}

func (c *MemoryCache) Keys() []string {
	c.mu.RLock()
	defer c.mu.RUnlock()

	keys := make([]string, 0, len(c.items))
	for k := range c.items {
		keys = append(keys, k)
	}
	return keys
}

func (c *MemoryCache) Exists(key string) bool {
	c.mu.RLock()
	defer c.mu.RUnlock()

	item, exists := c.items[key]
	if !exists {
		return false
	}
	return !item.IsExpired()
}

func (c *MemoryCache) Increment(key string) int64 {
	return c.IncrementBy(key, 1)
}

func (c *MemoryCache) IncrementBy(key string, delta int64) int64 {
	c.mu.Lock()
	defer c.mu.Unlock()

	item, exists := c.items[key]
	if !exists || item.IsExpired() {
		c.items[key] = &Item{
			Value:     delta,
			ExpireAt:  time.Now().Add(c.ttl),
			IsForever: false,
		}
		return delta
	}

	val, ok := item.Value.(int64)
	if !ok {
		val = 0
	}
	val += delta
	item.Value = val
	return val
}

func (c *MemoryCache) evict() {
	oldestKey := ""
	oldestTime := time.Now()

	for k, v := range c.items {
		if v.ExpireAt.Before(oldestTime) {
			oldestTime = v.ExpireAt
			oldestKey = k
		}
	}

	if oldestKey != "" {
		delete(c.items, oldestKey)
	}
}

func (c *MemoryCache) cleanup() {
	ticker := time.NewTicker(60 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		c.mu.Lock()
		for k, v := range c.items {
			if v.IsExpired() {
				delete(c.items, k)
			}
		}
		c.mu.Unlock()
	}
}

func (c *MemoryCache) GetOrSet(key string, fn func() (interface{}, error)) (interface{}, error) {
	if val, ok := c.Get(key); ok {
		return val, nil
	}

	val, err := fn()
	if err != nil {
		return nil, err
	}

	c.Set(key, val)
	return val, nil
}
