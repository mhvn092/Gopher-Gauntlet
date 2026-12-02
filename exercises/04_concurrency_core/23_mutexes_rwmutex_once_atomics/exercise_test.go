package mutexes_rwmutex_once_atomics

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestAtomicMaxOnceAndSafeCounter(t *testing.T) {
	var m AtomicMax
	var wg sync.WaitGroup
	for g := range 12 {
		wg.Go(func() {
			for i := range 200 {
				m.Observe(int64(g*1000 + i))
			}
		})
	}
	wg.Wait()
	if m.Load() != 11199 {
		t.Fatalf("AtomicMax = %d, want 11199", m.Load())
	}

	var calls atomic.Int32
	cfg := NewLazyConfig(func() string { calls.Add(1); return "ok" })
	for range 20 {
		wg.Go(func() {
			if cfg.Get() != "ok" {
				t.Errorf("wrong config")
			}
		})
	}
	wg.Wait()
	if calls.Load() != 1 {
		t.Fatalf("calls = %d, want 1", calls.Load())
	}

	var c SafeCounter
	if c.AddAndDouble(5) != 10 || c.Value() != 10 {
		t.Fatalf("SafeCounter failed: %d", c.Value())
	}
}
