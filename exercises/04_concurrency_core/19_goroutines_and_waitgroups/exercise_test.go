package goroutines_and_waitgroups

import (
	"slices"
	"sync/atomic"
	"testing"
	"time"
)

func TestParallelMap(t *testing.T) {
	items := []int{1, 2, 3, 4, 5, 6, 7, 8}
	var active, maxSeen atomic.Int32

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
	if !slices.Equal(got, []int{1, 4, 9, 16, 25, 36, 49, 64}) {
		t.Fatalf("got %v", got)
	}
	if maxSeen.Load() > 3 || maxSeen.Load() < 2 {
		t.Fatalf("unexpected concurrency bound maxSeen=%d", maxSeen.Load())
	}
}
