// Package context_cancellation covers context propagation, WithCancelCause,
// hedged/raced requests, and preventing goroutine leaks when losers finish late.
package context_cancellation

import (
	"context"
	"errors"
)

var ErrNoFuncs = errors.New("no functions provided")

// RaceFirstSuccess runs all functions in `fns` concurrently with a shared
// cancelable child context (`context.WithCancelCause`).
//   - As soon as ANY function returns `err == nil`, cancel the child context
//     and return that first winning result immediately (do NOT wait for slow losers!).
//   - If all functions fail, return the joined errors (errors.Join).
//   - If parent `ctx` is cancelled before any function succeeds, return ctx.Err().
//   - Loser goroutines MUST NOT block or leak after the winner returns!
func RaceFirstSuccess[T any](ctx context.Context, fns []func(context.Context) (T, error)) (T, error) {
	var zero T
	if len(fns) == 0 {
		return zero, ErrNoFuncs
	}

	childCtx, cancel := context.WithCancelCause(ctx)
	defer cancel(errors.New("race finished"))

	type res struct {
		val T
		err error
	}
	// Buffered to len(fns) so losers exiting late never block on send!
	ch := make(chan res, len(fns))
	for _, fn := range fns {
		go func() {
			v, err := fn(childCtx)
			ch <- res{val: v, err: err}
		}()
	}

	var errs []error
	for range len(fns) {
		select {
		case <-ctx.Done():
			return zero, ctx.Err()
		case r := <-ch:
			if r.err == nil {
				cancel(errors.New("winner found"))
				return r.val, nil
			}
			errs = append(errs, r.err)
		}
	}
	return zero, errors.Join(errs...)
}
