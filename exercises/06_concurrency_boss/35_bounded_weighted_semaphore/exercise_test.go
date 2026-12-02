package bounded_weighted_semaphore

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestWeightedSemaphoreFIFOFairnessAndHammer(t *testing.T) {
	sem := NewWeighted(10)
	_ = sem.Acquire(context.Background(), 6)

	heavyCtx, cancelHeavy := context.WithCancel(context.Background())
	heavyErr := make(chan error, 1)
	go func() { heavyErr <- sem.Acquire(heavyCtx, 8) }()
	time.Sleep(15 * time.Millisecond)

	if sem.TryAcquire(2) {
		t.Fatalf("TryAcquire bypassed queued heavy waiter")
	}
	lightDone := make(chan error, 1)
	go func() { lightDone <- sem.Acquire(context.Background(), 2) }()
	time.Sleep(15 * time.Millisecond)
	select {
	case err := <-lightDone:
		t.Fatalf("light bypassed heavy: %v", err)
	default:
	}

	cancelHeavy()
	if err := <-heavyErr; !errors.Is(err, context.Canceled) {
		t.Fatalf("heavy err=%v", err)
	}
	select {
	case err := <-lightDone:
		if err != nil {
			t.Fatalf("light err=%v", err)
		}
	case <-time.After(200 * time.Millisecond):
		t.Fatalf("light remained blocked after heavy cancelled")
	}
	sem.Release(6)
	sem.Release(2)

	var active atomic.Int64
	var wg sync.WaitGroup
	for g := range 14 {
		wg.Go(func() {
			w := int64((g % 5) + 1)
			for i := range 40 {
				ctx := context.Background()
				if i%6 == 0 {
					var c context.CancelFunc
					ctx, c = context.WithTimeout(ctx, 2*time.Millisecond)
					err := sem.Acquire(ctx, w)
					c()
					if err != nil {
						continue
					}
				} else if err := sem.Acquire(ctx, w); err != nil {
					t.Errorf("Acquire err: %v", err)
					return
				}
				if active.Add(w) > 10 {
					t.Errorf("exceeded capacity")
				}
				time.Sleep(80 * time.Microsecond)
				active.Add(-w)
				sem.Release(w)
			}
		})
	}
	wg.Wait()
	if !sem.TryAcquire(10) {
		t.Fatalf("capacity leaked")
	}
	sem.Release(10)
}
