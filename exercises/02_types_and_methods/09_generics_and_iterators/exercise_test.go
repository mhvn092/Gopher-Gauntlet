package generics_and_iterators

import (
	"slices"
	"testing"
)

type UserID int64

func TestSumSignedWithDefinedType(t *testing.T) {
	ids := []UserID{10, 20, 30}
	if got := SumSigned(ids); got != 60 {
		t.Fatalf("SumSigned(UserIDs) = %d, want 60", got)
	}
	if got := SumSigned([]int{-1, 5, 6}); got != 10 {
		t.Fatalf("SumSigned(ints) = %d, want 10", got)
	}
}

func TestGroupBy(t *testing.T) {
	words := []string{"ant", "apple", "bear", "bat", "cat"}
	grouped := GroupBy(words, func(s string) byte { return s[0] })
	if !slices.Equal(grouped['a'], []string{"ant", "apple"}) ||
		!slices.Equal(grouped['b'], []string{"bear", "bat"}) ||
		!slices.Equal(grouped['c'], []string{"cat"}) {
		t.Fatalf("unexpected GroupBy result: %v", grouped)
	}
}

func TestFilterSeqLazyAndEarlyBreak(t *testing.T) {
	evaluated := 0
	all := func(yield func(int) bool) {
		for i := 1; i <= 100; i++ {
			evaluated++
			if !yield(i) {
				return
			}
		}
	}

	evens := FilterSeq(all, func(n int) bool { return n%2 == 0 })
	var got []int
	for v := range evens {
		got = append(got, v)
		if len(got) == 3 {
			break
		}
	}
	if !slices.Equal(got, []int{2, 4, 6}) {
		t.Fatalf("got %v, want [2 4 6]", got)
	}
	if evaluated != 6 {
		t.Fatalf("expected lazy early-stop at 6 source items, evaluated %d", evaluated)
	}
}

func TestChunkSeq(t *testing.T) {
	var indices []int
	var chunks [][]int
	for idx, ch := range ChunkSeq([]int{1, 2, 3, 4, 5}, 2) {
		indices = append(indices, idx)
		chunks = append(chunks, ch)
	}
	if !slices.Equal(indices, []int{0, 1, 2}) {
		t.Fatalf("indices = %v, want [0 1 2]", indices)
	}
	if len(chunks) != 3 || !slices.Equal(chunks[0], []int{1, 2}) || !slices.Equal(chunks[2], []int{5}) {
		t.Fatalf("unexpected chunks: %v", chunks)
	}
	for range ChunkSeq([]int{1, 2, 3}, 0) {
		t.Fatalf("size 0 should yield nothing")
	}
}
