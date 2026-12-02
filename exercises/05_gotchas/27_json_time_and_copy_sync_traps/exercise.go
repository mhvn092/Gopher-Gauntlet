// Package json_time_and_copy_sync_traps covers:
//  1. `json.NewDecoder` + `UseNumber()` to prevent `float64` precision loss on int64.
//  2. Go 1.24 `omitzero` struct tag for zero `time.Time` / zero structs.
//  3. `time.Time.Equal` vs `==` (monotonic clock & location pointer trap).
//  4. Pointer receivers on mutex structs + `sync.Cond` `for !condition()` loops.
package json_time_and_copy_sync_traps

import (
	"encoding/json"
	"strings"
	"sync"
	"time"
)

func DecodeExactInt64(jsonStr, field string) (int64, error) {
	dec := json.NewDecoder(strings.NewReader(jsonStr))
	dec.UseNumber()
	var m map[string]any
	if err := dec.Decode(&m); err != nil {
		return 0, err
	}
	num, ok := m[field].(json.Number)
	if !ok {
		return 0, &json.UnmarshalTypeError{Value: "non-number"}
	}
	return num.Int64()
}

type AuditEvent struct {
	ID        string    `json:"id"`
	UpdatedAt time.Time `json:"updated_at,omitzero"`
}

func MarshalAuditEvent(ev AuditEvent) (string, error) {
	b, err := json.Marshal(ev)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func SameInstant(a, b time.Time) bool {
	return a.Equal(b)
}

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
	q.items[0] = zero
	q.items = q.items[1:]
	if len(q.items) == 0 {
		q.items = nil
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
