// Package channels_and_pipelines covers directional channels, sender-closes discipline,
// and leak-free cancellation in multi-stage pipelines.
package channels_and_pipelines

import "context"

// Generate emits start..end inclusive and closes the channel on completion or ctx cancellation.
func Generate(ctx context.Context, start, end int) <-chan int {
	out := make(chan int)
	// TODO: launch producer goroutine respecting ctx.Done() and closing out
	close(out)
	return out
}

// Filter forwards values matching keep(v), respecting ctx.Done() and closing out.
func Filter(ctx context.Context, in <-chan int, keep func(int) bool) <-chan int {
	out := make(chan int)
	// TODO: launch filter goroutine respecting ctx.Done() and closing out
	close(out)
	return out
}

// Map transforms values using fn, respecting ctx.Done() and closing out.
func Map(ctx context.Context, in <-chan int, fn func(int) int) <-chan int {
	out := make(chan int)
	// TODO: launch map goroutine respecting ctx.Done() and closing out
	close(out)
	return out
}

// SumPipeline wires Generate(1, n) -> Filter(even) -> Map(square) and sums results.
func SumPipeline(ctx context.Context, n int) (int, error) {
	// TODO: wire stages and consume until closed or ctx.Done()
	return 0, nil
}
