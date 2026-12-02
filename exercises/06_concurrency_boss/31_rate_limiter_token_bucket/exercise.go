// Package rate_limiter_token_bucket implements a thread-safe, drift-free
// Token Bucket rate limiter with pluggable Clock, future reservations, and cancel refunds.
package rate_limiter_token_bucket

import (
	"context"
	"errors"
	"sync"
	"time"
)

var ErrExceedsBurst = errors.New("requested tokens exceed burst capacity")

type Clock interface {
	Now() time.Time
	After(d time.Duration) <-chan time.Time
}

type Limiter struct {
	mu sync.Mutex
	// TODO: add rate, burst, tokens, last, clock
}

func NewLimiter(ratePerSec float64, burst int, clock Clock) *Limiter {
	// TODO: initialize Limiter (defaulting nil clock to real time)
	return &Limiter{}
}

func (l *Limiter) Allow() bool { return l.AllowN(1) }

func (l *Limiter) AllowN(n int) bool {
	// TODO: refill tokens from clock.Now() and consume n if available
	return false
}

func (l *Limiter) Wait(ctx context.Context) error { return l.WaitN(ctx, 1) }

func (l *Limiter) WaitN(ctx context.Context, n int) error {
	// TODO: check n <= burst, reserve tokens, wait on clock.After(waitDur), refund n on ctx.Done()
	return nil
}
