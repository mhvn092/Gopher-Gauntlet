package singleflight

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestSingleflightCoalescePartialCancelPanicForget(t *testing.T) {
	var g Group[string, int]
	var runs atomic.Int32
	gate := make(chan struct{})
	var wg sync.WaitGroup
	var sharedCnt atomic.Int32

	for range 20 {
		wg.Go(func() {
			v, shared, err := g.Do(context.Background(), "k1", func(context.Context) (int, error) {
				runs.Add(1)
				<-gate
				return 42, nil
			})
			if err != nil || v != 42 {
				t.Errorf("got (%d, %v, %v)", v, shared, err)
			}
			if shared {
				sharedCnt.Add(1)
			}
		})
	}
	time.Sleep(15 * time.Millisecond)
	close(gate)
	wg.Wait()
	if runs.Load() != 1 || sharedCnt.Load() != 20 {
		t.Fatalf("runs=%d sharedCnt=%d", runs.Load(), sharedCnt.Load())
	}

	// Partial waiter cancel must not abort shared work for peer
	started := make(chan struct{})
	release := make(chan struct{})
	var aborted atomic.Bool
	ctx1, cancel1 := context.WithCancel(context.Background())
	wg.Go(func() {
		_, _, err := g.Do(ctx1, "k2", func(fnCtx context.Context) (int, error) {
			close(started)
			select {
			case <-fnCtx.Done():
				aborted.Store(true)
				return 0, fnCtx.Err()
			case <-release:
				return 9, nil
			}
		})
		if !errors.Is(err, context.Canceled) {
			t.Errorf("caller1 err=%v", err)
		}
	})
	<-started
	var v2 int
	var err2 error
	wg.Go(func() {
		v2, _, err2 = g.Do(context.Background(), "k2", func(context.Context) (int, error) {
			t.Error("should coalesce")
			return 0, nil
		})
	})
	time.Sleep(10 * time.Millisecond)
	cancel1()
	time.Sleep(10 * time.Millisecond)
	close(release)
	wg.Wait()
	if aborted.Load() || err2 != nil || v2 != 9 {
		t.Fatalf("aborted=%v v2=%d err2=%v", aborted.Load(), v2, err2)
	}

	// Panic recovery
	_, _, pErr := g.Do(context.Background(), "boom", func(context.Context) (int, error) { panic("kapow") })
	var pe *PanicError
	if !errors.As(pErr, &pe) || pe.Value != "kapow" {
		t.Fatalf("expected PanicError, got %v", pErr)
	}
}
