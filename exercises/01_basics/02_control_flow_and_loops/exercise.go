// Package control_flow_and_loops refreshes if-init, expressionless switch,
// labeled breaks, and Go 1.22+ `for i := range n`.
package control_flow_and_loops

// ClassifyNumber classifies n into "negative", "zero", "small" (1..10),
// "medium" (11..100), or "large" (>100) using an expressionless switch.
func ClassifyNumber(n int) string {
	// TODO: implement using `switch { ... }`
	return ""
}

// FizzBuzz returns 1..n FizzBuzz strings (empty slice for n <= 0).
func FizzBuzz(n int) []string {
	// TODO: iterate `for i := range n` and return Fizz/Buzz/FizzBuzz/strconv.Itoa(i+1)
	return nil
}

// FindFirstCoords searches a 2D grid for `target` and returns (row, col, true)
// using a labeled loop break (`break outer`), or (-1, -1, false) if missing.
func FindFirstCoords(grid [][]int, target int) (int, int, bool) {
	// TODO: search grid with a labeled outer loop
	return -1, -1, false
}

// MakeClosures returns n functions where index i returns i.
func MakeClosures(n int) []func() int {
	// TODO: create n closures using Go 1.22+ per-iteration loop variable scoping
	return nil
}
