package slices_and_arrays

import (
	"slices"
	"testing"
)

func TestTryMutateArray(t *testing.T) {
	orig := [3]int{10, 20, 30}
	out := TryMutateArray(orig)
	if orig != [3]int{10, 20, 30} {
		t.Fatalf("caller array changed: %v", orig)
	}
	if out != [3]int{11, 20, 30} {
		t.Fatalf("TryMutateArray(%v) = %v, want [11 20 30]", orig, out)
	}
}

func TestSafeHeadDoesNotCorruptParentOnAppend(t *testing.T) {
	parent := []int{1, 2, 3, 4, 5}
	head := SafeHead(parent, 2)
	if !slices.Equal(head, []int{1, 2}) {
		t.Fatalf("SafeHead = %v, want [1 2]", head)
	}
	head = append(head, 999)
	if !slices.Equal(head, []int{1, 2, 999}) {
		t.Fatalf("appended head = %v, want [1 2 999]", head)
	}
	if !slices.Equal(parent, []int{1, 2, 3, 4, 5}) {
		t.Fatalf("parent slice was silently corrupted by append: %v", parent)
	}
}

func TestDedupSorted(t *testing.T) {
	in := []int{1, 1, 2, 3, 3, 3, 4, 5, 5}
	snap := slices.Clone(in)
	got := DedupSorted(in)
	if !slices.Equal(got, []int{1, 2, 3, 4, 5}) {
		t.Fatalf("DedupSorted = %v, want [1 2 3 4 5]", got)
	}
	if !slices.Equal(in, snap) {
		t.Fatalf("input slice mutated: %v", in)
	}
}

func TestInsertAt(t *testing.T) {
	backing := make([]int, 3, 10)
	copy(backing, []int{10, 20, 30})
	got := InsertAt(backing, 1, 99)
	if !slices.Equal(got, []int{10, 99, 20, 30}) {
		t.Fatalf("InsertAt = %v, want [10 99 20 30]", got)
	}
	if !slices.Equal(backing, []int{10, 20, 30}) {
		t.Fatalf("original slice mutated: %v", backing)
	}
	if InsertAt(backing, -1, 1) != nil || InsertAt(backing, 4, 1) != nil {
		t.Fatalf("out-of-bounds InsertAt should return nil")
	}
}
