// Package bounded_weighted_semaphore implements a FIFO-fair Weighted Semaphore
// with head-cancel unblocking and concurrent-grant refund safety.
package bounded_weighted_semaphore

import (
	"context"
	"errors"
	"sync"
)

var ErrExceedsMaxWeight = errors.New("requested weight exceeds semaphore capacity")

type Weighted struct {
	mu sync.Mutex
	// TODO: add max, cur, and FIFO waiters list
}

func NewWeighted(maxWeight int64) *Weighted {
	// TODO: initialize Weighted semaphore
	return &Weighted{}
}

func (s *Weighted) TryAcquire(n int64) bool {
	// TODO: acquire immediately iff waiters empty and max-cur >= n
	return false
}

func (s *Weighted) Acquire(ctx context.Context, n int64) error {
	// TODO: FIFO-fair acquire; on ctx.Done(), refund if concurrently granted else remove & notifyWaitersLocked
	return nil
}

func (s *Weighted) Release(n int64) {
	// TODO: subtract n and wake consecutive fitting waiters from front of FIFO queue
}
