// Package generics_basics_and_constraints covers generic functions, `~T` constraints,
// `cmp.Ordered`, and generic data structures (`Stack[T]`, `Set[T]`).
package generics_basics_and_constraints

import "cmp"

type SignedInt interface {
	~int | ~int32 | ~int64
}

// SumSigned sums elements of any SignedInt type (including defined types like `type ID int64`).
func SumSigned[T SignedInt](xs []T) T {
	// TODO: sum elements of xs
	var zero T
	return zero
}

// Clamp returns v clamped into [lo, hi] for any cmp.Ordered type.
func Clamp[T cmp.Ordered](v, lo, hi T) T {
	// TODO: clamp v between lo and hi
	var zero T
	return zero
}

// Stack is a LIFO generic stack. Pop must zero the vacated slot so pointers can be GC'd.
type Stack[T any] struct {
	// TODO: add backing slice
}

func (s *Stack[T]) Push(v T) {
	// TODO: push v onto stack
}

func (s *Stack[T]) Pop() (T, bool) {
	// TODO: pop top element, zero vacated slot, return (v, true) or (zero, false)
	var zero T
	return zero, false
}

func (s *Stack[T]) Len() int {
	// TODO: return item count
	return 0
}

// Set is a generic mathematical set backed by map[T]struct{}.
type Set[T comparable] struct {
	// TODO: add map[T]struct{} field
}

func NewSet[T comparable](vals ...T) *Set[T] {
	// TODO: initialize Set with vals
	return &Set[T]{}
}

func (s *Set[T]) Add(v T) {
	// TODO: add v to set
}

func (s *Set[T]) Has(v T) bool {
	// TODO: check membership
	return false
}

func (s *Set[T]) Union(other *Set[T]) *Set[T] {
	// TODO: return a new Set containing elements of s and other
	return NewSet[T]()
}

func (s *Set[T]) Len() int {
	// TODO: return cardinality
	return 0
}
