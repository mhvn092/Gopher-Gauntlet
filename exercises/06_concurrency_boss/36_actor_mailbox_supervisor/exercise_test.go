package actor_mailbox_supervisor

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestSupervisorRestartDrainAndExhaustion(t *testing.T) {
	var okCount atomic.Int32
	sup := StartSupervisor(8, RestartPolicy{MaxRestarts: 2, Within: time.Second}, func(_ context.Context, msg string) {
		if msg == "poison" {
			panic("boom")
		}
		okCount.Add(1)
	})
	_ = sup.Send(context.Background(), "a")
	_ = sup.Send(context.Background(), "poison")
	_ = sup.Send(context.Background(), "b")
	_ = sup.Send(context.Background(), "poison")
	_ = sup.Send(context.Background(), "c")
	if err := sup.Stop(context.Background()); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	if okCount.Load() != 3 || sup.Restarts() != 2 || sup.State() != StateStopped {
		t.Fatalf("ok=%d restarts=%d state=%v", okCount.Load(), sup.Restarts(), sup.State())
	}

	sup2 := StartSupervisor(8, RestartPolicy{MaxRestarts: 1, Within: time.Second}, func(_ context.Context, _ int) {
		panic("always")
	})
	_ = sup2.Send(context.Background(), 1)
	_ = sup2.Send(context.Background(), 2)
	deadline := time.Now().Add(300 * time.Millisecond)
	for time.Now().Before(deadline) && sup2.State() != StateExhausted {
		time.Sleep(5 * time.Millisecond)
	}
	if sup2.State() != StateExhausted {
		t.Fatalf("expected StateExhausted, got %v", sup2.State())
	}
	if err := sup2.Send(context.Background(), 3); !errors.Is(err, ErrActorStopped) {
		t.Fatalf("expected ErrActorStopped, got %v", err)
	}

	sup3 := StartSupervisor(4, RestartPolicy{MaxRestarts: 5, Within: time.Second}, func(_ context.Context, _ int) {})
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			for i := range 25 {
				_ = sup3.Send(context.Background(), i)
			}
		})
	}
	time.Sleep(time.Millisecond)
	_ = sup3.Stop(context.Background())
	wg.Wait()
}
