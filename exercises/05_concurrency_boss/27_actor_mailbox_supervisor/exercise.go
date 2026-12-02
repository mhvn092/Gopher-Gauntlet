// Package actor_mailbox_supervisor implements a typed Actor with a bounded mailbox
// and an Erlang-style OneForOne Supervisor:
//   - Messages are processed sequentially by the actor's handler (no internal races!).
//   - If `handler(ctx, msg)` panics, the supervisor recovers, increments restart count
//     within the sliding time window `Policy.Within`, and restarts the actor loop
//     UNLESS restarts exceed `Policy.MaxRestarts` (transitioning to `StateExhausted`).
//   - `Send(ctx, msg)` applies backpressure when mailbox is full, returns `ErrActorStopped`
//     when stopped or exhausted, and never panics on a closed channel.
//   - `Stop(ctx)` gracefully drains queued messages (unless exhausted) and exits cleanly.
package actor_mailbox_supervisor

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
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
	mailbox    chan Msg
	stopAccept chan struct{}
	done       chan struct{}

	mu       sync.Mutex
	closing  bool
	sendWG   sync.WaitGroup
	stopOnce sync.Once

	state    atomic.Int32
	restarts atomic.Int64
	policy   RestartPolicy
	handler  func(context.Context, Msg)
}

func StartSupervisor[Msg any](mailboxSize int, policy RestartPolicy, handler func(context.Context, Msg)) *Supervisor[Msg] {
	if mailboxSize <= 0 {
		mailboxSize = 1
	}
	s := &Supervisor[Msg]{
		mailbox:    make(chan Msg, mailboxSize),
		stopAccept: make(chan struct{}),
		done:       make(chan struct{}),
		policy:     policy,
		handler:    handler,
	}
	s.state.Store(int32(StateRunning))
	go s.superviseLoop()
	return s
}

func (s *Supervisor[Msg]) superviseLoop() {
	defer close(s.done)
	var restartTimes []time.Time
	ctx := context.Background()

	for {
		panicked := s.runOnce(ctx)
		if !panicked {
			// Mailbox closed and drained cleanly.
			s.mu.Lock()
			s.closing = true
			s.mu.Unlock()
			if State(s.state.Load()) == StateRunning {
				s.state.Store(int32(StateStopped))
			}
			return
		}

		now := time.Now()
		if s.policy.Within > 0 {
			cutoff := now.Add(-s.policy.Within)
			kept := restartTimes[:0]
			for _, t := range restartTimes {
				if t.After(cutoff) {
					kept = append(kept, t)
				}
			}
			restartTimes = kept
		}
		restartTimes = append(restartTimes, now)

		if len(restartTimes) > s.policy.MaxRestarts {
			s.state.Store(int32(StateExhausted))
			s.stopOnce.Do(func() {
				s.mu.Lock()
				s.closing = true
				s.mu.Unlock()
				close(s.stopAccept)
				s.sendWG.Wait()
				close(s.mailbox)
			})
			return
		}
		s.restarts.Add(1)
	}
}

func (s *Supervisor[Msg]) runOnce(ctx context.Context) (panicked bool) {
	defer func() {
		if r := recover(); r != nil {
			panicked = true
		}
	}()
	for msg := range s.mailbox {
		s.handler(ctx, msg)
	}
	return false
}

func (s *Supervisor[Msg]) Send(ctx context.Context, msg Msg) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	if s.closing || State(s.state.Load()) != StateRunning {
		s.mu.Unlock()
		return ErrActorStopped
	}
	s.sendWG.Add(1)
	s.mu.Unlock()
	defer s.sendWG.Done()

	select {
	case <-s.stopAccept:
		return ErrActorStopped
	case <-ctx.Done():
		return ctx.Err()
	case s.mailbox <- msg:
		return nil
	}
}

func (s *Supervisor[Msg]) Stop(ctx context.Context) error {
	s.stopOnce.Do(func() {
		s.mu.Lock()
		s.closing = true
		s.mu.Unlock()
		close(s.stopAccept)
		s.sendWG.Wait()
		close(s.mailbox)
	})

	select {
	case <-s.done:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (s *Supervisor[Msg]) State() State {
	return State(s.state.Load())
}

func (s *Supervisor[Msg]) Restarts() int {
	return int(s.restarts.Load())
}
