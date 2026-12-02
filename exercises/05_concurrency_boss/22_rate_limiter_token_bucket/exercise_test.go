package rate_limiter_token_bucket

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

type fakeClock struct {
	mu      sync.Mutex
	now     time.Time
	waiters []clockWaiter
}

type clockWaiter struct {
	at time.Time
	ch chan time.Time
}

func newFakeClock(start time.Time) *fakeClock {
	return &fakeClock{now: start}
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) After(d time.Duration) <-chan time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	ch := make(chan time.Time, 1)
	if d <= 0 {
		ch <- c.now
		return ch
	}
	c.waiters = append(c.waiters, clockWaiter{at: c.now.Add(d), ch: ch})
	return ch
}

func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	c.now = c.now.Add(d)
	now := c.now
	var remaining []clockWaiter
	for _, w := range c.waiters {
		if !w.at.After(now) {
			w.ch <- now
		} else {
			remaining = append(remaining, w)
		}
	}
	c.waiters = remaining
	c.mu.Unlock()
}

func TestLimiterBurstAndRefillDeterministic(t *testing.T) {
	clk := newFakeClock(time.Unix(1000, 0))
	lim := NewLimiter(10, 3, clk) // 10 tokens/sec => 1 token per 100ms, burst 3

	for range 3 {
		if !lim.Allow() {
			t.Fatalf("expected initial burst to allow 3 calls")
		}
	}
	if lim.Allow() {
		t.Fatalf("4th immediate call should be rejected")
	}

	clk.Advance(100 * time.Millisecond)
	if !lim.Allow() {
		t.Fatalf("expected 1 token refilled after 100ms")
	}
	if lim.Allow() {
		t.Fatalf("expected only 1 token refilled")
	}
}

func TestLimiterWaitNAndCancelRefund(t *testing.T) {
	clk := newFakeClock(time.Unix(1000, 0))
	lim := NewLimiter(10, 2, clk)

	if !lim.AllowN(2) {
		t.Fatalf("initial AllowN(2) failed")
	}

	// Cancel a waiter mid-flight and confirm its reservation is refunded!
	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() {
		errCh <- lim.WaitN(ctx, 2)
	}()

	time.Sleep(15 * time.Millisecond)
	cancel()
	if err := <-errCh; !errors.Is(err, context.Canceled) {
		t.Fatalf("expected Canceled, got %v", err)
	}

	// Now advance 200ms (2 tokens refilled): full 2 tokens should be available!
	clk.Advance(200 * time.Millisecond)
	if !lim.AllowN(2) {
		t.Fatalf("cancelled waiter leaked/stole reserved tokens!")
	}
}

func TestLimiterWaitExceedsBurst(t *testing.T) {
	lim := NewLimiter(10, 2, newFakeClock(time.Unix(0, 0)))
	if err := lim.WaitN(context.Background(), 3); !errors.Is(err, ErrExceedsBurst) {
		t.Fatalf("expected ErrExceedsBurst, got %v", err)
	}
}
