package scheduler_dag_runner

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestRunDAGCycleDetection(t *testing.T) {
	err := RunDAG(context.Background(), []Task{
		{ID: "A", Deps: []string{"B"}, Run: func(context.Context) error { return nil }},
		{ID: "B", Deps: []string{"A"}, Run: func(context.Context) error { return nil }},
	}, 2)
	if !errors.Is(err, ErrCycleDetected) {
		t.Fatalf("expected ErrCycleDetected, got %v", err)
	}
}

func TestRunDAGDynamicSchedulingAndMaxConcurrency(t *testing.T) {
	// Graph:
	//   fast (5ms) -> afterFast (5ms)
	//   slow (80ms)
	// afterFast MUST start & finish long before slow finishes (proving no level-barrier!).
	var mu sync.Mutex
	var order []string
	var active atomic.Int32
	var maxActive atomic.Int32

	record := func(id string) {
		mu.Lock()
		order = append(order, id)
		mu.Unlock()
	}

	err := RunDAG(context.Background(), []Task{
		{
			ID: "fast",
			Run: func(context.Context) error {
				c := active.Add(1)
				for {
					p := maxActive.Load()
					if c <= p || maxActive.CompareAndSwap(p, c) {
						break
					}
				}
				time.Sleep(5 * time.Millisecond)
				record("fast")
				active.Add(-1)
				return nil
			},
		},
		{
			ID:   "afterFast",
			Deps: []string{"fast"},
			Run: func(context.Context) error {
				active.Add(1)
				time.Sleep(5 * time.Millisecond)
				record("afterFast")
				active.Add(-1)
				return nil
			},
		},
		{
			ID: "slow",
			Run: func(context.Context) error {
				active.Add(1)
				time.Sleep(80 * time.Millisecond)
				record("slow")
				active.Add(-1)
				return nil
			},
		},
	}, 2)
	if err != nil {
		t.Fatalf("RunDAG error: %v", err)
	}
	if maxActive.Load() > 2 {
		t.Fatalf("maxActive = %d > 2", maxActive.Load())
	}
	if len(order) != 3 || order[0] != "fast" || order[1] != "afterFast" || order[2] != "slow" {
		t.Fatalf("expected dynamic order [fast afterFast slow], got %v", order)
	}
}

func TestRunDAGFailFastCancelsPeers(t *testing.T) {
	boom := errors.New("boom")
	canceled := make(chan struct{})

	err := RunDAG(context.Background(), []Task{
		{
			ID: "fail",
			Run: func(context.Context) error {
				time.Sleep(15 * time.Millisecond)
				return boom
			},
		},
		{
			ID: "victim",
			Run: func(ctx context.Context) error {
				<-ctx.Done()
				close(canceled)
				return ctx.Err()
			},
		},
	}, 2)
	if !errors.Is(err, boom) {
		t.Fatalf("expected boom, got %v", err)
	}
	select {
	case <-canceled:
	default:
		t.Fatalf("expected peer task to have been cancelled")
	}
}
