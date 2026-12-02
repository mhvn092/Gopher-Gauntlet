// Package select_timeouts_and_nil_channels covers select multiplexing, timers,
// and disabling select cases dynamically by setting closed channels to `nil`.
package select_timeouts_and_nil_channels

import (
	"context"
	"time"
)

// MergeTwo fans-in `a` and `b` until BOTH channels close or `ctx` cancels,
// setting exhausted channels to `nil` so `select` never busy-spins.
func MergeTwo[T any](ctx context.Context, a, b <-chan T) <-chan T {
	out := make(chan T)
	// TODO: loop while `a != nil || b != nil`, disabling closed cases with `a = nil` / `b = nil`
	close(out)
	return out
}

// RecvWithTimeout receives one item from ch, or returns (zero, false) on timeout/close/ctx cancel.
func RecvWithTimeout[T any](ctx context.Context, ch <-chan T, timeout time.Duration) (T, bool) {
	// TODO: use time.NewTimer + defer timer.Stop() in select
	var zero T
	return zero, false
}
