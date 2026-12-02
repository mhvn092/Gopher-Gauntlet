// Package control_flow_and_loops refreshes if-init, expressionless switch,
// labeled breaks, and Go 1.22+ `for i := range n`.
package control_flow_and_loops

import "strconv"

// ClassifyNumber classifies n into "negative", "zero", "small" (1..10),
// "medium" (11..100), or "large" (>100) using an expressionless switch.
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

// FizzBuzz returns 1..n FizzBuzz strings (empty slice for n <= 0).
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

// FindFirstCoords searches a 2D grid for `target` and returns (row, col, true)
// using a labeled loop break (`break outer`), or (-1, -1, false) if missing.
func FindFirstCoords(grid [][]int, target int) (int, int, bool) {
	foundR, foundC := -1, -1
	found := false
outer:
	for r, row := range grid {
		for c, v := range row {
			if v == target {
				foundR, foundC, found = r, c, true
				break outer
			}
		}
	}
	return foundR, foundC, found
}

// MakeClosures returns n functions where index i returns i.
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
