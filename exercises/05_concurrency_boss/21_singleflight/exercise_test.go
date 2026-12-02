package singleflight

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestSingleflightCoalescesConcurrentCalls(t *testing.T) {
	var g Group[string, int]
	var runs atomic.Int32
	gate := make(chan struct{})

	const callers = 25
	var wg sync.WaitGroup
	sharedCount := atomic.Int32{}

	for range callers {
		wg.Go(func() {
			v, shared, err := g.Do(context.Background(), "key", func(ctx context.Context) (int, error) {
				runs.Add(1)
				<-gate
				return 42, nil
			})
			if err != nil || v != 42 {
				t.Errorf("Do returned (%d, %v, %v)", v, shared, err)
			}
			if shared {
				sharedCount.Add(1)
			}
		})
	}

	time.Sleep(20 * time.Millisecond)
	close(gate)
	wg.Wait()

	if runs.Load() != 1 {
		t.Fatalf("fn ran %d times, want 1", runs.Load())
	}
	if sharedCount.Load() != callers {
		t.Fatalf("sharedCount = %d, want %d", sharedCount.Load(), callers)
	}
}

func TestSingleflightPartialWaiterCancelDoesNotAbortWork(t *testing.T) {
	var g Group[string, string]
	started := make(chan struct{})
	release := make(chan struct{})
	var workCanceled atomic.Bool

	ctx1, cancel1 := context.WithCancel(context.Background())
	var wg sync.WaitGroup

	wg.Go(func() {
		_, _, err := g.Do(ctx1, "k", func(fnCtx context.Context) (string, error) {
			close(started)
			select {
			case <-fnCtx.Done():
				workCanceled.Store(true)
				return "", fnCtx.Err()
			case <-release:
				return "ok", nil
			}
		})
		if !errors.Is(err, context.Canceled) {
			t.Errorf("caller 1 expected Canceled, got %v", err)
		}
	})

	<-started

	var got2 string
	var err2 error
	wg.Go(func() {
		got2, _, err2 = g.Do(context.Background(), "k", func(fnCtx context.Context) (string, error) {
			t.Error("caller 2 should have coalesced into existing call")
			return "", nil
		})
	})

	time.Sleep(15 * time.Millisecond)
	cancel1() // Only caller 1 cancels; caller 2 is still waiting!
	time.Sleep(15 * time.Millisecond)
	close(release)
	wg.Wait()

	if workCanceled.Load() {
		t.Fatalf("shared fn context was cancelled even though caller 2 was still waiting")
	}
	if err2 != nil || got2 != "ok" {
		t.Fatalf("caller 2 got (%q, %v), want (\"ok\", nil)", got2, err2)
	}
}

func TestSingleflightAllWaitersCancelAbortsWork(t *testing.T) {
	var g Group[string, string]
	aborted := make(chan struct{})

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()

	_, _, err := g.Do(ctx, "abort", func(fnCtx context.Context) (string, error) {
		<-fnCtx.Done()
		close(aborted)
		return "", fnCtx.Err()
	})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected DeadlineExceeded, got %v", err)
	}
	select {
	case <-aborted:
	case <-time.After(200 * time.Millisecond):
		t.Fatalf("fn context was not cancelled after all waiters left")
	}
}

func TestSingleflightPanicAndForget(t *testing.T) {
	var g Group[string, int]
	_, _, err := g.Do(context.Background(), "boom", func(context.Context) (int, error) {
		panic("kaboom")
	})
	var pe *PanicError
	if !errors.As(err, &pe) || pe.Value != "kaboom" {
		t.Fatalf("expected *PanicError(\"kaboom\"), got %v", err)
	}

	// Forget test
	started := make(chan struct{})
	release := make(chan struct{})
	var runs atomic.Int32
	done1 := make(chan struct{})
	go func() {
		defer close(done1)
		_, _, _ = g.Do(context.Background(), "fg", func(context.Context) (int, error) {
			runs.Add(1)
			close(started)
			<-release
			return 1, nil
		})
	}()
	<-started
	g.Forget("fg")
	v, shared, err := g.Do(context.Background(), "fg", func(context.Context) (int, error) {
		runs.Add(1)
		return 2, nil
	})
	close(release)
	<-done1
	if err != nil || v != 2 || shared || runs.Load() != 2 {
		t.Fatalf("after Forget: v=%d shared=%v err=%v runs=%d", v, shared, err, runs.Load())
	}
}
