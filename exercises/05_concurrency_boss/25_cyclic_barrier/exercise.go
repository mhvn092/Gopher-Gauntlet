// Package cyclic_barrier implements a reusable N-party CyclicBarrier with:
//   - Generation isolation: late wakeups from generation G never mix with generation G+1!
//   - Optional `onTrip()` callback run exactly once by the N-th arriving party before
//     releasing all parties into the next generation.
//   - Context cancellation: if any waiting party's `ctx` cancels, the current generation
//     is marked broken (`ErrBrokenBarrier`), all current peers wake immediately with
//     `ErrBrokenBarrier`, and the barrier resets to a fresh generation for reuse!
package cyclic_barrier

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

var (
	ErrBrokenBarrier = errors.New("barrier broken")
	ErrBadParties    = errors.New("parties must be > 0")
)

type generation struct {
	done   chan struct{}
	broken bool
}

type Barrier struct {
	mu      sync.Mutex
	parties int
	count   int
	onTrip  func()
	gen     *generation
}

func NewBarrier(parties int, onTrip func()) (*Barrier, error) {
	if parties <= 0 {
		return nil, ErrBadParties
	}
	return &Barrier{
		parties: parties,
		onTrip:  onTrip,
		gen:     &generation{done: make(chan struct{})},
	}, nil
}

func (b *Barrier) nextGenerationLocked() {
	b.gen = &generation{done: make(chan struct{})}
	b.count = 0
}

// Await blocks until all `parties` goroutines call Await, returning the caller's
// 0-based arrival index (0 for first, parties-1 for the tripping goroutine).
func (b *Barrier) Await(ctx context.Context) (int, error) {
	if err := ctx.Err(); err != nil {
		return -1, err
	}

	b.mu.Lock()
	g := b.gen
	idx := b.count
	b.count++

	if b.count == b.parties {
		if b.onTrip != nil {
			b.onTrip()
		}
		b.nextGenerationLocked()
		close(g.done)
		b.mu.Unlock()
		return idx, nil
	}
	b.mu.Unlock()

	select {
	case <-g.done:
		if g.broken {
			return -1, ErrBrokenBarrier
		}
		return idx, nil
	case <-ctx.Done():
		b.mu.Lock()
		// Break only if we're still in this generation and it wasn't already completed.
		if b.gen == g && !g.broken {
			g.broken = true
			close(g.done)
			b.nextGenerationLocked()
		}
		b.mu.Unlock()
		if g.broken {
			return -1, fmt.Errorf("%w: %w", ErrBrokenBarrier, ctx.Err())
		}
		return idx, nil
	}
}
