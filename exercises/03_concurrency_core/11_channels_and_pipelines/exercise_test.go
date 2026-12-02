package channels_and_pipelines

import (
	"context"
	"errors"
	"runtime"
	"testing"
	"time"
)

func TestSumPipeline(t *testing.T) {
	// Evens in 1..6: 2, 4, 6 -> squares: 4 + 16 + 36 = 56
	got, err := SumPipeline(context.Background(), 6)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != 56 {
		t.Fatalf("SumPipeline(6) = %d, want 56", got)
	}
}

func TestPipelineEarlyCancelNoGoroutineLeak(t *testing.T) {
	runtime.GC()
	base := runtime.NumGoroutine()

	ctx, cancel := context.WithCancel(context.Background())
	c1 := Generate(ctx, 1, 1_000_000)
	c2 := Filter(ctx, c1, func(x int) bool { return x%2 == 0 })
	c3 := Map(ctx, c2, func(x int) int { return x * 10 })

	v := <-c3
	if v != 20 {
		t.Fatalf("first value = %d, want 20", v)
	}
	cancel()

	// Wait briefly for all pipeline goroutines to unwind.
	deadline := time.Now().Add(500 * time.Millisecond)
	for time.Now().Before(deadline) {
		if runtime.NumGoroutine() <= base {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if got := runtime.NumGoroutine(); got > base {
		t.Fatalf("goroutine leak after cancel: baseline=%d current=%d", base, got)
	}

	if _, err := SumPipeline(ctx, 100); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
