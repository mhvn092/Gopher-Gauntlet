// Package concurrent_lru_ttl_cache builds a thread-safe O(1) LRU + TTL cache.
package concurrent_lru_ttl_cache

import (
	"sync"
	"time"
)

type Cache[K comparable, V any] struct {
	mu sync.Mutex
	// TODO: add capacity, clock, *list.List, map[K]*list.Element
}

func NewCache[K comparable, V any](capacity int, clock func() time.Time) *Cache[K, V] {
	// TODO: initialize Cache
	return &Cache[K, V]{}
}

func (c *Cache[K, V]) Set(key K, val V, ttl time.Duration) {
	// TODO: insert/update entry, MoveToFront, purge expired or evict LRU tail if at capacity
}

func (c *Cache[K, V]) Get(key K) (V, bool) {
	// TODO: check expiration (!now.Before(expiresAt)), MoveToFront if valid, else delete & miss
	var zero V
	return zero, false
}

func (c *Cache[K, V]) Delete(key K) bool {
	// TODO: delete key if present
	return false
}

func (c *Cache[K, V]) PurgeExpired() int {
	// TODO: remove and count all expired entries
	return 0
}

func (c *Cache[K, V]) Len() int {
	// TODO: purge expired entries and return remaining count
	return 0
}
