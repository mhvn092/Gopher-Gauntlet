// Package generics_advanced_and_iterators covers generic RingBuffer[T],
// OrderedMap[K, V], Go 1.23+ push iterators (iter.Seq / iter.Seq2), and pull iterators (iter.Pull).
package generics_advanced_and_iterators

import "iter"

// RingBuffer is a fixed-capacity circular FIFO queue.
// Push returns false if full. Pop returns (zero, false) if empty.
type RingBuffer[T any] struct {
	// TODO: add circular buffer slice, head index, and count
}

func NewRingBuffer[T any](capacity int) *RingBuffer[T] {
	// TODO: allocate circular buffer of given capacity (>= 1)
	return &RingBuffer[T]{}
}

func (r *RingBuffer[T]) Push(v T) bool {
	// TODO: enqueue v if not full
	return false
}

func (r *RingBuffer[T]) Pop() (T, bool) {
	// TODO: dequeue oldest item (zeroing slot) if non-empty
	var zero T
	return zero, false
}

func (r *RingBuffer[T]) Len() int {
	// TODO: return current count
	return 0
}

// OrderedMap preserves insertion order of keys while offering O(1) lookup.
type OrderedMap[K comparable, V any] struct {
	// TODO: add map[K]V and insertion-ordered keys slice
}

func NewOrderedMap[K comparable, V any]() *OrderedMap[K, V] {
	// TODO: initialize OrderedMap
	return &OrderedMap[K, V]{}
}

func (m *OrderedMap[K, V]) Set(k K, v V) {
	// TODO: insert or update value without duplicating existing key in order list
}

func (m *OrderedMap[K, V]) Get(k K) (V, bool) {
	// TODO: look up k
	var zero V
	return zero, false
}

// All yields (key, value) pairs in insertion order via iter.Seq2[K, V].
func (m *OrderedMap[K, V]) All() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		// TODO: iterate keys in insertion order and yield(k, val)
	}
}

// FilterSeq lazily yields elements of seq matching pred, stopping on early break.
func FilterSeq[T any](seq iter.Seq[T], pred func(T) bool) iter.Seq[T] {
	return func(yield func(T) bool) {
		// TODO: filter seq lazily
	}
}

// ZipSeq zips two iter.Seq streams using `iter.Pull`, stopping when EITHER stream ends
// or downstream breaks early! Always defer stop() on both pulled iterators.
func ZipSeq[A, B any](seqA iter.Seq[A], seqB iter.Seq[B]) iter.Seq2[A, B] {
	return func(yield func(A, B) bool) {
		// TODO: pull from seqA and seqB using iter.Pull and yield paired items
	}
}
