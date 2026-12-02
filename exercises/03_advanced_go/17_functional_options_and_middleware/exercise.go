// Package functional_options_and_middleware covers three hallmark idiomatic Go patterns:
//  1. Functional Options (`Option func(*Config) error`) with defaults & validation
//  2. Unexported typed `context.WithValue` keys (collision-proof!)
//  3. `http.Handler` middleware chaining in declaration order
package functional_options_and_middleware

import (
	"context"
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
	// TODO: validate non-empty addr and set c.Addr
	return nil
}

func WithTimeout(d time.Duration) Option {
	// TODO: validate d > 0 and set c.Timeout
	return nil
}

func WithMaxBody(n int64) Option {
	// TODO: validate n > 0 and set c.MaxBody
	return nil
}

// NewServerConfig applies defaults (Addr=":8080", Timeout=5s, MaxBody=1<<20),
// then applies each non-nil Option in order.
func NewServerConfig(opts ...Option) (ServerConfig, error) {
	// TODO: initialize defaults and run options
	return ServerConfig{}, nil
}

// WithRequestID stores id in ctx using an unexported struct key (`type requestIDKey struct{}`).
func WithRequestID(ctx context.Context, id string) context.Context {
	// TODO: store id under unexported struct key
	return ctx
}

func RequestIDFromContext(ctx context.Context) (string, bool) {
	// TODO: retrieve id using the unexported struct key
	return "", false
}

type Middleware func(http.Handler) http.Handler

// Chain wraps h with middlewares such that middlewares[0] executes FIRST (outermost).
func Chain(h http.Handler, middlewares ...Middleware) http.Handler {
	// TODO: wrap h in reverse order of middlewares
	return h
}
