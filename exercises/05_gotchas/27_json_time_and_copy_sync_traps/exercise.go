// Package json_time_and_copy_sync_traps covers:
//  1. `json.NewDecoder` + `UseNumber()` to prevent `float64` precision loss on int64.
//  2. Go 1.24 `omitzero` struct tag for zero `time.Time` / zero structs.
//  3. `time.Time.Equal` vs `==` (monotonic clock & location pointer trap).
//  4. Pointer receivers on mutex structs + `sync.Cond` `for !condition()` loops.
package json_time_and_copy_sync_traps

import (
	"sync"
	"time"
)

// DecodeExactInt64 extracts an int64 JSON field without float64 precision loss
// (e.g. 9007199254740993). Use `json.NewDecoder` + `UseNumber()`.
func DecodeExactInt64(jsonStr, field string) (int64, error) {
	// TODO: decode using json.NewDecoder + dec.UseNumber() + json.Number.Int64()
	return 0, nil
}

// AuditEvent must omit UpdatedAt when it is the zero time.Time{}.
// TODO: add the proper Go 1.24 `json:"updated_at,omitzero"` struct tag!
type AuditEvent struct {
	ID        string    `json:"id"`
	UpdatedAt time.Time `json:"updated_at"`
}

func MarshalAuditEvent(ev AuditEvent) (string, error) {
	// TODO: json.Marshal(ev)
	return "", nil
}

// SameInstant reports whether a and b represent the exact same instant in time,
// ignoring monotonic clock readings and Location pointers.
func SameInstant(a, b time.Time) bool {
	// TODO: compare using time.Time.Equal
	return false
}

// BoundedQueue is a CondVar-backed blocking queue of fixed capacity.
//   - Push blocks while full && !closed; returns false if closed.
//   - Pop blocks while empty && !closed; returns (zero, false) when closed & empty.
//   - Close marks closed and Broadcasts to both conds.
type BoundedQueue[T any] struct {
	mu       sync.Mutex
	notEmpty *sync.Cond
	notFull  *sync.Cond
	// TODO: add items []T, cap int, closed bool
}

func NewBoundedQueue[T any](capacity int) *BoundedQueue[T] {
	// TODO: initialize BoundedQueue and bind sync.NewCond(&q.mu)
	return &BoundedQueue[T]{}
}

func (q *BoundedQueue[T]) Push(v T) bool {
	// TODO: lock q.mu, wait in `for len==cap && !closed`, append, Signal notEmpty
	return false
}

func (q *BoundedQueue[T]) Pop() (T, bool) {
	// TODO: lock q.mu, wait in `for len==0 && !closed`, pop (zeroing slot), Signal notFull
	var zero T
	return zero, false
}

func (q *BoundedQueue[T]) Close() {
	// TODO: lock q.mu, set closed=true, Broadcast notEmpty and notFull
}
