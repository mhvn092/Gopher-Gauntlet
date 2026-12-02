// Package select_timeouts_and_nil_channels covers select multiplexing, timers,
// and disabling select cases dynamically by setting closed channels to `nil`.
package select_timeouts_and_nil_channels

import (
	"context"
	"time"
)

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
