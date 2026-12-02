package slices_and_internals

import (
	"slices"
	"testing"
)

func TestSafeHeadAndInsertAt(t *testing.T) {
	parent := []int{1, 2, 3, 4}
	head := SafeHead(parent, 2)
	head = append(head, 99)
	if !slices.Equal(parent, []int{1, 2, 3, 4}) {
		t.Fatalf("parent corrupted: %v", parent)
	}
	if !slices.Equal(head, []int{1, 2, 99}) {
		t.Fatalf("head = %v", head)
	}

	backing := make([]int, 2, 8)
	copy(backing, []int{10, 30})
	got := InsertAt(backing, 1, 20)
	if !slices.Equal(got, []int{10, 20, 30}) || !slices.Equal(backing, []int{10, 30}) {
		t.Fatalf("InsertAt got %v, backing=%v", got, backing)
	}
	if InsertAt(backing, -1, 0) != nil || InsertAt(backing, 3, 0) != nil {
		t.Fatalf("expected nil on out of bounds")
	}
}

func TestSortAndCompactAndTopScores(t *testing.T) {
	in := []int{3, 1, 2, 3, 2, 1}
	got := SortAndCompact(in)
	if !slices.Equal(got, []int{1, 2, 3}) || !slices.Equal(in, []int{3, 1, 2, 3, 2, 1}) {
		t.Fatalf("SortAndCompact got %v, in=%v", got, in)
	}

	scores := []Score{{"bob", 10}, {"ada", 20}, {"amy", 20}}
	sorted := TopScores(scores)
	if sorted[0].Name != "ada" || sorted[1].Name != "amy" || sorted[2].Name != "bob" {
		t.Fatalf("TopScores = %+v", sorted)
	}
	if scores[0].Name != "bob" {
		t.Fatalf("input scores mutated")
	}
}
