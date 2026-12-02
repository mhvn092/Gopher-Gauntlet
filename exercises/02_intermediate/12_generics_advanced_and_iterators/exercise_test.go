package generics_advanced_and_iterators

import (
	"slices"
	"testing"
)

func TestRingBufferWrapAround(t *testing.T) {
	rb := NewRingBuffer[int](3)
	rb.Push(1)
	rb.Push(2)
	rb.Push(3)
	if rb.Push(4) {
		t.Fatalf("Push on full buffer must return false")
	}
	if v, ok := rb.Pop(); !ok || v != 1 {
		t.Fatalf("Pop1 = (%d, %v)", v, ok)
	}
	if !rb.Push(4) {
		t.Fatalf("Push after Pop should succeed")
	}
	var got []int
	for rb.Len() > 0 {
		v, _ := rb.Pop()
		got = append(got, v)
	}
	if !slices.Equal(got, []int{2, 3, 4}) {
		t.Fatalf("got %v, want [2 3 4]", got)
	}
}

func TestOrderedMapAndIterPullZip(t *testing.T) {
	om := NewOrderedMap[string, int]()
	om.Set("z", 1)
	om.Set("a", 2)
	om.Set("m", 3)
	om.Set("a", 20) // update shouldn't duplicate key

	var keys []string
	var vals []int
	for k, v := range om.All() {
		keys = append(keys, k)
		vals = append(vals, v)
	}
	if !slices.Equal(keys, []string{"z", "a", "m"}) || !slices.Equal(vals, []int{1, 20, 3}) {
		t.Fatalf("OrderedMap order wrong: keys=%v vals=%v", keys, vals)
	}

	evens := FilterSeq(slices.Values([]int{1, 2, 3, 4, 5, 6}), func(n int) bool { return n%2 == 0 })
	words := slices.Values([]string{"two", "four"})
	var zipped []string
	for _, s := range ZipSeq(evens, words) {
		zipped = append(zipped, s)
	}
	if !slices.Equal(zipped, []string{"two", "four"}) {
		t.Fatalf("ZipSeq = %v", zipped)
	}
}
