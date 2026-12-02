// Package select_timeouts_and_nil_channels demonstrates one of Go's cleanest
// concurrency idioms: disabling `select` cases using `nil` channels.
//
// Gotcha refresher:
//   - Reading from a CLOSED channel returns the zero value IMMEDIATELY (never blocks!),
//     which causes a tight 100%-CPU infinite loop inside a `for { select { ... } }`!
//   - Reading from or writing to a `nil` channel BLOCKS FOREVER, which inside `select`
//     cleanly disables that case!
package select_timeouts_and_nil_channels

import (
	"context"
	"time"
)

// MergeTwo fans-in two channels `a` and `b` into a single output channel,
// closing `out` once BOTH `a` and `b` have closed (or when ctx is cancelled).
// Must NOT busy-spin when one of the two channels closes early!
func MergeTwo[T any](ctx context.Context, a, b <-chan T) <-chan T {
	out := make(chan T)
	go func() {
		defer close(out)
		for a != nil || b != nil {
			select {
			case <-ctx.Done():
				return
			case v, ok := <-a:
				if !ok {
					a = nil
					continue
				}
				select {
				case <-ctx.Done():
					return
				case out <- v:
				}
			case v, ok := <-b:
				if !ok {
					b = nil
					continue
				}
				select {
				case <-ctx.Done():
					return
				case out <- v:
				}
			}
		}
	}()
	return out
}

// RecvWithTimeout receives one item from `ch`, returning (zero, false)
// if `timeout` elapses or `ch` is closed or `ctx` is cancelled.
// Uses time.NewTimer + defer timer.Stop() cleanly.
func RecvWithTimeout[T any](ctx context.Context, ch <-chan T, timeout time.Duration) (T, bool) {
	timer := time.NewTimer(timeout)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		var zero T
		return zero, false
	case <-timer.C:
		var zero T
		return zero, false
	case v, ok := <-ch:
		return v, ok
	}
}
