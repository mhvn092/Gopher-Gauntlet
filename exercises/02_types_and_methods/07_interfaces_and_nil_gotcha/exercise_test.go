package interfaces_and_nil_gotcha

import "testing"

func TestValidateUsernameTypedNilGotcha(t *testing.T) {
	err := ValidateUsername("alice")
	if err != nil {
		t.Fatalf("ValidateUsername(\"alice\") returned non-nil interface (%T): %v — check for typed-nil bug!", err, err)
	}

	if err := ValidateUsername("ab"); err == nil {
		t.Fatalf("expected error for short username")
	} else if _, ok := err.(*ValidationError); !ok {
		t.Fatalf("expected *ValidationError, got %T", err)
	}

	if err := ValidateUsername("bad name"); err == nil {
		t.Fatalf("expected error for username with space")
	}
}

func TestDescribeAny(t *testing.T) {
	cases := []struct {
		in   any
		want string
	}{
		{nil, "nil"},
		{42, "int:42"},
		{"hi", `str:"hi"`},
		{Rect{W: 3, H: 4}, "area:12.00"},
		{Circle{R: 1}, "area:3.14"},
		{true, "other:bool"},
	}
	for _, tc := range cases {
		if got := DescribeAny(tc.in); got != tc.want {
			t.Errorf("DescribeAny(%v) = %q, want %q", tc.in, got, tc.want)
		}
	}
}
