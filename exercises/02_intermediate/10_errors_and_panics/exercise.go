// Package errors_and_panics covers sentinel errors, `%w` wrapping,
// `errors.Is`, `errors.As`, `errors.Join`, custom `Unwrap() []error`, and `recover()`.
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
	se := &StatusError{Code: code, Msg: msg}
	if inner == nil {
		return se
	}
	return fmt.Errorf("%w: %w", se, inner)
}

// RunAll executes every non-nil fn and returns errors.Join(errs...).
func RunAll(fns []func() error) error {
	var errs []error
	for _, fn := range fns {
		if fn == nil {
			continue
		}
		if err := fn(); err != nil {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}

// SafeCall catches panics in fn and returns them as errors (preserving error panics via %w).
func SafeCall(fn func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			if rErr, ok := r.(error); ok {
				err = fmt.Errorf("panic: %w", rErr)
			} else {
				err = fmt.Errorf("panic: %v", r)
			}
		}
	}()
	return fn()
}
