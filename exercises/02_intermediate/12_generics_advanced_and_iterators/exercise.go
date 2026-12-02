// Package generics_advanced_and_iterators covers generic RingBuffer[T],
// OrderedMap[K, V], Go 1.23+ push iterators (iter.Seq / iter.Seq2), and pull iterators (iter.Pull).
package generics_advanced_and_iterators

import "iter"

// RingBuffer is a fixed-capacity circular FIFO queue.
// Push returns false if full. Pop returns (zero, false) if empty.
type RingBuffer[T any] struct {
	buf   []T
	head  int
	count int
}

func NewRingBuffer[T any](capacity int) *RingBuffer[T] {
	if capacity <= 0 {
		capacity = 1
	}
	return &RingBuffer[T]{buf: make([]T, capacity)}
}

func (r *RingBuffer[T]) Push(v T) bool {
	if r.count == len(r.buf) {
		return false
	}
	tail := (r.head + r.count) % len(r.buf)
	r.buf[tail] = v
	r.count++
	return true
}

func (r *RingBuffer[T]) Pop() (T, bool) {
	if r.count == 0 {
		var zero T
		return zero, false
	}
	v := r.buf[r.head]
	var zero T
	r.buf[r.head] = zero
	r.head = (r.head + 1) % len(r.buf)
	r.count--
	return v, true
}

func (r *RingBuffer[T]) Len() int { return r.count }

// OrderedMap preserves insertion order of keys while offering O(1) lookup.
type OrderedMap[K comparable, V any] struct {
	vals map[K]V
	keys []K
}

func NewOrderedMap[K comparable, V any]() *OrderedMap[K, V] {
	return &OrderedMap[K, V]{vals: make(map[K]V)}
}

func (m *OrderedMap[K, V]) Set(k K, v V) {
	if _, exists := m.vals[k]; !exists {
		m.keys = append(m.keys, k)
	}
	m.vals[k] = v
}

func (m *OrderedMap[K, V]) Get(k K) (V, bool) {
	v, ok := m.vals[k]
	return v, ok
}

// All yields (key, value) pairs in insertion order via iter.Seq2[K, V].
func (m *OrderedMap[K, V]) All() iter.Seq2[K, V] {
	return func(yield func(K, V) bool) {
		for _, k := range m.keys {
			if !yield(k, m.vals[k]) {
				return
			}
		}
	}
}

// FilterSeq lazily yields elements of seq matching pred, stopping on early break.
func FilterSeq[T any](seq iter.Seq[T], pred func(T) bool) iter.Seq[T] {
	return func(yield func(T) bool) {
		for v := range seq {
			if pred(v) && !yield(v) {
				return
			}
		}
	}
}

// ZipSeq zips two iter.Seq streams using `iter.Pull`, stopping when EITHER stream ends
// or downstream breaks early! Always defer stop() on both pulled iterators.
func ZipSeq[A, B any](seqA iter.Seq[A], seqB iter.Seq[B]) iter.Seq2[A, B] {
	return func(yield func(A, B) bool) {
		nextA, stopA := iter.Pull(seqA)
		defer stopA()
		nextB, stopB := iter.Pull(seqB)
		defer stopB()

		for {
			a, okA := nextA()
			if !okA {
				return
			}
			b, okB := nextB()
			if !okB {
				return
			}
			if !yield(a, b) {
				return
			}
		}
	}
}
