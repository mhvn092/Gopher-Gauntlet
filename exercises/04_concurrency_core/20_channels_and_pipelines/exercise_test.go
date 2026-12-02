package channels_and_pipelines

import (
	"context"
	"errors"
	"runtime"
	"testing"
	"time"
)

func TestSumPipelineAndCancelLeak(t *testing.T) {
	got, err := SumPipeline(context.Background(), 6)
	if err != nil || got != 56 {
		t.Fatalf("SumPipeline(6) = (%d, %v), want (56, nil)", got, err)
	}

	runtime.GC()
	base := runtime.NumGoroutine()
	ctx, cancel := context.WithCancel(context.Background())
	ch := Map(ctx, Filter(ctx, Generate(ctx, 1, 1_000_000), func(x int) bool { return x%2 == 0 }), func(x int) int { return x * 10 })
	if v := <-ch; v != 20 {
		t.Fatalf("got %d, want 20", v)
	}
	cancel()

	deadline := time.Now().Add(400 * time.Millisecond)
	for time.Now().Before(deadline) && runtime.NumGoroutine() > base {
		time.Sleep(10 * time.Millisecond)
	}
	if runtime.NumGoroutine() > base {
		t.Fatalf("goroutine leak: base=%d now=%d", base, runtime.NumGoroutine())
	}
	if _, err := SumPipeline(ctx, 10); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected Canceled, got %v", err)
	}
}
