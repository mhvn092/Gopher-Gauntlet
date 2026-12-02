package worker_pool_with_backpressure

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestPoolBackpressureAndRaceHammer(t *testing.T) {
	pool, err := NewPool(2, 2)
	if err != nil {
		t.Fatalf("NewPool: %v", err)
	}
	gate := make(chan struct{})
	var ran atomic.Int32
	for range 4 {
		if err := pool.Submit(context.Background(), func() { <-gate; ran.Add(1) }); err != nil {
			t.Fatalf("Submit: %v", err)
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if err := pool.Submit(ctx, func() {}); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected DeadlineExceeded, got %v", err)
	}
	close(gate)
	if err := pool.Shutdown(context.Background()); err != nil || ran.Load() != 4 {
		t.Fatalf("Shutdown err=%v ran=%d", err, ran.Load())
	}
	if err := pool.Submit(context.Background(), func() {}); !errors.Is(err, ErrClosed) {
		t.Fatalf("expected ErrClosed, got %v", err)
	}

	for range 10 {
		p, _ := NewPool(4, 4)
		var wg sync.WaitGroup
		for range 10 {
			wg.Go(func() {
				for range 25 {
					_ = p.Submit(context.Background(), func() { time.Sleep(30 * time.Microsecond) })
				}
			})
		}
		time.Sleep(time.Millisecond)
		_ = p.Shutdown(context.Background())
		wg.Wait()
	}
}
