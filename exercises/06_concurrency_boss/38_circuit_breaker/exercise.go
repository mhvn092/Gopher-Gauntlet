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
	mu           sync.Mutex
	cfg          Config
	state        State
	failures     int
	successes    int
	probesActive int
	openUntil    time.Time
}

func NewBreaker(cfg Config) *Breaker {
	if cfg.FailureThreshold <= 0 {
		cfg.FailureThreshold = 3
	}
	if cfg.SuccessThreshold <= 0 {
		cfg.SuccessThreshold = 1
	}
	if cfg.MaxHalfOpenProbes <= 0 {
		cfg.MaxHalfOpenProbes = 1
	}
	if cfg.OpenTimeout <= 0 {
		cfg.OpenTimeout = time.Second
	}
	if cfg.Clock == nil {
		cfg.Clock = time.Now
	}
	return &Breaker{cfg: cfg, state: StateClosed}
}

func (b *Breaker) State() State {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.state == StateOpen && !b.cfg.Clock().Before(b.openUntil) {
		b.state = StateHalfOpen
		b.successes = 0
		b.probesActive = 0
	}
	return b.state
}

func (b *Breaker) Execute(fn func() error) error {
	b.mu.Lock()
	now := b.cfg.Clock()
	if b.state == StateOpen {
		if now.Before(b.openUntil) {
			b.mu.Unlock()
			return ErrCircuitOpen
		}
		b.state = StateHalfOpen
		b.successes = 0
		b.probesActive = 0
	}
	isProbe := b.state == StateHalfOpen
	if isProbe {
		if b.probesActive >= b.cfg.MaxHalfOpenProbes {
			b.mu.Unlock()
			return ErrTooManyProbes
		}
		b.probesActive++
	}
	b.mu.Unlock()

	err := fn()

	b.mu.Lock()
	defer b.mu.Unlock()
	if isProbe {
		b.probesActive--
	}
	if err != nil {
		if b.state == StateHalfOpen {
			b.state = StateOpen
			b.openUntil = b.cfg.Clock().Add(b.cfg.OpenTimeout)
			b.failures = 0
			b.successes = 0
		} else if b.state == StateClosed {
			b.failures++
			if b.failures >= b.cfg.FailureThreshold {
				b.state = StateOpen
				b.openUntil = b.cfg.Clock().Add(b.cfg.OpenTimeout)
				b.failures = 0
			}
		}
		return err
	}

	if b.state == StateHalfOpen {
		b.successes++
		if b.successes >= b.cfg.SuccessThreshold {
			b.state = StateClosed
			b.failures = 0
			b.successes = 0
		}
	} else if b.state == StateClosed {
		b.failures = 0
	}
	return nil
}
