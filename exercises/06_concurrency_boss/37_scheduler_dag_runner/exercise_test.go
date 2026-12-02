package scheduler_dag_runner

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestRunDAGDynamicAndFailFast(t *testing.T) {
	err := RunDAG(context.Background(), []Task{
		{ID: "A", Deps: []string{"B"}, Run: func(context.Context) error { return nil }},
		{ID: "B", Deps: []string{"A"}, Run: func(context.Context) error { return nil }},
	}, 2)
	if !errors.Is(err, ErrCycleDetected) {
		t.Fatalf("expected ErrCycleDetected, got %v", err)
	}

	var mu sync.Mutex
	var order []string
	var active, maxActive atomic.Int32
	rec := func(s string) { mu.Lock(); order = append(order, s); mu.Unlock() }

	err = RunDAG(context.Background(), []Task{
		{ID: "fast", Run: func(context.Context) error {
			c := active.Add(1)
			for {
				p := maxActive.Load()
				if c <= p || maxActive.CompareAndSwap(p, c) {
					break
				}
			}
			time.Sleep(5 * time.Millisecond)
			rec("fast")
			active.Add(-1)
			return nil
		}},
		{ID: "afterFast", Deps: []string{"fast"}, Run: func(context.Context) error {
			active.Add(1)
			time.Sleep(5 * time.Millisecond)
			rec("afterFast")
			active.Add(-1)
			return nil
		}},
		{ID: "slow", Run: func(context.Context) error {
			active.Add(1)
			time.Sleep(70 * time.Millisecond)
			rec("slow")
			active.Add(-1)
			return nil
		}},
	}, 2)
	if err != nil || maxActive.Load() > 2 || len(order) != 3 || order[0] != "fast" || order[1] != "afterFast" || order[2] != "slow" {
		t.Fatalf("err=%v max=%d order=%v", err, maxActive.Load(), order)
	}

	boom := errors.New("boom")
	canceled := make(chan struct{})
	err = RunDAG(context.Background(), []Task{
		{ID: "fail", Run: func(context.Context) error { time.Sleep(15 * time.Millisecond); return boom }},
		{ID: "victim", Run: func(ctx context.Context) error { <-ctx.Done(); close(canceled); return ctx.Err() }},
	}, 2)
	if !errors.Is(err, boom) {
		t.Fatalf("expected boom, got %v", err)
	}
	select {
	case <-canceled:
	default:
		t.Fatalf("peer not cancelled")
	}
}
