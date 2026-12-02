package goroutines_and_waitgroups

import (
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

func TestParallelMapOrderAndConcurrencyBound(t *testing.T) {
	items := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	var active atomic.Int32
	var maxSeen atomic.Int32

	got := ParallelMap(items, 3, func(n int) int {
		cur := active.Add(1)
		for {
			prev := maxSeen.Load()
			if cur <= prev || maxSeen.CompareAndSwap(prev, cur) {
				break
			}
		}
		time.Sleep(10 * time.Millisecond)
		active.Add(-1)
		return n * n
	})

	want := []int{1, 4, 9, 16, 25, 36, 49, 64, 81, 100}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	if maxSeen.Load() > 3 {
		t.Fatalf("max concurrent workers = %d, exceeded bound 3", maxSeen.Load())
	}
	if maxSeen.Load() < 2 {
		t.Fatalf("expected parallel execution, maxSeen = %d", maxSeen.Load())
	}
}

func TestParallelMapEmpty(t *testing.T) {
	if got := ParallelMap([]int(nil), 2, func(n int) int { return n }); len(got) != 0 {
		t.Fatalf("expected empty result, got %v", got)
	}
}
