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

// Observe updates the maximum atomically using a lock-free CompareAndSwap loop.
func (a *AtomicMax) Observe(v int64) int64 {
	// TODO: implement lock-free CAS loop
	return 0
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
	// TODO: run l.init() once via l.once.Do and return l.val
	var zero T
	return zero
}

type SafeCounter struct {
	mu sync.Mutex
	n  int
}

func (c *SafeCounter) addLocked(delta int) int {
	c.n += delta
	return c.n
}

// AddAndDouble adds delta and doubles the counter atomically under ONE lock
// (never re-lock a non-reentrant sync.Mutex!).
func (c *SafeCounter) AddAndDouble(delta int) int {
	// TODO: lock c.mu once, call c.addLocked twice, unlock
	return 0
}

func (c *SafeCounter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.n
}
