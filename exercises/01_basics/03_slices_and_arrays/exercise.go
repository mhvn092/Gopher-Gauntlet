// Package slices_and_arrays refreshes Go arrays (value types) vs slices (headers),
// `make`, `append`, `copy`, and full slice expressions `s[low:high:max]`.
//
// Syntax refresher:
//   - `[3]int` is a fixed-size array: assigning or passing it COPIES all elements.
//   - `[]int` is a 3-word slice header: {pointer, len, cap}.
//   - `s[low:high]` keeps the original capacity! Appending to it overwrites `s[high]`!
//   - `s[low:high:high]` (full slice expression) sets `cap = high - low`, forcing append to allocate.
package slices_and_arrays

import "slices"

// TryMutateArray takes a [3]int by value and increments index 0 inside the function.
// Because Go arrays are value types, the caller's array is unchanged; return the modified copy.
func TryMutateArray(a [3]int) [3]int {
	a[0]++
	return a
}

// SafeHead returns a sub-slice of the first n elements (clamped to len(s)) such that
// appending to the returned slice NEVER mutates elements of `s` beyond n.
// Return nil if s == nil or n <= 0 (empty slice).
func SafeHead(s []int, n int) []int {
	if s == nil || n <= 0 {
		return nil
	}
	if n > len(s) {
		n = len(s)
	}
	return s[:n:n]
}

// DedupSorted removes consecutive duplicate integers from a sorted slice,
// returning a new slice without mutating the input slice.
func DedupSorted(s []int) []int {
	if len(s) == 0 {
		return nil
	}
	out := make([]int, 0, len(s))
	for _, v := range s {
		if len(out) == 0 || out[len(out)-1] != v {
			out = append(out, v)
		}
	}
	return out
}

// InsertAt returns a NEW slice with val inserted at index idx (0 <= idx <= len(s)).
// Must NOT mutate s, even if s has spare capacity!
// If idx < 0 or idx > len(s), return nil.
func InsertAt(s []int, idx int, val int) []int {
	if idx < 0 || idx > len(s) {
		return nil
	}
	cloned := slices.Clone(s)
	return slices.Insert(cloned, idx, val)
}
