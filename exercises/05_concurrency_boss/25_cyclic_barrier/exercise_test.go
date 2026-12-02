package cyclic_barrier

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestCyclicBarrierMultipleGenerations(t *testing.T) {
	const parties = 5
	const rounds = 4

	var trips atomic.Int32
	b, err := NewBarrier(parties, func() {
		trips.Add(1)
	})
	if err != nil {
		t.Fatalf("NewBarrier error: %v", err)
	}

	var phase atomic.Int32
	var wg sync.WaitGroup
	for range parties {
		wg.Go(func() {
			for r := range rounds {
				// Before barrier trips, phase must still equal r.
				if p := phase.Load(); p != int32(r) {
					t.Errorf("round %d: saw premature phase %d", r, p)
				}
				idx, err := b.Await(context.Background())
				if err != nil {
					t.Errorf("round %d Await error: %v", r, err)
					return
				}
				if idx == parties-1 {
					phase.Add(1)
				}
				// Synchronize again so phase increment is visible to all before next round assertion.
				if _, err := b.Await(context.Background()); err != nil {
					t.Errorf("round %d sync2 error: %v", r, err)
					return
				}
			}
		})
	}
	wg.Wait()

	if trips.Load() != rounds*2 {
		t.Fatalf("trips = %d, want %d", trips.Load(), rounds*2)
	}
}

func TestCyclicBarrierCancelBreaksAndResets(t *testing.T) {
	b, _ := NewBarrier(3, nil)

	ctxCancel, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	var wg sync.WaitGroup
	errs := make(chan error, 2)
	wg.Go(func() {
		_, err := b.Await(ctxCancel)
		errs <- err
	})
	wg.Go(func() {
		_, err := b.Await(context.Background())
		errs <- err
	})
	wg.Wait()
	close(errs)

	for err := range errs {
		if !errors.Is(err, ErrBrokenBarrier) {
			t.Fatalf("expected ErrBrokenBarrier, got %v", err)
		}
	}

	// Barrier must now be reset and reusable for 3 fresh callers!
	var okCount atomic.Int32
	for range 3 {
		wg.Go(func() {
			if _, err := b.Await(context.Background()); err == nil {
				okCount.Add(1)
			}
		})
	}
	wg.Wait()
	if okCount.Load() != 3 {
		t.Fatalf("barrier failed to reset cleanly: okCount=%d", okCount.Load())
	}
}
