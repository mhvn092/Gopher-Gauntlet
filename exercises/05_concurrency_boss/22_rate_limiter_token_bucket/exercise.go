// Package rate_limiter_token_bucket implements a thread-safe, drift-free
// Token Bucket rate limiter with a pluggable Clock for deterministic testing.
//
// Key subtleties:
//   - Track fractional tokens (`float64`) and `last time.Time` under a mutex.
//   - Refill lazily on every operation: `tokens = min(burst, tokens + elapsed * rate)`.
//   - `WaitN(ctx, n)` can reserve tokens into the future (allowing `tokens` to go negative
//     while sleeping!) so concurrent waiters serialize cleanly at exact intervals.
//   - If `ctx` expires before the wait completes (or deadline is sooner than delay),
//     do NOT leak/consume those reserved tokens — refund them!
package rate_limiter_token_bucket

import (
	"context"
	"errors"
	"math"
	"sync"
	"time"
)

var ErrExceedsBurst = errors.New("requested tokens exceed burst capacity")

// Clock abstracts time for deterministic testing.
type Clock interface {
	Now() time.Time
	After(d time.Duration) <-chan time.Time
}

type realClock struct{}

func (realClock) Now() time.Time                         { return time.Now() }
func (realClock) After(d time.Duration) <-chan time.Time { return time.After(d) }

type Limiter struct {
	mu     sync.Mutex
	rate   float64
	burst  float64
	tokens float64
	last   time.Time
	clock  Clock
}

func NewLimiter(ratePerSec float64, burst int, clock Clock) *Limiter {
	if clock == nil {
		clock = realClock{}
	}
	return &Limiter{
		rate:   ratePerSec,
		burst:  float64(burst),
		tokens: float64(burst),
		last:   clock.Now(),
		clock:  clock,
	}
}

func (l *Limiter) refillLocked(now time.Time) {
	if now.After(l.last) {
		elapsed := now.Sub(l.last).Seconds()
		l.tokens = math.Min(l.burst, l.tokens+elapsed*l.rate)
		l.last = now
	}
}

func (l *Limiter) Allow() bool {
	return l.AllowN(1)
}

func (l *Limiter) AllowN(n int) bool {
	if n <= 0 {
		return true
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if float64(n) > l.burst {
		return false
	}
	l.refillLocked(l.clock.Now())
	if l.tokens >= float64(n) {
		l.tokens -= float64(n)
		return true
	}
	return false
}

func (l *Limiter) Wait(ctx context.Context) error {
	return l.WaitN(ctx, 1)
}

func (l *Limiter) WaitN(ctx context.Context, n int) error {
	if n <= 0 {
		return nil
	}
	if err := ctx.Err(); err != nil {
		return err
	}

	l.mu.Lock()
	if float64(n) > l.burst {
		l.mu.Unlock()
		return ErrExceedsBurst
	}
	now := l.clock.Now()
	l.refillLocked(now)

	need := float64(n) - l.tokens
	if need <= 0 {
		l.tokens -= float64(n)
		l.mu.Unlock()
		return nil
	}
	if l.rate <= 0 {
		l.mu.Unlock()
		<-ctx.Done()
		return ctx.Err()
	}

	waitDur := time.Duration(math.Ceil((need / l.rate) * float64(time.Second)))
	if deadline, ok := ctx.Deadline(); ok && now.Add(waitDur).After(deadline) {
		l.mu.Unlock()
		return context.DeadlineExceeded
	}
	// Reserve capacity now (tokens may go negative for subsequent waiters).
	l.tokens -= float64(n)
	l.mu.Unlock()

	select {
	case <-l.clock.After(waitDur):
		return nil
	case <-ctx.Done():
		// Refund unused reservation so cancelled waiters don't steal capacity.
		l.mu.Lock()
		l.refillLocked(l.clock.Now())
		l.tokens = math.Min(l.burst, l.tokens+float64(n))
		l.mu.Unlock()
		return ctx.Err()
	}
}
