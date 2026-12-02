// Package functions_closures_defer refreshes variadics, stateful closures,
// higher-order function pipelines, LIFO defer, and defer modifying named returns.
package functions_closures_defer

// SumAll sums variadic ints (0 if empty).
func SumAll(nums ...int) int {
	// TODO: sum all ints
	return -1
}

// NewAccumulator returns a stateful closure starting at initial.
func NewAccumulator(initial int) func(delta int) int {
	// TODO: return closure capturing running total
	return func(int) int { return 0 }
}

// Compose returns a new function computing f(g(x)).
func Compose[A, B, C any](f func(B) C, g func(A) B) func(A) C {
	// TODO: return composed function
	return func(A) C {
		var zero C
		return zero
	}
}

// TraceOrder uses defer (LIFO) to return ["enter", "body", "exit-2", "exit-1"].
func TraceOrder() (trace []string) {
	// TODO: append "enter", defer "exit-1", defer "exit-2", append "body"
	return nil
}

// WrapOnError wraps non-nil errors returned by fn via a deferred closure reading named `err`.
func WrapOnError(prefix string, fn func() error) (err error) {
	// TODO: defer closure that wraps `err` if non-nil, then return fn()
	return nil
}
