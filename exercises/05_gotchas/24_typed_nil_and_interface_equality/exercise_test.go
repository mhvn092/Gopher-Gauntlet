package typed_nil_and_interface_equality

import "testing"

func TestValidateUsernameNoTypedNil(t *testing.T) {
	if err := ValidateUsername("alice"); err != nil {
		t.Fatalf("got non-nil interface (%T): %v", err, err)
	}
	if err := ValidateUsername("ab"); err == nil {
		t.Fatalf("expected error for short name")
	}
	if err := ValidateUsername("bad name"); err == nil {
		t.Fatalf("expected error for space")
	}
}

func TestSafeEqualNeverPanicsOnUncomparable(t *testing.T) {
	if !SafeEqual([]int{1, 2}, []int{1, 2}) {
		t.Fatalf("equal slices should be true")
	}
	if SafeEqual([]int{1, 2}, []int{1, 3}) {
		t.Fatalf("different slices should be false")
	}
	if !SafeEqual(map[string]int{"a": 1}, map[string]int{"a": 1}) {
		t.Fatalf("equal maps should be true")
	}
	if SafeEqual(42, "42") {
		t.Fatalf("different types should be false")
	}
	if !SafeEqual(nil, nil) || SafeEqual(nil, 1) {
		t.Fatalf("nil equality failed")
	}
}
