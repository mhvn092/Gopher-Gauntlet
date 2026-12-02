// Package singleflight implements generic request coalescing with ref-counted
// waiter cancellation, panic recovery (*PanicError), and Forget(key).
package singleflight

import (
	"context"
	"fmt"
	"sync"
)

type PanicError struct {
	Value any
}

func (e *PanicError) Error() string { return fmt.Sprintf("singleflight panic: %v", e.Value) }

type Group[K comparable, V any] struct {
	mu sync.Mutex
	// TODO: map[K]*call[V]
}

// Do coalesces concurrent calls with the same `key`:
//   - `shared` is true if >= 2 callers shared the execution.
//   - Cancelling one caller's `ctx` returns `ctx.Err()` to that caller only;
//     the shared `fn` context is cancelled ONLY when ALL joined callers cancel.
//   - Panics inside `fn` are recovered into `*PanicError`.
func (g *Group[K, V]) Do(ctx context.Context, key K, fn func(context.Context) (V, error)) (V, bool, error) {
	// TODO: implement singleflight coalescing, ref-counted cancel, and panic recovery
	var zero V
	return zero, false, nil
}

func (g *Group[K, V]) Forget(key K) {
	// TODO: remove key from active calls map under lock
}
