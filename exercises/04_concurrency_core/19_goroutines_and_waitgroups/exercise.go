// Package goroutines_and_waitgroups covers launching goroutines safely,
// sync.WaitGroup (WaitGroup.Go), bounded concurrency, and disjoint slice writes.
package goroutines_and_waitgroups

// ParallelMap applies fn to every item concurrently using at most `maxWorkers`
// goroutines (unbounded if maxWorkers <= 0) and returns results in the exact input order.
func ParallelMap[T any, R any](items []T, maxWorkers int, fn func(T) R) []R {
	// TODO: pre-allocate output slice, bound with semaphore channel, wait with sync.WaitGroup
	return nil
}
