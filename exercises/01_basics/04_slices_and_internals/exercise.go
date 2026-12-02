// Package slices_and_internals refreshes slice headers, capacity, full slice
// expressions `s[a:b:c]`, and the Go standard `slices` package.
package slices_and_internals

import (
	"cmp"
	"slices"
)

type Score struct {
	Name  string
	Value int
}

// SafeHead returns the first n elements with cap clamped to n (`s[:n:n]`).
// Return nil if s == nil or n <= 0.
func SafeHead(s []int, n int) []int {
	if s == nil || n <= 0 {
		return nil
	}
	if n > len(s) {
		n = len(s)
	}
	return s[:n:n]
}

// SortAndCompactSorted clones `s`, sorts it ascending, and removes adjacent duplicates
// using `slices.Clone`, `slices.Sort`, and `slices.Compact` without mutating `s`.
func SortAndCompact(s []int) []int {
	if len(s) == 0 {
		return nil
	}
	c := slices.Clone(s)
	slices.Sort(c)
	return slices.Compact(c)
}

// TopScores returns a NEW sorted slice ordered by Value descending, then Name ascending,
// without mutating the input `scores` slice.
func TopScores(scores []Score) []Score {
	out := slices.Clone(scores)
	slices.SortFunc(out, func(a, b Score) int {
		if c := cmp.Compare(b.Value, a.Value); c != 0 {
			return c
		}
		return cmp.Compare(a.Name, b.Name)
	})
	return out
}

// InsertAt returns a NEW slice with val inserted at idx (0 <= idx <= len(s)),
// without mutating `s` even if `s` has spare capacity. Return nil on out-of-bounds idx.
func InsertAt(s []int, idx, val int) []int {
	if idx < 0 || idx > len(s) {
		return nil
	}
	return slices.Insert(slices.Clone(s), idx, val)
}
