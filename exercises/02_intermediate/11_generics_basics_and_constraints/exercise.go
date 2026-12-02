// Package generics_basics_and_constraints covers generic functions, `~T` constraints,
// `cmp.Ordered`, and generic data structures (`Stack[T]`, `Set[T]`, `Result[T]`).
package generics_basics_and_constraints

import "cmp"

type SignedInt interface {
	~int | ~int32 | ~int64
}

// SumSigned sums elements of any SignedInt type (including defined types like `type ID int64`).
func SumSigned[T SignedInt](xs []T) T {
	var total T
	for _, x := range xs {
		total += x
	}
	return total
}

// Clamp returns v clamped into [lo, hi] for any cmp.Ordered type.
func Clamp[T cmp.Ordered](v, lo, hi T) T {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// Stack is a LIFO generic stack. Pop must zero the vacated slot so pointers can be GC'd.
type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(v T) {
	s.items = append(s.items, v)
}

func (s *Stack[T]) Pop() (T, bool) {
	if len(s.items) == 0 {
		var zero T
		return zero, false
	}
	idx := len(s.items) - 1
	v := s.items[idx]
	var zero T
	s.items[idx] = zero
	s.items = s.items[:idx]
	return v, true
}

func (s *Stack[T]) Len() int { return len(s.items) }

// Set is a generic mathematical set backed by map[T]struct{}.
type Set[T comparable] struct {
	m map[T]struct{}
}

func NewSet[T comparable](vals ...T) *Set[T] {
	s := &Set[T]{m: make(map[T]struct{}, len(vals))}
	for _, v := range vals {
		s.m[v] = struct{}{}
	}
	return s
}

func (s *Set[T]) Add(v T) {
	if s.m == nil {
		s.m = make(map[T]struct{})
	}
	s.m[v] = struct{}{}
}

func (s *Set[T]) Has(v T) bool {
	_, ok := s.m[v]
	return ok
}

func (s *Set[T]) Union(other *Set[T]) *Set[T] {
	out := NewSet[T]()
	for k := range s.m {
		out.Add(k)
	}
	if other != nil {
		for k := range other.m {
			out.Add(k)
		}
	}
	return out
}

func (s *Set[T]) Len() int { return len(s.m) }
