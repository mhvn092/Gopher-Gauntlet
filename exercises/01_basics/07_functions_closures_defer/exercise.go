// Package functions_closures_defer refreshes variadics, stateful closures,
// higher-order function pipelines, LIFO defer, and defer modifying named returns.
package functions_closures_defer

import "fmt"

// SumAll sums variadic ints (0 if empty).
func SumAll(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

// NewAccumulator returns a stateful closure starting at initial.
func NewAccumulator(initial int) func(delta int) int {
	total := initial
	return func(delta int) int {
		total += delta
		return total
	}
}

// Compose returns a new function computing f(g(x)).
func Compose[A, B, C any](f func(B) C, g func(A) B) func(A) C {
	return func(a A) C {
		return f(g(a))
	}
}

// TraceOrder uses defer (LIFO) to return ["enter", "body", "exit-2", "exit-1"].
func TraceOrder() (trace []string) {
	trace = append(trace, "enter")
	defer func() { trace = append(trace, "exit-1") }()
	defer func() { trace = append(trace, "exit-2") }()
	trace = append(trace, "body")
	return trace
}

// WrapOnError wraps non-nil errors returned by fn via a deferred closure reading named `err`.
func WrapOnError(prefix string, fn func() error) (err error) {
	defer func() {
		if err != nil {
			err = fmt.Errorf("%s: %w", prefix, err)
		}
	}()
	return fn()
}
