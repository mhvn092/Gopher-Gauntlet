// Package worker_pool_with_backpressure builds a bounded worker pool with:
//   - Fixed `workers` goroutines reading from a `queueSize`-buffered queue.
//   - `Submit(ctx, fn)` applying backpressure when full, respecting `ctx.Done()`,
//     and returning `ErrClosed` once `Shutdown` begins (never panicking on a closed channel).
//   - `Shutdown(ctx)` stopping new submissions, draining queued jobs, and respecting `ctx.Done()`.
package worker_pool_with_backpressure

import (
	"context"
	"errors"
	"sync"
)

var (
	ErrClosed    = errors.New("worker pool closed")
	ErrNilTask   = errors.New("nil task")
	ErrBadConfig = errors.New("workers and queueSize must be > 0")
)

type Pool struct {
	jobs         chan func()
	stopAccept   chan struct{}
	mu           sync.Mutex
	closing      bool
	submitWG     sync.WaitGroup
	workersWG    sync.WaitGroup
	shutdownOnce sync.Once
}

func NewPool(workers, queueSize int) (*Pool, error) {
	if workers <= 0 || queueSize <= 0 {
		return nil, ErrBadConfig
	}
	p := &Pool{
		jobs:       make(chan func(), queueSize),
		stopAccept: make(chan struct{}),
	}
	for range workers {
		p.workersWG.Go(func() {
			for fn := range p.jobs {
				fn()
			}
		})
	}
	return p, nil
}

func (p *Pool) Submit(ctx context.Context, fn func()) error {
	if fn == nil {
		return ErrNilTask
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	p.mu.Lock()
	if p.closing {
		p.mu.Unlock()
		return ErrClosed
	}
	p.submitWG.Add(1)
	p.mu.Unlock()
	defer p.submitWG.Done()

	select {
	case <-p.stopAccept:
		return ErrClosed
	case <-ctx.Done():
		return ctx.Err()
	case p.jobs <- fn:
		return nil
	}
}

func (p *Pool) Shutdown(ctx context.Context) error {
	p.shutdownOnce.Do(func() {
		p.mu.Lock()
		p.closing = true
		p.mu.Unlock()
		close(p.stopAccept)
		p.submitWG.Wait()
		close(p.jobs)
	})
	done := make(chan struct{})
	go func() {
		p.workersWG.Wait()
		close(done)
	}()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
