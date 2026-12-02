package generics_basics_and_constraints

import "testing"

type UserID int64

func TestGenericsConstraintsAndDataStructures(t *testing.T) {
	if SumSigned([]UserID{10, 20, 30}) != 60 {
		t.Fatalf("SumSigned failed")
	}
	if Clamp(15, 0, 10) != 10 || Clamp("a", "b", "z") != "b" {
		t.Fatalf("Clamp failed")
	}

	var st Stack[string]
	if _, ok := st.Pop(); ok {
		t.Fatalf("empty Pop should be false")
	}
	st.Push("one")
	st.Push("two")
	v, ok := st.Pop()
	if !ok || v != "two" || st.Len() != 1 {
		t.Fatalf("Pop got (%q, %v), len=%d", v, ok, st.Len())
	}

	a := NewSet("go", "rust")
	b := NewSet("rust", "zig")
	u := a.Union(b)
	if u.Len() != 3 || !u.Has("go") || !u.Has("rust") || !u.Has("zig") {
		t.Fatalf("Set.Union failed: len=%d", u.Len())
	}
}
