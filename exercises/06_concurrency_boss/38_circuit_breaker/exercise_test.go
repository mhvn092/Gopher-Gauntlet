package circuit_breaker

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestCircuitBreakerTransitionsAndProbeGating(t *testing.T) {
	var now atomic.Int64
	now.Store(time.Unix(1000, 0).UnixNano())
	clk := func() time.Time { return time.Unix(0, now.Load()) }

	cb := NewBreaker(Config{
		FailureThreshold:  2,
		SuccessThreshold:  2,
		MaxHalfOpenProbes: 1,
		OpenTimeout:       5 * time.Second,
		Clock:             clk,
	})

	boom := errors.New("downstream error")
	_ = cb.Execute(func() error { return boom })
	if cb.State() != StateClosed {
		t.Fatalf("1 failure should keep StateClosed")
	}
	_ = cb.Execute(func() error { return boom })
	if cb.State() != StateOpen {
		t.Fatalf("2 failures should trip to StateOpen")
	}
	if err := cb.Execute(func() error { return nil }); !errors.Is(err, ErrCircuitOpen) {
		t.Fatalf("expected ErrCircuitOpen, got %v", err)
	}

	// Advance past OpenTimeout -> HalfOpen with max 1 concurrent probe
	now.Add(int64(6 * time.Second))
	if cb.State() != StateHalfOpen {
		t.Fatalf("expected StateHalfOpen")
	}

	gate := make(chan struct{})
	probeStarted := make(chan struct{})
	var wg sync.WaitGroup
	wg.Go(func() {
		_ = cb.Execute(func() error {
			close(probeStarted)
			<-gate
			return nil
		})
	})
	<-probeStarted
	if err := cb.Execute(func() error { return nil }); !errors.Is(err, ErrTooManyProbes) {
		t.Fatalf("expected ErrTooManyProbes while probe in flight, got %v", err)
	}
	close(gate)
	wg.Wait()

	// Still needs 2nd consecutive probe success to close
	if cb.State() != StateHalfOpen {
		t.Fatalf("expected StateHalfOpen after 1/2 successes")
	}
	if err := cb.Execute(func() error { return nil }); err != nil {
		t.Fatalf("2nd probe failed: %v", err)
	}
	if cb.State() != StateClosed {
		t.Fatalf("expected StateClosed after 2/2 successes")
	}
}
