// Package slices_and_internals refreshes slice headers, capacity, full slice
// expressions `s[a:b:c]`, and the Go standard `slices` package.
package slices_and_internals

type Score struct {
	Name  string
	Value int
}

// SafeHead returns the first n elements with cap clamped to n (`s[:n:n]`).
// Return nil if s == nil or n <= 0.
func SafeHead(s []int, n int) []int {
	// TODO: clamp n and return s[:n:n] so appending never overwrites s[n:]
	return nil
}

// SortAndCompact clones `s`, sorts it ascending, and removes adjacent duplicates
// using `slices.Clone`, `slices.Sort`, and `slices.Compact` without mutating `s`.
func SortAndCompact(s []int) []int {
	// TODO: clone, sort, compact
	return nil
}

// TopScores returns a NEW sorted slice ordered by Value descending, then Name ascending,
// without mutating the input `scores` slice.
func TopScores(scores []Score) []Score {
	// TODO: clone and sort using slices.SortFunc + cmp.Compare
	return nil
}

// InsertAt returns a NEW slice with val inserted at idx (0 <= idx <= len(s)),
// without mutating `s` even if `s` has spare capacity. Return nil on out-of-bounds idx.
func InsertAt(s []int, idx, val int) []int {
	// TODO: validate idx, clone s, insert val
	return nil
}
