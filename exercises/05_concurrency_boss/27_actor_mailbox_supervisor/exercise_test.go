package actor_mailbox_supervisor

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestSupervisorRecoversAndDrains(t *testing.T) {
	var processed atomic.Int32
	sup := StartSupervisor(8, RestartPolicy{MaxRestarts: 2, Within: time.Second}, func(_ context.Context, msg string) {
		if msg == "poison" {
			panic("bad message")
		}
		processed.Add(1)
	})

	_ = sup.Send(context.Background(), "ok1")
	_ = sup.Send(context.Background(), "poison") // restart 1
	_ = sup.Send(context.Background(), "ok2")
	_ = sup.Send(context.Background(), "poison") // restart 2
	_ = sup.Send(context.Background(), "ok3")

	if err := sup.Stop(context.Background()); err != nil {
		t.Fatalf("Stop failed: %v", err)
	}
	if processed.Load() != 3 {
		t.Fatalf("processed = %d, want 3", processed.Load())
	}
	if sup.Restarts() != 2 {
		t.Fatalf("restarts = %d, want 2", sup.Restarts())
	}
	if sup.State() != StateStopped {
		t.Fatalf("state = %v, want StateStopped", sup.State())
	}
}

func TestSupervisorExhaustsOnExcessPanics(t *testing.T) {
	sup := StartSupervisor(8, RestartPolicy{MaxRestarts: 1, Within: time.Second}, func(_ context.Context, msg int) {
		panic("always boom")
	})

	_ = sup.Send(context.Background(), 1)
	_ = sup.Send(context.Background(), 2) // 2nd panic > MaxRestarts(1) => StateExhausted

	deadline := time.Now().Add(300 * time.Millisecond)
	for time.Now().Before(deadline) {
		if sup.State() == StateExhausted {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	if sup.State() != StateExhausted {
		t.Fatalf("expected StateExhausted, got %v", sup.State())
	}
	if err := sup.Send(context.Background(), 3); !errors.Is(err, ErrActorStopped) {
		t.Fatalf("expected ErrActorStopped after exhaustion, got %v", err)
	}
}

func TestSupervisorConcurrentSendAndStop(t *testing.T) {
	sup := StartSupervisor(4, RestartPolicy{MaxRestarts: 5, Within: time.Second}, func(_ context.Context, _ int) {
		time.Sleep(50 * time.Microsecond)
	})
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			for i := range 30 {
				_ = sup.Send(context.Background(), i)
			}
		})
	}
	time.Sleep(time.Millisecond)
	if err := sup.Stop(context.Background()); err != nil {
		t.Fatalf("Stop error: %v", err)
	}
	wg.Wait()
}
