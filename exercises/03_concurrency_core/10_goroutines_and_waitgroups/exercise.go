// Package goroutines_and_waitgroups covers launching goroutines safely,
// sync.WaitGroup (including Go 1.25's WaitGroup.Go), and race-free fan-out.
//
// Rules of thumb:
//   - Never share unsynchronized `append(out, ...)` across goroutines!
//   - Pre-allocate `out := make([]R, len(items))` and assign `out[i] = ...` (disjoint slots = race-free!).
//   - Or bound concurrency with a semaphore channel while still writing to disjoint slots.
package goroutines_and_waitgroups

import "sync"

// ParallelMap applies fn to every item concurrently and returns results in the
// EXACT same order as items, using at most `maxWorkers` concurrent goroutines
// (if maxWorkers <= 0, run unbounded / 1 goroutine per item).
func ParallelMap[T any, R any](items []T, maxWorkers int, fn func(T) R) []R {
	if len(items) == 0 {
		return nil
	}
	out := make([]R, len(items))
	var sem chan struct{}
	if maxWorkers > 0 {
		sem = make(chan struct{}, maxWorkers)
	}

	var wg sync.WaitGroup
	for i, item := range items {
		if sem != nil {
			sem <- struct{}{}
		}
		wg.Go(func() {
			if sem != nil {
				defer func() { <-sem }()
			}
			out[i] = fn(item)
		})
	}
	wg.Wait()
	return out
}
