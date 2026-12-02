// Package bounded_weighted_semaphore implements a FIFO-fair Weighted Semaphore:
//   - `Acquire(ctx, n)` blocks if `cur + n > max` OR if any earlier waiter is queued
//     (preventing large requests from starving under a flood of small requests!).
//   - `Release(n)` releases `n` units and wakes consecutive head waiters while they fit.
//   - SUBTLE EDGE CASE 1: If a head waiter's `ctx` cancels, smaller waiters queued behind
//     it might now fit and MUST be woken up immediately!
//   - SUBTLE EDGE CASE 2: If `ctx` cancels concurrently with `Release` closing the waiter's
//     `ready` channel, you MUST return the granted capacity via `releaseLocked(n)` so no
//     capacity is ever leaked!
package bounded_weighted_semaphore

import (
	"container/list"
	"context"
	"errors"
	"sync"
)

var ErrExceedsMaxWeight = errors.New("requested weight exceeds semaphore capacity")

type waiter struct {
	n     int64
	ready chan struct{}
}

type Weighted struct {
	mu      sync.Mutex
	max     int64
	cur     int64
	waiters list.List
}

func NewWeighted(maxWeight int64) *Weighted {
	return &Weighted{max: maxWeight}
}

func (s *Weighted) TryAcquire(n int64) bool {
	if n < 0 {
		panic("semaphore: negative weight")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.waiters.Len() == 0 && s.max-s.cur >= n {
		s.cur += n
		return true
	}
	return false
}

func (s *Weighted) Acquire(ctx context.Context, n int64) error {
	if n < 0 {
		panic("semaphore: negative weight")
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	s.mu.Lock()
	if n > s.max {
		s.mu.Unlock()
		return ErrExceedsMaxWeight
	}
	if s.waiters.Len() == 0 && s.max-s.cur >= n {
		s.cur += n
		s.mu.Unlock()
		return nil
	}

	w := &waiter{n: n, ready: make(chan struct{})}
	elem := s.waiters.PushBack(w)
	s.mu.Unlock()

	select {
	case <-w.ready:
		return nil
	case <-ctx.Done():
		s.mu.Lock()
		select {
		case <-w.ready:
			// Capacity was already granted concurrently; return it so nothing leaks.
			s.cur -= n
			s.notifyWaitersLocked()
		default:
			s.waiters.Remove(elem)
			s.notifyWaitersLocked()
		}
		s.mu.Unlock()
		return ctx.Err()
	}
}

func (s *Weighted) Release(n int64) {
	if n < 0 {
		panic("semaphore: negative weight")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cur -= n
	if s.cur < 0 {
		panic("semaphore: released more than acquired")
	}
	s.notifyWaitersLocked()
}

func (s *Weighted) notifyWaitersLocked() {
	for {
		front := s.waiters.Front()
		if front == nil {
			break
		}
		w := front.Value.(*waiter)
		if s.max-s.cur < w.n {
			// Strict FIFO: stop at the first waiter that doesn't fit yet.
			break
		}
		s.cur += w.n
		s.waiters.Remove(front)
		close(w.ready)
	}
}
