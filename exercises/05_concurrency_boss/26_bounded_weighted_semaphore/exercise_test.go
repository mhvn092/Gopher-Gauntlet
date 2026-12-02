package bounded_weighted_semaphore

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestWeightedSemaphoreFIFOFairnessAndHeadCancelUnblocksBehind(t *testing.T) {
	sem := NewWeighted(10)
	if err := sem.Acquire(context.Background(), 6); err != nil {
		t.Fatalf("initial Acquire(6) failed: %v", err)
	}
	// 4 free now.

	// Heavy waiter wants 8 (must block at head of FIFO queue).
	heavyCtx, cancelHeavy := context.WithCancel(context.Background())
	heavyErr := make(chan error, 1)
	go func() {
		heavyErr <- sem.Acquire(heavyCtx, 8)
	}()

	time.Sleep(15 * time.Millisecond)

	// Light waiter wants 2. Even though 4 is free, FIFO fairness means light MUST wait behind heavy!
	if sem.TryAcquire(2) {
		t.Fatalf("TryAcquire(2) bypassed queued heavy waiter, violating FIFO fairness!")
	}
	lightDone := make(chan error, 1)
	go func() {
		lightDone <- sem.Acquire(context.Background(), 2)
	}()

	time.Sleep(15 * time.Millisecond)
	select {
	case err := <-lightDone:
		t.Fatalf("light waiter bypassed heavy waiter early: %v", err)
	default:
	}

	// Cancel heavy waiter -> light waiter MUST wake up immediately!
	cancelHeavy()
	if err := <-heavyErr; !errors.Is(err, context.Canceled) {
		t.Fatalf("heavy expected Canceled, got %v", err)
	}

	select {
	case err := <-lightDone:
		if err != nil {
			t.Fatalf("light failed: %v", err)
		}
	case <-time.After(200 * time.Millisecond):
		t.Fatalf("light waiter stayed blocked after head waiter cancelled!")
	}

	sem.Release(6)
	sem.Release(2)
	if !sem.TryAcquire(10) {
		t.Fatalf("expected full capacity 10 restored")
	}
	sem.Release(10)
}

func TestWeightedSemaphoreConcurrentHammer(t *testing.T) {
	const maxW = 10
	sem := NewWeighted(maxW)
	var active atomic.Int64
	var wg sync.WaitGroup

	for g := range 16 {
		wg.Go(func() {
			w := int64((g % 5) + 1)
			for i := range 50 {
				ctx := context.Background()
				if i%7 == 0 {
					var cancel context.CancelFunc
					ctx, cancel = context.WithTimeout(ctx, 2*time.Millisecond)
					err := sem.Acquire(ctx, w)
					cancel()
					if err != nil {
						continue
					}
				} else if err := sem.Acquire(ctx, w); err != nil {
					t.Errorf("Acquire(%d) failed: %v", w, err)
					return
				}
				cur := active.Add(w)
				if cur > maxW {
					t.Errorf("weight invariant violated: active=%d > max=%d", cur, maxW)
				}
				time.Sleep(100 * time.Microsecond)
				active.Add(-w)
				sem.Release(w)
			}
		})
	}
	wg.Wait()

	if !sem.TryAcquire(maxW) {
		t.Fatalf("capacity leaked after hammer test")
	}
	sem.Release(maxW)
}
