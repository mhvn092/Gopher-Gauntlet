// Package functional_options_and_middleware covers three hallmark idiomatic Go patterns:
//  1. Functional Options (`Option func(*Config) error`) with defaults & validation
//  2. Unexported typed `context.WithValue` keys (collision-proof!)
//  3. `http.Handler` middleware chaining in declaration order
package functional_options_and_middleware

import (
	"context"
	"errors"
	"net/http"
	"time"
)

type ServerConfig struct {
	Addr    string
	Timeout time.Duration
	MaxBody int64
}

type Option func(*ServerConfig) error

func WithAddr(addr string) Option {
	return func(c *ServerConfig) error {
		if addr == "" {
			return errors.New("addr cannot be empty")
		}
		c.Addr = addr
		return nil
	}
}

func WithTimeout(d time.Duration) Option {
	return func(c *ServerConfig) error {
		if d <= 0 {
			return errors.New("timeout must be > 0")
		}
		c.Timeout = d
		return nil
	}
}

func WithMaxBody(n int64) Option {
	return func(c *ServerConfig) error {
		if n <= 0 {
			return errors.New("maxBody must be > 0")
		}
		c.MaxBody = n
		return nil
	}
}

// NewServerConfig applies defaults (Addr=":8080", Timeout=5s, MaxBody=1<<20),
// then applies each non-nil Option in order.
func NewServerConfig(opts ...Option) (ServerConfig, error) {
	cfg := ServerConfig{
		Addr:    ":8080",
		Timeout: 5 * time.Second,
		MaxBody: 1 << 20,
	}
	for _, opt := range opts {
		if opt == nil {
			continue
		}
		if err := opt(&cfg); err != nil {
			return ServerConfig{}, err
		}
	}
	return cfg, nil
}

type requestIDKey struct{}

// WithRequestID stores id in ctx using an unexported struct key (`requestIDKey{}`).
func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey{}, id)
}

func RequestIDFromContext(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(requestIDKey{}).(string)
	return id, ok && id != ""
}

type Middleware func(http.Handler) http.Handler

// Chain wraps h with middlewares such that middlewares[0] executes FIRST (outermost).
func Chain(h http.Handler, middlewares ...Middleware) http.Handler {
	for i := len(middlewares) - 1; i >= 0; i-- {
		if middlewares[i] != nil {
			h = middlewares[i](h)
		}
	}
	return h
}
