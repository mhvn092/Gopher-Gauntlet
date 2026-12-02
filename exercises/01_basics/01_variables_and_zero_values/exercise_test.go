package variables_and_zero_values

import "testing"

func TestZeroValues(t *testing.T) {
	got := ZeroValues()
	want := `i=0 s="" b=false ptr=nil`
	if got != want {
		t.Fatalf("ZeroValues() = %q, want %q", got, want)
	}
}

func TestSwap(t *testing.T) {
	a, b := Swap("first", "second")
	if a != "second" || b != "first" {
		t.Fatalf("Swap(\"first\", \"second\") = (%q, %q), want (\"second\", \"first\")", a, b)
	}
}

func TestPermIotaBitmask(t *testing.T) {
	if PermRead != 1 || PermWrite != 2 || PermExec != 4 {
		t.Fatalf("unexpected perm bits: Read=%d Write=%d Exec=%d (want 1, 2, 4)", PermRead, PermWrite, PermExec)
	}

	var p Perm
	p = Grant(p, PermRead|PermWrite)
	if !HasPerm(p, PermRead) || !HasPerm(p, PermWrite) || !HasPerm(p, PermRead|PermWrite) {
		t.Fatalf("expected Read|Write to be set, got %03b", p)
	}
	if HasPerm(p, PermExec) {
		t.Fatalf("expected PermExec not to be set, got %03b", p)
	}

	p = Grant(p, PermExec)
	p = Revoke(p, PermWrite)
	if !HasPerm(p, PermRead|PermExec) || HasPerm(p, PermWrite) {
		t.Fatalf("expected Read|Exec without Write, got %03b", p)
	}
}
