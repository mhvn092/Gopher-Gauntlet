// Package singleflight implements generic request coalescing (`Singleflight`):
//   - Concurrent `Do(ctx, key, fn)` calls for the same `key` share ONE execution of `fn`.
//   - `shared` is true if >= 2 callers joined the same execution.
//   - If ONE caller's `ctx` cancels, ONLY that caller returns `ctx.Err()`; the shared
//     execution stays alive for remaining callers! ONLY if ALL joined callers cancel
//     should the `ctx` passed to `fn` be cancelled!
//   - If `fn` panics, recover it and return `*PanicError` to all joined callers without crashing.
//   - `Forget(key)` detaches the in-flight entry so future callers start a fresh run.
package singleflight

import (
	"context"
	"fmt"
	"sync"
)

type PanicError struct {
	Value any
}

func (e *PanicError) Error() string {
	return fmt.Sprintf("singleflight panic: %v", e.Value)
}

type call[V any] struct {
	done    chan struct{}
	val     V
	err     error
	dups    int
	waiters int
	cancel  context.CancelFunc
}

type Group[K comparable, V any] struct {
	mu    sync.Mutex
	calls map[K]*call[V]
}

func (g *Group[K, V]) Do(ctx context.Context, key K, fn func(context.Context) (V, error)) (V, bool, error) {
	if err := ctx.Err(); err != nil {
		var zero V
		return zero, false, err
	}

	g.mu.Lock()
	if g.calls == nil {
		g.calls = make(map[K]*call[V])
	}
	if c, ok := g.calls[key]; ok {
		c.dups++
		c.waiters++
		g.mu.Unlock()
		return g.awaitCall(ctx, c)
	}

	workCtx, workCancel := context.WithCancel(context.Background())
	c := &call[V]{
		done:    make(chan struct{}),
		waiters: 1,
		cancel:  workCancel,
	}
	g.calls[key] = c
	g.mu.Unlock()

	go func() {
		defer func() {
			if r := recover(); r != nil {
				c.err = &PanicError{Value: r}
			}
			workCancel()
			g.mu.Lock()
			if g.calls[key] == c {
				delete(g.calls, key)
			}
			g.mu.Unlock()
			close(c.done)
		}()
		c.val, c.err = fn(workCtx)
	}()

	return g.awaitCall(ctx, c)
}

func (g *Group[K, V]) awaitCall(ctx context.Context, c *call[V]) (V, bool, error) {
	select {
	case <-c.done:
		g.mu.Lock()
		shared := c.dups > 0
		g.mu.Unlock()
		return c.val, shared, c.err
	case <-ctx.Done():
		g.mu.Lock()
		c.waiters--
		shouldCancel := c.waiters == 0
		g.mu.Unlock()
		if shouldCancel {
			c.cancel()
		}
		var zero V
		return zero, false, ctx.Err()
	}
}

func (g *Group[K, V]) Forget(key K) {
	g.mu.Lock()
	delete(g.calls, key)
	g.mu.Unlock()
}
