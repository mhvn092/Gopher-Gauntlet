// Package slice_aliasing_and_memory_leaks targets Go slice traps:
//  1. Sub-slicing shares capacity -> `append` corrupts the parent slice.
//  2. Returning a sub-slice of a giant buffer pins the entire buffer in memory.
//  3. Deleting from `[]*T` without zeroing the vacated slot leaks `*T`.
package slice_aliasing_and_memory_leaks

import "slices"

func CopyTailWindow(hugeBuf []byte, n int) []byte {
	if n <= 0 || len(hugeBuf) == 0 {
		return nil
	}
	if n > len(hugeBuf) {
		n = len(hugeBuf)
	}
	out := make([]byte, n)
	copy(out, hugeBuf[len(hugeBuf)-n:])
	return out
}

func SplitAndAppend(src []int, idx, extra int) []int {
	if idx < 0 {
		idx = 0
	}
	if idx > len(src) {
		idx = len(src)
	}
	return append(src[:idx:idx], extra)
}

func RemovePtrAt[T any](ptrs []*T, idx int) []*T {
	if idx < 0 || idx >= len(ptrs) {
		return ptrs
	}
	return slices.Delete(ptrs, idx, idx+1)
}
