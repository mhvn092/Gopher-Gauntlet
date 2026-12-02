// Package slice_aliasing_and_memory_leaks targets Go slice traps:
//  1. Sub-slicing shares capacity -> `append` corrupts the parent slice.
//  2. Returning a sub-slice of a giant buffer pins the entire buffer in memory.
//  3. Deleting from `[]*T` without zeroing the vacated slot leaks `*T`.
package slice_aliasing_and_memory_leaks

// CopyTailWindow returns the last `n` bytes of `hugeBuf` without retaining
// `hugeBuf`'s backing array in memory (must allow GC of `hugeBuf`).
// Return nil if n <= 0 or len(hugeBuf) == 0.
func CopyTailWindow(hugeBuf []byte, n int) []byte {
	// TODO: allocate a fresh []byte of size min(n, len(hugeBuf)) and copy tail into it
	return nil
}

// SplitAndAppend returns `src[:idx]` with `extra` appended WITHOUT mutating `src[idx:]`!
func SplitAndAppend(src []int, idx, extra int) []int {
	// TODO: clamp idx and use full slice expression `src[:idx:idx]` before append
	return nil
}

// RemovePtrAt removes element `idx` from `ptrs` AND zeroes the vacated trailing
// slot in the backing array so the removed `*T` can be garbage-collected.
func RemovePtrAt[T any](ptrs []*T, idx int) []*T {
	// TODO: remove idx and zero vacated slot (or use slices.Delete)
	return ptrs
}
