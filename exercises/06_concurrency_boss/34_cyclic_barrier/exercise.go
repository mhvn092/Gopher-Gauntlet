// Package cyclic_barrier implements a reusable N-party CyclicBarrier with generation
// isolation, optional onTrip callback, and broken-barrier cancellation/reset.
package cyclic_barrier

import (
	"context"
	"errors"
	"sync"
)

var (
	ErrBrokenBarrier = errors.New("barrier broken")
	ErrBadParties    = errors.New("parties must be > 0")
)

type Barrier struct {
	mu sync.Mutex
	// TODO: add parties, count, onTrip, and current *generation
}

func NewBarrier(parties int, onTrip func()) (*Barrier, error) {
	if parties <= 0 {
		return nil, ErrBadParties
	}
	// TODO: initialize Barrier with fresh generation
	return &Barrier{}, nil
}

// Await blocks until `parties` arrive (returning 0..parties-1 arrival index),
// or breaks and resets the current generation if any caller's ctx cancels.
func (b *Barrier) Await(ctx context.Context) (int, error) {
	// TODO: implement generation-isolated barrier wait, trip, and cancel-break-reset
	return -1, ErrBrokenBarrier
}
