package cyclic_barrier

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestCyclicBarrierRoundsAndReset(t *testing.T) {
	const parties = 4
	const rounds = 3
	var trips atomic.Int32
	b, _ := NewBarrier(parties, func() { trips.Add(1) })
	var phase atomic.Int32
	var wg sync.WaitGroup
	for range parties {
		wg.Go(func() {
			for r := range rounds {
				if p := phase.Load(); p != int32(r) {
					t.Errorf("premature phase %d", p)
				}
				idx, err := b.Await(context.Background())
				if err != nil {
					t.Errorf("Await error: %v", err)
					return
				}
				if idx == parties-1 {
					phase.Add(1)
				}
				_, _ = b.Await(context.Background())
			}
		})
	}
	wg.Wait()
	if trips.Load() != rounds*2 {
		t.Fatalf("trips=%d, want %d", trips.Load(), rounds*2)
	}

	b2, _ := NewBarrier(3, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	errs := make(chan error, 2)
	wg.Go(func() { _, err := b2.Await(ctx); errs <- err })
	wg.Go(func() { _, err := b2.Await(context.Background()); errs <- err })
	wg.Wait()
	close(errs)
	for err := range errs {
		if !errors.Is(err, ErrBrokenBarrier) {
			t.Fatalf("expected ErrBrokenBarrier, got %v", err)
		}
	}
	var okCnt atomic.Int32
	for range 3 {
		wg.Go(func() {
			if _, err := b2.Await(context.Background()); err == nil {
				okCnt.Add(1)
			}
		})
	}
	wg.Wait()
	if okCnt.Load() != 3 {
		t.Fatalf("failed to reuse barrier after break")
	}
}
