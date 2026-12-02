// Package context_cancellation_and_racing covers context.WithCancelCause,
// hedged/raced requests, and zero-leak loser cancellation.
package context_cancellation_and_racing

import (
	"context"
	"errors"
)

var ErrNoFuncs = errors.New("no functions provided")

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
