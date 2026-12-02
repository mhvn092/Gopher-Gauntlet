package errors_and_panics

import (
	"errors"
	"testing"
)

func TestWrapStatus(t *testing.T) {
	err := WrapStatus(404, "user missing", ErrNotFound)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("errors.Is(err, ErrNotFound) = false; err=%v", err)
	}
	var se *StatusError
	if !errors.As(err, &se) {
		t.Fatalf("errors.As(err, &StatusError) = false; err=%v", err)
	}
	if se.Code != 404 || se.Msg != "user missing" {
		t.Fatalf("unexpected StatusError: %+v", se)
	}
}

func TestRunAll(t *testing.T) {
	if err := RunAll([]func() error{func() error { return nil }, nil}); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	err := RunAll([]func() error{
		func() error { return ErrNotFound },
		func() error { return nil },
		func() error { return ErrUnauthorized },
	})
	if !errors.Is(err, ErrNotFound) || !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("joined error missing expected causes: %v", err)
	}
}

func TestSafeCall(t *testing.T) {
	if err := SafeCall(func() error { return nil }); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
	err := SafeCall(func() error {
		panic(ErrUnauthorized)
	})
	if !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("recovered error panic did not preserve sentinel: %v", err)
	}
	err2 := SafeCall(func() error {
		panic("kaboom")
	})
	if err2 == nil || err2.Error() != "panic: kaboom" {
		t.Fatalf("recovered string panic = %v, want 'panic: kaboom'", err2)
	}
}
