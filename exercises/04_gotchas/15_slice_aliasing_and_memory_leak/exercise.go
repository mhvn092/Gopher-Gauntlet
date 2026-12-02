// Package slice_aliasing_and_memory_leak targets two notorious Go slice traps:
//  1. Sub-slicing shares capacity -> `append` silently overwrites the parent slice.
//  2. Returning a tiny sub-slice of a giant buffer pins the entire giant array in RAM;
//     similarly, deleting a pointer from `[]*T` without zeroing the vacated slot leaks `*T`!
package slice_aliasing_and_memory_leak

import "slices"

// CopyTailWindow extracts the last `n` bytes from `hugeBuf` without retaining
// `hugeBuf`'s backing array in memory. Return nil if n <= 0 or len(hugeBuf) == 0.
func CopyTailWindow(hugeBuf []byte, n int) []byte {
	if n <= 0 || len(hugeBuf) == 0 {
		return nil
	}
	if n > len(hugeBuf) {
		n = len(hugeBuf)
	}
	start := len(hugeBuf) - n
	out := make([]byte, n)
	copy(out, hugeBuf[start:])
	return out
}

// SplitAndAppend splits `src` at `idx`, returns a slice `prefix` with `extra` appended,
// WITHOUT mutating `src` at index `idx` or beyond!
func SplitAndAppend(src []int, idx int, extra int) []int {
	if idx < 0 {
		idx = 0
	}
	if idx > len(src) {
		idx = len(src)
	}
	prefix := src[:idx:idx]
	return append(prefix, extra)
}

// RemovePtrAt removes element at `idx` from `ptrs` and MUST zero out the vacated
// trailing pointer slot in the underlying array so the removed object can be GC'd!
func RemovePtrAt[T any](ptrs []*T, idx int) []*T {
	if idx < 0 || idx >= len(ptrs) {
		return ptrs
	}
	return slices.Delete(ptrs, idx, idx+1)
}
