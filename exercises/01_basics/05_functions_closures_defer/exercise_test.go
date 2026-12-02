package functions_closures_defer

import (
	"errors"
	"slices"
	"testing"
)

func TestSumAll(t *testing.T) {
	if SumAll() != 0 {
		t.Fatalf("SumAll() != 0")
	}
	xs := []int{1, 2, 3, 4}
	if got := SumAll(xs...); got != 10 {
		t.Fatalf("SumAll(1..4) = %d, want 10", got)
	}
}

func TestNewAccumulator(t *testing.T) {
	a := NewAccumulator(10)
	b := NewAccumulator(0)
	if a(5) != 15 || a(-2) != 13 {
		t.Fatalf("accumulator a returned unexpected sequence")
	}
	if b(1) != 1 || a(0) != 13 {
		t.Fatalf("accumulators should hold independent state")
	}
}

func TestTraceOrder(t *testing.T) {
	want := []string{"enter", "body", "exit-2", "exit-1"}
	got := TraceOrder()
	if !slices.Equal(got, want) {
		t.Fatalf("TraceOrder() = %v, want %v", got, want)
	}
}

func TestWrapOnError(t *testing.T) {
	sentinel := errors.New("boom")
	if err := WrapOnError("op", func() error { return nil }); err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	err := WrapOnError("load config", func() error { return sentinel })
	if !errors.Is(err, sentinel) {
		t.Fatalf("expected wrapped sentinel error, got %v", err)
	}
	if err.Error() != "load config: boom" {
		t.Fatalf("got %q, want %q", err.Error(), "load config: boom")
	}
}
