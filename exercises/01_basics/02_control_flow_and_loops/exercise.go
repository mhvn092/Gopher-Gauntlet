// Package control_flow_and_loops refreshes Go's if-init statements, switch,
// and Go 1.22+ for-range loops.
//
// Syntax refresher:
//   - `if v, err := f(); err != nil { ... }` scopes `v` and `err` to the if/else chain.
//   - `switch` has NO implicit fallthrough (no `break` needed!). Use `switch { ... }` for conditions.
//   - Go 1.22+: `for i := range n { ... }` loops i from 0 to n-1, and loop variables are per-iteration!
package control_flow_and_loops

import "strconv"

// ClassifyNumber returns:
//   - "negative" if n < 0
//   - "zero" if n == 0
//   - "small" if 1 <= n <= 10
//   - "medium" if 11 <= n <= 100
//   - "large" if n > 100
//
// Practice using an expressionless `switch`.
func ClassifyNumber(n int) string {
	switch {
	case n < 0:
		return "negative"
	case n == 0:
		return "zero"
	case n <= 10:
		return "small"
	case n <= 100:
		return "medium"
	default:
		return "large"
	}
}

// FizzBuzz returns a slice of length n for numbers 1..n:
// "FizzBuzz" for multiples of 15, "Fizz" for 3, "Buzz" for 5, else strconv.Itoa(k).
// Return an empty slice (not nil, or len 0) if n <= 0.
func FizzBuzz(n int) []string {
	if n <= 0 {
		return []string{}
	}
	out := make([]string, 0, n)
	for i := range n {
		k := i + 1
		switch {
		case k%15 == 0:
			out = append(out, "FizzBuzz")
		case k%3 == 0:
			out = append(out, "Fizz")
		case k%5 == 0:
			out = append(out, "Buzz")
		default:
			out = append(out, strconv.Itoa(k))
		}
	}
	return out
}

// ParsePositiveInt parses s with strconv.Atoi using an `if` with an init statement.
// Returns (value, true) iff s parses cleanly AND value > 0; otherwise (0, false).
func ParsePositiveInt(s string) (int, bool) {
	if v, err := strconv.Atoi(s); err == nil && v > 0 {
		return v, true
	}
	return 0, false
}

// MakeClosures returns n functions where the i-th function (0-indexed) returns i.
// In Go 1.22+, `for i := range n` gives each iteration its own `i`.
func MakeClosures(n int) []func() int {
	if n <= 0 {
		return nil
	}
	fns := make([]func() int, n)
	for i := range n {
		fns[i] = func() int { return i }
	}
	return fns
}
