package errors_and_panics

import (
	"errors"
	"testing"
)

func TestWrapStatusRunAllSafeCall(t *testing.T) {
	err := WrapStatus(404, "missing", ErrNotFound)
	var se *StatusError
	if !errors.Is(err, ErrNotFound) || !errors.As(err, &se) || se.Code != 404 {
		t.Fatalf("WrapStatus failed: %v", err)
	}

	joined := RunAll([]func() error{
		func() error { return ErrNotFound },
		nil,
		func() error { return ErrUnauthorized },
	})
	if !errors.Is(joined, ErrNotFound) || !errors.Is(joined, ErrUnauthorized) {
		t.Fatalf("RunAll failed: %v", joined)
	}

	if err := SafeCall(func() error { panic(ErrUnauthorized) }); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("SafeCall sentinel failed: %v", err)
	}
	if err := SafeCall(func() error { panic("boom") }); err == nil || err.Error() != "panic: boom" {
		t.Fatalf("SafeCall string failed: %v", err)
	}
}
