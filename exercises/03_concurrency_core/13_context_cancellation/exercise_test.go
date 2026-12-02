package context_cancellation

import (
	"context"
	"errors"
	"runtime"
	"testing"
	"time"
)

func TestRaceFirstSuccessCancelsSlowLosers(t *testing.T) {
	runtime.GC()
	base := runtime.NumGoroutine()

	loserCanceled := make(chan struct{})
	fns := []func(context.Context) (string, error){
		func(ctx context.Context) (string, error) {
			return "", errors.New("fast fail")
		},
		func(ctx context.Context) (string, error) {
			time.Sleep(15 * time.Millisecond)
			return "winner", nil
		},
		func(ctx context.Context) (string, error) {
			<-ctx.Done()
			close(loserCanceled)
			return "", ctx.Err()
		},
	}

	start := time.Now()
	got, err := RaceFirstSuccess(context.Background(), fns)
	if err != nil || got != "winner" {
		t.Fatalf("got (%q, %v), want (\"winner\", nil)", got, err)
	}
	if time.Since(start) > 200*time.Millisecond {
		t.Fatalf("took too long: %v", time.Since(start))
	}

	select {
	case <-loserCanceled:
	case <-time.After(300 * time.Millisecond):
		t.Fatalf("slow loser's context was not cancelled")
	}

	deadline := time.Now().Add(300 * time.Millisecond)
	for time.Now().Before(deadline) {
		if runtime.NumGoroutine() <= base {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("goroutine leak: base=%d now=%d", base, runtime.NumGoroutine())
}

func TestRaceFirstSuccessAllFail(t *testing.T) {
	e1 := errors.New("e1")
	e2 := errors.New("e2")
	_, err := RaceFirstSuccess(context.Background(), []func(context.Context) (int, error){
		func(context.Context) (int, error) { return 0, e1 },
		func(context.Context) (int, error) { return 0, e2 },
	})
	if !errors.Is(err, e1) || !errors.Is(err, e2) {
		t.Fatalf("expected joined errors e1 & e2, got %v", err)
	}
}
