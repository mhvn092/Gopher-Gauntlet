// Package errors_and_panics covers sentinel errors, `%w` wrapping,
// `errors.Is`, `errors.As`, `errors.Join`, and `recover()` panic boundaries.
package errors_and_panics

import (
	"errors"
	"fmt"
)

var (
	ErrNotFound     = errors.New("not found")
	ErrUnauthorized = errors.New("unauthorized")
)

type StatusError struct {
	Code int
	Msg  string
}

func (e *StatusError) Error() string {
	return fmt.Sprintf("status %d: %s", e.Code, e.Msg)
}

// WrapStatus wraps inner with *StatusError so BOTH errors.Is(err, inner) and errors.As(err, &se) match.
func WrapStatus(code int, msg string, inner error) error {
	// TODO: wrap &StatusError{Code: code, Msg: msg} and inner together
	return nil
}

// RunAll executes every non-nil fn and returns errors.Join(errs...).
func RunAll(fns []func() error) error {
	// TODO: run all non-nil fns and join errors
	return nil
}

// SafeCall catches panics in fn and returns them as errors (preserving error panics via %w).
func SafeCall(fn func() error) (err error) {
	// TODO: defer recover() and assign error to named return `err`
	return nil
}
