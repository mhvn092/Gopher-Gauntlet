// Package mutexes_and_atomics covers sync.Mutex, sync.Once, and lock-free CAS
// loops with sync/atomic.
//
// Gotcha refresher:
//   - `sync.Mutex` is NOT reentrant! Locking twice in the same goroutine deadlocks.
//   - Use an unexported `xxxLocked()` helper when a locked method needs shared logic.
//   - `atomic.Int64.CompareAndSwap(old, new)` enables lock-free monotonic updates.
package mutexes_and_atomics

import (
	"sync"
	"sync/atomic"
)

// AtomicMax tracks the highest int64 value observed without using any mutex.
type AtomicMax struct {
	max atomic.Int64
}

// Observe updates the stored maximum if v > current max (lock-free CAS loop).
// Returns the new maximum after this observation.
func (a *AtomicMax) Observe(v int64) int64 {
	for {
		cur := a.max.Load()
		if v <= cur {
			return cur
		}
		if a.max.CompareAndSwap(cur, v) {
			return v
		}
	}
}

func (a *AtomicMax) Load() int64 {
	return a.max.Load()
}

// LazyConfig initializes a heavy value at most once using sync.Once,
// safe for concurrent callers.
type LazyConfig[T any] struct {
	once sync.Once
	init func() T
	val  T
}

func NewLazyConfig[T any](init func() T) *LazyConfig[T] {
	return &LazyConfig[T]{init: init}
}

func (l *LazyConfig[T]) Get() T {
	l.once.Do(func() {
		l.val = l.init()
	})
	return l.val
}

// SafeCounter demonstrates avoiding recursive Mutex deadlock.
type SafeCounter struct {
	mu sync.Mutex
	n  int
}

func (c *SafeCounter) addLocked(delta int) int {
	c.n += delta
	return c.n
}

// AddAndDouble adds delta and then doubles the counter atomically under ONE lock
// (do NOT call another locking method while holding c.mu!).
func (c *SafeCounter) AddAndDouble(delta int) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.addLocked(delta)
	return c.addLocked(c.n)
}

func (c *SafeCounter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.n
}
