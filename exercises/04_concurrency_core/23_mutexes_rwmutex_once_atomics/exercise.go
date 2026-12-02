// Package mutexes_rwmutex_once_atomics covers sync.Mutex, sync.Once,
// non-reentrant mutex discipline, and lock-free CAS loops with atomic.Int64.
package mutexes_rwmutex_once_atomics

import (
	"sync"
	"sync/atomic"
)

type AtomicMax struct {
	max atomic.Int64
}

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

func (a *AtomicMax) Load() int64 { return a.max.Load() }

type LazyConfig[T any] struct {
	once sync.Once
	init func() T
	val  T
}

func NewLazyConfig[T any](init func() T) *LazyConfig[T] {
	return &LazyConfig[T]{init: init}
}

func (l *LazyConfig[T]) Get() T {
	l.once.Do(func() { l.val = l.init() })
	return l.val
}

type SafeCounter struct {
	mu sync.Mutex
	n  int
}

func (c *SafeCounter) addLocked(delta int) int {
	c.n += delta
	return c.n
}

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
