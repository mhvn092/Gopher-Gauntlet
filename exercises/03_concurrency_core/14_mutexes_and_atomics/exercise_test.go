package mutexes_and_atomics

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestAtomicMaxConcurrent(t *testing.T) {
	var m AtomicMax
	var wg sync.WaitGroup
	for g := range 16 {
		wg.Go(func() {
			for i := range 200 {
				m.Observe(int64(g*1000 + i))
			}
		})
	}
	wg.Wait()
	if got := m.Load(); got != 15199 {
		t.Fatalf("AtomicMax.Load() = %d, want 15199", got)
	}
}

func TestLazyConfigOnce(t *testing.T) {
	var calls atomic.Int32
	cfg := NewLazyConfig(func() string {
		calls.Add(1)
		return "secret-token"
	})

	var wg sync.WaitGroup
	for range 32 {
		wg.Go(func() {
			if got := cfg.Get(); got != "secret-token" {
				t.Errorf("got %q, want secret-token", got)
			}
		})
	}
	wg.Wait()
	if calls.Load() != 1 {
		t.Fatalf("init called %d times, want 1", calls.Load())
	}
}

func TestSafeCounterNoDeadlock(t *testing.T) {
	var c SafeCounter
	if got := c.AddAndDouble(5); got != 10 {
		t.Fatalf("AddAndDouble(5) = %d, want 10", got)
	}
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			c.AddAndDouble(1)
		})
	}
	wg.Wait()
	if c.Value() <= 10 {
		t.Fatalf("unexpected counter value: %d", c.Value())
	}
}
