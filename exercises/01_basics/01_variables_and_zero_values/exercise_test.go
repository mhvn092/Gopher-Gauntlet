package variables_and_zero_values

import (
	"math"
	"testing"
)

func TestZeroValues(t *testing.T) {
	if got := ZeroValues(); got != `i=0 s="" b=false ptr=nil` {
		t.Fatalf("ZeroValues() = %q, want %q", got, `i=0 s="" b=false ptr=nil`)
	}
}

func TestSafeDivide(t *testing.T) {
	if v, ok := SafeDivide(5, 0); ok || v != 0 {
		t.Fatalf("SafeDivide(5, 0) = (%v, %v), want (0, false)", v, ok)
	}
	v, ok := SafeDivide(7, 2)
	if !ok || math.Abs(v-3.5) > 1e-9 {
		t.Fatalf("SafeDivide(7, 2) = (%v, %v), want (3.5, true)", v, ok)
	}
}

func TestSwapAndPerm(t *testing.T) {
	a, b := Swap("first", "second")
	if a != "second" || b != "first" {
		t.Fatalf("Swap got (%q, %q)", a, b)
	}
	if PermRead != 1 || PermWrite != 2 || PermExec != 4 {
		t.Fatalf("unexpected iota values: %d %d %d", PermRead, PermWrite, PermExec)
	}
	p := Grant(0, PermRead|PermWrite)
	if !HasPerm(p, PermRead|PermWrite) || HasPerm(p, PermExec) {
		t.Fatalf("HasPerm failed: %03b", p)
	}
	p = Revoke(p, PermWrite)
	if HasPerm(p, PermWrite) || !HasPerm(p, PermRead) {
		t.Fatalf("Revoke failed: %03b", p)
	}
}
