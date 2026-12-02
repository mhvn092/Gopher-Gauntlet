package functions_closures_defer

import (
	"errors"
	"slices"
	"strconv"
	"testing"
)

func TestVariadicsClosuresCompose(t *testing.T) {
	if SumAll([]int{1, 2, 3, 4}...) != 10 || SumAll() != 0 {
		t.Fatalf("SumAll failed")
	}
	acc := NewAccumulator(10)
	if acc(5) != 15 || acc(-3) != 12 {
		t.Fatalf("NewAccumulator failed")
	}
	doubleToStr := Compose(strconv.Itoa, func(x int) int { return x * 2 })
	if doubleToStr(21) != "42" {
		t.Fatalf("Compose(21) = %q", doubleToStr(21))
	}
}

func TestTraceAndWrap(t *testing.T) {
	if got := TraceOrder(); !slices.Equal(got, []string{"enter", "body", "exit-2", "exit-1"}) {
		t.Fatalf("TraceOrder = %v", got)
	}
	s := errors.New("boom")
	err := WrapOnError("db", func() error { return s })
	if !errors.Is(err, s) || err.Error() != "db: boom" {
		t.Fatalf("WrapOnError = %v", err)
	}
	if err := WrapOnError("db", func() error { return nil }); err != nil {
		t.Fatalf("expected nil, got %v", err)
	}
}
