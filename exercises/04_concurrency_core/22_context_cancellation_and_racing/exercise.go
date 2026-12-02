// Package context_cancellation_and_racing covers context.WithCancelCause,
// hedged/raced requests, and zero-leak loser cancellation.
package context_cancellation_and_racing

import (
	"context"
	"errors"
)

var ErrNoFuncs = errors.New("no functions provided")

// RaceFirstSuccess runs all `fns` concurrently with a child context.WithCancelCause(ctx):
//   - Returns immediately when the first function returns err == nil, cancelling losers.
//   - If all fail, returns errors.Join(errs...).
//   - Must not leak slow loser goroutines!
func RaceFirstSuccess[T any](ctx context.Context, fns []func(context.Context) (T, error)) (T, error) {
	// TODO: race fns using buffered result channel of len(fns) and WithCancelCause
	var zero T
	return zero, ErrNoFuncs
}
