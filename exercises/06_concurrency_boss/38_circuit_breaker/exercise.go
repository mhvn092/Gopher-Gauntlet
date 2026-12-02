// Package circuit_breaker implements a concurrent Circuit Breaker state machine:
//   - StateClosed: calls pass through. Consecutive failures reaching FailureThreshold trip to StateOpen.
//   - StateOpen: calls fail immediately with ErrCircuitOpen until OpenTimeout elapses.
//   - StateHalfOpen: at most MaxHalfOpenProbes concurrent probes are allowed (excess callers get ErrTooManyProbes).
//     If a probe fails, immediately trip back to StateOpen.
//     If SuccessThreshold consecutive probe successes occur, reset to StateClosed.
package circuit_breaker

import (
	"errors"
	"sync"
	"time"
)

var (
	ErrCircuitOpen   = errors.New("circuit breaker is open")
	ErrTooManyProbes = errors.New("too many half-open probes in flight")
)

type State int

const (
	StateClosed State = iota
	StateOpen
	StateHalfOpen
)

type Config struct {
	FailureThreshold  int
	SuccessThreshold  int
	MaxHalfOpenProbes int
	OpenTimeout       time.Duration
	Clock             func() time.Time
}

type Breaker struct {
	mu sync.Mutex
	// TODO: add cfg, state, failures, successes, probesActive, openUntil
}

func NewBreaker(cfg Config) *Breaker {
	// TODO: apply defaults and return *Breaker in StateClosed
	return &Breaker{}
}

func (b *Breaker) State() State {
	// TODO: return current State (transitioning Open -> HalfOpen if OpenTimeout elapsed)
	return StateClosed
}

func (b *Breaker) Execute(fn func() error) error {
	// TODO: gate Open / HalfOpen probes, execute fn(), update state on success/failure
	return nil
}
