// Package actor_mailbox_supervisor implements a typed Actor with bounded mailbox
// and OneForOne RestartPolicy supervisor with sliding window panic protection.
package actor_mailbox_supervisor

import (
	"context"
	"errors"
	"sync"
	"time"
)

var ErrActorStopped = errors.New("actor stopped or exhausted")

type State int32

const (
	StateRunning State = iota
	StateStopped
	StateExhausted
)

type RestartPolicy struct {
	MaxRestarts int
	Within      time.Duration
}

type Supervisor[Msg any] struct {
	mu sync.Mutex
	// TODO: add mailbox, stopAccept, done, sendWG, state, restarts, policy, handler
}

func StartSupervisor[Msg any](mailboxSize int, policy RestartPolicy, handler func(context.Context, Msg)) *Supervisor[Msg] {
	// TODO: start supervision loop goroutine
	return &Supervisor[Msg]{}
}

func (s *Supervisor[Msg]) Send(ctx context.Context, msg Msg) error {
	// TODO: backpressure-aware send safe against concurrent Stop / Exhaustion
	return ErrActorStopped
}

func (s *Supervisor[Msg]) Stop(ctx context.Context) error {
	// TODO: stop accepting, wait sendWG, close mailbox, wait for drain or ctx.Done()
	return nil
}

func (s *Supervisor[Msg]) State() State {
	// TODO: return atomic state
	return StateStopped
}

func (s *Supervisor[Msg]) Restarts() int {
	// TODO: return atomic restart count
	return 0
}
