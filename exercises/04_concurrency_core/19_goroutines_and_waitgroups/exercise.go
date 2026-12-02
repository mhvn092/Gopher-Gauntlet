// Package goroutines_and_waitgroups covers launching goroutines safely,
// sync.WaitGroup (WaitGroup.Go), bounded concurrency, and disjoint slice writes.
package goroutines_and_waitgroups

import "sync"

// ParallelMap applies fn to every item concurrently using at most `maxWorkers`
// goroutines (unbounded if maxWorkers <= 0) and returns results in the exact input order.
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
