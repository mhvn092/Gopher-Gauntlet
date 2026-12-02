// Package copy_by_value_and_cond covers:
//  1. Copying a struct containing a sync.Mutex (value receiver or struct copy) breaks locking!
//  2. Using sync.Cond properly: ALWAYS wait inside `for !condition()` (never `if`),
//     handling spurious wakeups and closed-queue shutdown cleanly.
package copy_by_value_and_cond

import "sync"

// SafeBox wraps a value protected by a sync.Mutex.
// Notice all methods MUST use pointer receivers `*SafeBox` (never value receivers!).
type SafeBox[T any] struct {
	mu  sync.Mutex
	val T
}

func (b *SafeBox[T]) Set(v T) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.val = v
}

func (b *SafeBox[T]) Get() T {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.val
}

// BoundedQueue is a classic CondVar blocking queue with max capacity `cap`.
//   - Push blocks while len == cap (unless closed, returning false).
//   - Pop blocks while len == 0 and not closed; when closed and empty, returns (zero, false).
//   - Close wakes ALL waiting producers and consumers via Broadcast!
type BoundedQueue[T any] struct {
	mu       sync.Mutex
	notEmpty *sync.Cond
	notFull  *sync.Cond
	items    []T
	cap      int
	closed   bool
}

func NewBoundedQueue[T any](capacity int) *BoundedQueue[T] {
	if capacity <= 0 {
		capacity = 1
	}
	q := &BoundedQueue[T]{cap: capacity}
	q.notEmpty = sync.NewCond(&q.mu)
	q.notFull = sync.NewCond(&q.mu)
	return q
}

func (q *BoundedQueue[T]) Push(v T) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	for len(q.items) == q.cap && !q.closed {
		q.notFull.Wait()
	}
	if q.closed {
		return false
	}
	q.items = append(q.items, v)
	q.notEmpty.Signal()
	return true
}

func (q *BoundedQueue[T]) Pop() (T, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	for len(q.items) == 0 && !q.closed {
		q.notEmpty.Wait()
	}
	if len(q.items) == 0 {
		var zero T
		return zero, false
	}
	v := q.items[0]
	var zero T
	q.items[0] = zero // avoid retaining popped pointers!
	q.items = q.items[1:]
	if len(q.items) == 0 {
		q.items = nil // release backing array once drained
	}
	q.notFull.Signal()
	return v, true
}

func (q *BoundedQueue[T]) Close() {
	q.mu.Lock()
	q.closed = true
	q.notEmpty.Broadcast()
	q.notFull.Broadcast()
	q.mu.Unlock()
}
