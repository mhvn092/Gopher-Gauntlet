// Package channels_and_pipelines covers directional channels (`chan<-`, `<-chan`),
// sender-closes discipline, and cancellation-safe multi-stage pipelines.
//
// Rules of thumb:
//   - Only the SENDER closes a channel (`defer close(out)` inside the producer goroutine).
//   - Every blocking send AND receive in a pipeline must select on `<-ctx.Done()`
//     so stopping early never leaks upstream goroutines!
package channels_and_pipelines

import "context"

// Generate emits ints from start..end (inclusive) on the returned receive-only channel,
// stopping cleanly if ctx is cancelled. Closes the channel when done.
func Generate(ctx context.Context, start, end int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for i := start; i <= end; i++ {
			select {
			case <-ctx.Done():
				return
			case out <- i:
			}
		}
	}()
	return out
}

// Filter forwards values from `in` for which `keep(v)` is true,
// stopping immediately on `ctx.Done()` or when `in` closes.
func Filter(ctx context.Context, in <-chan int, keep func(int) bool) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for {
			select {
			case <-ctx.Done():
				return
			case v, ok := <-in:
				if !ok {
					return
				}
				if !keep(v) {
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

// Map transforms values from `in` using `fn`, respecting `ctx.Done()`.
func Map(ctx context.Context, in <-chan int, fn func(int) int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for {
			select {
			case <-ctx.Done():
				return
			case v, ok := <-in:
				if !ok {
					return
				}
				select {
				case <-ctx.Done():
					return
				case out <- fn(v):
				}
			}
		}
	}()
	return out
}

// SumPipeline wires Generate(1, n) -> Filter(even) -> Map(square) and returns the sum,
// or ctx.Err() if cancelled before completion.
func SumPipeline(ctx context.Context, n int) (int, error) {
	c1 := Generate(ctx, 1, n)
	c2 := Filter(ctx, c1, func(x int) bool { return x%2 == 0 })
	c3 := Map(ctx, c2, func(x int) int { return x * x })

	sum := 0
	for {
		select {
		case <-ctx.Done():
			return 0, ctx.Err()
		case v, ok := <-c3:
			if !ok {
				return sum, nil
			}
			sum += v
		}
	}
}
