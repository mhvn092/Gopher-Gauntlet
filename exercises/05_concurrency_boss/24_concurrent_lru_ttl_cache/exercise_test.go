package concurrent_lru_ttl_cache

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestLRUEvictionAndTTL(t *testing.T) {
	var now atomic.Int64
	now.Store(time.Unix(1000, 0).UnixNano())
	clk := func() time.Time { return time.Unix(0, now.Load()) }

	c := NewCache[string, int](2, clk)
	c.Set("a", 1, time.Minute)
	c.Set("b", 2, time.Minute)

	// Access "a" so "b" becomes LRU.
	if v, ok := c.Get("a"); !ok || v != 1 {
		t.Fatalf("Get(a) = (%d, %v)", v, ok)
	}
	c.Set("c", 3, 10*time.Second) // evicts "b"
	if _, ok := c.Get("b"); ok {
		t.Fatalf("expected b to be evicted as LRU")
	}

	// Advance 15s -> "c" expires, "a" remains.
	now.Add(int64(15 * time.Second))
	if _, ok := c.Get("c"); ok {
		t.Fatalf("expected c to be expired")
	}
	if v, ok := c.Get("a"); !ok || v != 1 {
		t.Fatalf("expected a to still be valid, got (%d, %v)", v, ok)
	}
	if c.Len() != 1 {
		t.Fatalf("Len() = %d, want 1", c.Len())
	}
}

func TestCacheConcurrentHammer(t *testing.T) {
	c := NewCache[int, int](16, nil)
	var wg sync.WaitGroup
	for g := range 12 {
		wg.Go(func() {
			for i := range 300 {
				k := (g*31 + i) % 32
				switch i % 4 {
				case 0, 1:
					c.Set(k, i, 25*time.Millisecond)
				case 2:
					c.Get(k)
				case 3:
					c.Delete(k)
				}
			}
		})
	}
	wg.Wait()
	_ = c.PurgeExpired()
}
