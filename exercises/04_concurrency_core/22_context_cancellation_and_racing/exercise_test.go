package context_cancellation_and_racing

import (
	"context"
	"errors"
	"runtime"
	"testing"
	"time"
)

func TestRaceFirstSuccess(t *testing.T) {
	runtime.GC()
	base := runtime.NumGoroutine()
	loserCanceled := make(chan struct{})

	got, err := RaceFirstSuccess(context.Background(), []func(context.Context) (string, error){
		func(context.Context) (string, error) { return "", errors.New("fail") },
		func(context.Context) (string, error) { time.Sleep(15 * time.Millisecond); return "win", nil },
		func(ctx context.Context) (string, error) {
			<-ctx.Done()
			close(loserCanceled)
			return "", ctx.Err()
		},
	})
	if err != nil || got != "win" {
		t.Fatalf("got (%q, %v)", got, err)
	}
	select {
	case <-loserCanceled:
	case <-time.After(300 * time.Millisecond):
		t.Fatalf("loser was not cancelled")
	}
	deadline := time.Now().Add(300 * time.Millisecond)
	for time.Now().Before(deadline) && runtime.NumGoroutine() > base {
		time.Sleep(10 * time.Millisecond)
	}
	if runtime.NumGoroutine() > base {
		t.Fatalf("goroutine leak: base=%d now=%d", base, runtime.NumGoroutine())
	}
}
