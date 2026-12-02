// Package generics_and_iterators covers Go generics (`~T` underlying constraints,
// `comparable`, generic helpers) AND Go 1.23+ range-over-func iterators (`iter.Seq`, `iter.Seq2`).
//
// Syntax refresher:
//   - `type Integer interface { ~int | ~int64 | ~uint64 }` accepts defined types like `type ID int64`.
//   - `iter.Seq[V]` is `func(yield func(V) bool)`. Stop yielding immediately if `yield(v)` returns false!
//   - `iter.Seq2[K, V]` yields pairs `(k, v)` for `for k, v := range seq`.
package generics_and_iterators

import "iter"

// SignedInt accepts any type whose underlying type is int, int32, or int64.
type SignedInt interface {
	~int | ~int32 | ~int64
}

// SumSigned sums any slice of SignedInt values (including custom defined types).
func SumSigned[T SignedInt](xs []T) T {
	var total T
	for _, x := range xs {
		total += x
	}
	return total
}

// GroupBy groups items by a comparable key returned by keyFn, preserving relative order.
func GroupBy[T any, K comparable](items []T, keyFn func(T) K) map[K][]T {
	out := make(map[K][]T)
	for _, item := range items {
		k := keyFn(item)
		out[k] = append(out[k], item)
	}
	return out
}

// FilterSeq returns an iter.Seq[T] lazily yielding elements from seq that satisfy pred.
// Must stop immediately if downstream stops (`yield(v)` returns false)!
func FilterSeq[T any](seq iter.Seq[T], pred func(T) bool) iter.Seq[T] {
	return func(yield func(T) bool) {
		for v := range seq {
			if pred(v) {
				if !yield(v) {
					return
				}
			}
		}
	}
}

// ChunkSeq returns an iter.Seq2[int, []T] yielding (chunkIndex, chunkSlice) of size `size`.
// The final chunk may be smaller than `size`. If size <= 0 or len(items) == 0, yield nothing.
// Each yielded chunk should be independent (or safe to inspect) and respect early break!
func ChunkSeq[T any](items []T, size int) iter.Seq2[int, []T] {
	return func(yield func(int, []T) bool) {
		if size <= 0 || len(items) == 0 {
			return
		}
		chunkIdx := 0
		for i := 0; i < len(items); i += size {
			end := min(i+size, len(items))
			if !yield(chunkIdx, items[i:end:end]) {
				return
			}
			chunkIdx++
		}
	}
}
