// Package errors_and_panics covers modern Go error handling:
// sentinel errors, `%w` wrapping, `errors.Is`, `errors.As`, `errors.Join`,
// and turning unexpected panics into structured errors at package boundaries.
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

// WrapStatus wraps inner with a *StatusError so BOTH `errors.Is(err, inner)`
// AND `errors.As(err, &statusErr)` match!
// Hint: fmt.Errorf can wrap multiple errors (`%w ... %w`), or use a custom Unwrap() []error!
func WrapStatus(code int, msg string, inner error) error {
	se := &StatusError{Code: code, Msg: msg}
	if inner == nil {
		return se
	}
	return fmt.Errorf("%w: %w", se, inner)
}

// RunAll executes every non-nil fn in fns, collects all non-nil errors,
// and joins them with errors.Join (returning nil if all succeeded).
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

// SafeCall runs fn and recovers from any panic inside fn, returning it as an error.
// If the recovered value already implements `error`, wrap it with `%w` so `errors.Is`
// still works on panicked sentinel errors! Otherwise format it with fmt.Errorf("panic: %v", r).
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
