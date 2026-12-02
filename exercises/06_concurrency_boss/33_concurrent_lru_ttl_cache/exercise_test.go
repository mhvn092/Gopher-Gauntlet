package concurrent_lru_ttl_cache

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestLRUTTLCache(t *testing.T) {
	var now atomic.Int64
	now.Store(time.Unix(1000, 0).UnixNano())
	c := NewCache[string, int](2, func() time.Time { return time.Unix(0, now.Load()) })
	c.Set("a", 1, time.Minute)
	c.Set("b", 2, time.Minute)
	c.Get("a")
	c.Set("c", 3, 10*time.Second)
	if _, ok := c.Get("b"); ok {
		t.Fatalf("expected b evicted")
	}
	now.Add(int64(15 * time.Second))
	if _, ok := c.Get("c"); ok || c.Len() != 1 {
		t.Fatalf("expected c expired and Len=1, got %d", c.Len())
	}

	cc := NewCache[int, int](16, nil)
	var wg sync.WaitGroup
	for g := range 10 {
		wg.Go(func() {
			for i := range 200 {
				k := (g*17 + i) % 32
				switch i % 4 {
				case 0, 1:
					cc.Set(k, i, 20*time.Millisecond)
				case 2:
					cc.Get(k)
				case 3:
					cc.Delete(k)
				}
			}
		})
	}
	wg.Wait()
}
