package worker_pool_with_backpressure

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestPoolBackpressureAndDrain(t *testing.T) {
	pool, err := NewPool(2, 2)
	if err != nil {
		t.Fatalf("NewPool error: %v", err)
	}

	gate := make(chan struct{})
	var ran atomic.Int32

	// Occupy both workers + both queue slots (4 total).
	for range 4 {
		if err := pool.Submit(context.Background(), func() {
			<-gate
			ran.Add(1)
		}); err != nil {
			t.Fatalf("Submit failed: %v", err)
		}
	}

	// 5th submit must block and respect context timeout (backpressure!).
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if err := pool.Submit(ctx, func() {}); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected DeadlineExceeded under backpressure, got %v", err)
	}

	// Release gate and gracefully drain via Shutdown.
	close(gate)
	if err := pool.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown error: %v", err)
	}
	if ran.Load() != 4 {
		t.Fatalf("ran %d tasks, want 4", ran.Load())
	}
	if err := pool.Submit(context.Background(), func() {}); !errors.Is(err, ErrClosed) {
		t.Fatalf("expected ErrClosed after Shutdown, got %v", err)
	}
}

func TestPoolSubmitShutdownRaceHammer(t *testing.T) {
	for range 15 {
		pool, _ := NewPool(4, 4)
		var wg sync.WaitGroup
		for range 12 {
			wg.Go(func() {
				for range 30 {
					_ = pool.Submit(context.Background(), func() {
						time.Sleep(time.Microsecond * 50)
					})
				}
			})
		}
		time.Sleep(time.Millisecond)
		if err := pool.Shutdown(context.Background()); err != nil {
			t.Fatalf("Shutdown failed: %v", err)
		}
		wg.Wait()
	}
}
