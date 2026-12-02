// Package worker_pool_with_backpressure builds a bounded worker pool with:
//   - Fixed `workers` goroutines reading from a `queueSize`-buffered queue.
//   - `Submit(ctx, fn)` applying backpressure when full, respecting `ctx.Done()`,
//     and returning `ErrClosed` once `Shutdown` begins (never panicking on a closed channel).
//   - `Shutdown(ctx)` stopping new submissions, draining queued jobs, and respecting `ctx.Done()`.
package worker_pool_with_backpressure

import (
	"context"
	"errors"
)

var (
	ErrClosed    = errors.New("worker pool closed")
	ErrNilTask   = errors.New("nil task")
	ErrBadConfig = errors.New("workers and queueSize must be > 0")
)

type Pool struct {
	// TODO: add bounded jobs channel, stopAccept channel, submitWG, workersWG, mutex, closing state
}

func NewPool(workers, queueSize int) (*Pool, error) {
	if workers <= 0 || queueSize <= 0 {
		return nil, ErrBadConfig
	}
	// TODO: spawn `workers` goroutines reading from jobs channel
	return &Pool{}, nil
}

func (p *Pool) Submit(ctx context.Context, fn func()) error {
	// TODO: handle nil fn, ctx.Err(), closing state, and select on stopAccept / ctx.Done() / jobs<-fn
	return ErrClosed
}

func (p *Pool) Shutdown(ctx context.Context) error {
	// TODO: close stopAccept, wait submitWG, close jobs, wait workersWG or ctx.Done()
	return nil
}
