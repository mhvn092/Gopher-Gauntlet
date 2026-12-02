// Package functions_closures_defer refreshes variadic functions, stateful
// closures, LIFO defer ordering, and defer modifying named return values.
//
// Syntax refresher:
//   - `func Sum(nums ...int)` receives `nums` as `[]int`; pass a slice via `Sum(xs...)`.
//   - `defer` runs in LIFO (last-in, first-out) order when the enclosing function returns.
//   - `defer` arguments are evaluated when `defer` is executed, NOT when the function exits.
//   - A deferred closure CAN read and modify named return values `(res int, err error)`.
package functions_closures_defer

import "fmt"

// SumAll returns the sum of all provided integers (0 if none).
func SumAll(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

// NewAccumulator returns a closure that starts at `initial`, adds its argument
// on each call, and returns the updated running total.
func NewAccumulator(initial int) func(delta int) int {
	total := initial
	return func(delta int) int {
		total += delta
		return total
	}
}

// TraceOrder records lifecycle events into a slice and returns it.
// Using defer, append "enter", then defer appending "exit-1" and "exit-2" in
// that order in code, then append "body".
// Because defers are LIFO, the returned trace must be:
// ["enter", "body", "exit-2", "exit-1"].
func TraceOrder() (trace []string) {
	trace = append(trace, "enter")
	defer func() { trace = append(trace, "exit-1") }()
	defer func() { trace = append(trace, "exit-2") }()
	trace = append(trace, "body")
	return trace
}

// WrapOnError calls fn(). If fn() returns a non-nil error, a deferred function
// wraps the named return error with fmt.Errorf("%s: %w", prefix, err).
// If fn() returns nil, the returned error remains nil.
func WrapOnError(prefix string, fn func() error) (err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("%s: %w", prefix, err)
		}
	}()
	return fn()
}
