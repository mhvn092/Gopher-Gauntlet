// Package concurrent_lru_ttl_cache builds a thread-safe O(1) LRU cache with per-entry TTL:
//   - `Set(key, val, ttl)`: inserts or updates key, moves to MRU front; if at capacity,
//     evicts expired entries first, or the least-recently-used tail entry!
//   - `Get(key)`: returns (val, true) and moves to MRU front; if expired (`!now.Before(expiresAt)`),
//     deletes it and returns (zero, false).
//   - `Delete(key)` and `PurgeExpired() int`.
package concurrent_lru_ttl_cache

import (
	"container/list"
	"sync"
	"time"
)

type entry[K comparable, V any] struct {
	key       K
	val       V
	hasTTL    bool
	expiresAt time.Time
}

type Cache[K comparable, V any] struct {
	mu       sync.Mutex
	capacity int
	clock    func() time.Time
	ll       *list.List
	items    map[K]*list.Element
}

func NewCache[K comparable, V any](capacity int, clock func() time.Time) *Cache[K, V] {
	if capacity <= 0 {
		capacity = 1
	}
	if clock == nil {
		clock = time.Now
	}
	return &Cache[K, V]{
		capacity: capacity,
		clock:    clock,
		ll:       list.New(),
		items:    make(map[K]*list.Element, capacity),
	}
}

func (e *entry[K, V]) isExpired(now time.Time) bool {
	return e.hasTTL && !now.Before(e.expiresAt)
}

func (c *Cache[K, V]) removeElemLocked(el *list.Element) {
	c.ll.Remove(el)
	ent := el.Value.(*entry[K, V])
	delete(c.items, ent.key)
}

func (c *Cache[K, V]) purgeExpiredLocked(now time.Time) int {
	removed := 0
	for el := c.ll.Back(); el != nil; {
		prev := el.Prev()
		if el.Value.(*entry[K, V]).isExpired(now) {
			c.removeElemLocked(el)
			removed++
		}
		el = prev
	}
	return removed
}

func (c *Cache[K, V]) Set(key K, val V, ttl time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := c.clock()

	var exp time.Time
	hasTTL := ttl > 0
	if hasTTL {
		exp = now.Add(ttl)
	}

	if el, ok := c.items[key]; ok {
		ent := el.Value.(*entry[K, V])
		ent.val = val
		ent.hasTTL = hasTTL
		ent.expiresAt = exp
		c.ll.MoveToFront(el)
		return
	}

	if len(c.items) >= c.capacity {
		c.purgeExpiredLocked(now)
	}
	for len(c.items) >= c.capacity {
		if tail := c.ll.Back(); tail != nil {
			c.removeElemLocked(tail)
		} else {
			break
		}
	}

	el := c.ll.PushFront(&entry[K, V]{
		key:       key,
		val:       val,
		hasTTL:    hasTTL,
		expiresAt: exp,
	})
	c.items[key] = el
}

func (c *Cache[K, V]) Get(key K) (V, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	el, ok := c.items[key]
	if !ok {
		var zero V
		return zero, false
	}
	ent := el.Value.(*entry[K, V])
	if ent.isExpired(c.clock()) {
		c.removeElemLocked(el)
		var zero V
		return zero, false
	}
	c.ll.MoveToFront(el)
	return ent.val, true
}

func (c *Cache[K, V]) Delete(key K) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	el, ok := c.items[key]
	if !ok {
		return false
	}
	c.removeElemLocked(el)
	return true
}

func (c *Cache[K, V]) PurgeExpired() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.purgeExpiredLocked(c.clock())
}

func (c *Cache[K, V]) Len() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.purgeExpiredLocked(c.clock())
	return len(c.items)
}
