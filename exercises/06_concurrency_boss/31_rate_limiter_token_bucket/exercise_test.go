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
	waiters []struct {
		at time.Time
		ch chan time.Time
	}
}

func newFakeClock(t time.Time) *fakeClock { return &fakeClock{now: t} }
func (c *fakeClock) Now() time.Time       { c.mu.Lock(); defer c.mu.Unlock(); return c.now }
func (c *fakeClock) After(d time.Duration) <-chan time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	ch := make(chan time.Time, 1)
	if d <= 0 {
		ch <- c.now
		return ch
	}
	c.waiters = append(c.waiters, struct {
		at time.Time
		ch chan time.Time
	}{at: c.now.Add(d), ch: ch})
	return ch
}
func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	c.now = c.now.Add(d)
	now := c.now
	rem := c.waiters[:0]
	for _, w := range c.waiters {
		if !w.at.After(now) {
			w.ch <- now
		} else {
			rem = append(rem, w)
		}
	}
	c.waiters = rem
	c.mu.Unlock()
}

func TestRateLimiterDeterministicAndRefund(t *testing.T) {
	clk := newFakeClock(time.Unix(1000, 0))
	lim := NewLimiter(10, 2, clk)
	if !lim.AllowN(2) || lim.Allow() {
		t.Fatalf("burst check failed")
	}
	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() { errCh <- lim.WaitN(ctx, 2) }()
	time.Sleep(15 * time.Millisecond)
	cancel()
	if err := <-errCh; !errors.Is(err, context.Canceled) {
		t.Fatalf("expected Canceled, got %v", err)
	}
	clk.Advance(200 * time.Millisecond)
	if !lim.AllowN(2) {
		t.Fatalf("cancelled WaitN leaked reserved tokens")
	}
	if err := lim.WaitN(context.Background(), 3); !errors.Is(err, ErrExceedsBurst) {
		t.Fatalf("expected ErrExceedsBurst, got %v", err)
	}
}
