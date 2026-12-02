package control_flow_and_loops

import (
	"slices"
	"testing"
)

func TestClassifyNumber(t *testing.T) {
	cases := []struct {
		in   int
		want string
	}{
		{-5, "negative"},
		{0, "zero"},
		{1, "small"},
		{10, "small"},
		{11, "medium"},
		{100, "medium"},
		{101, "large"},
	}
	for _, tc := range cases {
		if got := ClassifyNumber(tc.in); got != tc.want {
			t.Errorf("ClassifyNumber(%d) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestFizzBuzz(t *testing.T) {
	if got := FizzBuzz(0); len(got) != 0 {
		t.Fatalf("FizzBuzz(0) len = %d, want 0", len(got))
	}
	want := []string{
		"1", "2", "Fizz", "4", "Buzz",
		"Fizz", "7", "8", "Fizz", "Buzz",
		"11", "Fizz", "13", "14", "FizzBuzz",
	}
	got := FizzBuzz(15)
	if !slices.Equal(got, want) {
		t.Fatalf("FizzBuzz(15) = %v, want %v", got, want)
	}
}

func TestParsePositiveInt(t *testing.T) {
	cases := []struct {
		s    string
		want int
		ok   bool
	}{
		{"42", 42, true},
		{"0", 0, false},
		{"-7", 0, false},
		{"abc", 0, false},
		{"", 0, false},
	}
	for _, tc := range cases {
		got, ok := ParsePositiveInt(tc.s)
		if got != tc.want || ok != tc.ok {
			t.Errorf("ParsePositiveInt(%q) = (%d, %v), want (%d, %v)", tc.s, got, ok, tc.want, tc.ok)
		}
	}
}

func TestMakeClosures(t *testing.T) {
	fns := MakeClosures(5)
	if len(fns) != 5 {
		t.Fatalf("len = %d, want 5", len(fns))
	}
	for i, fn := range fns {
		if got := fn(); got != i {
			t.Fatalf("fns[%d]() = %d, want %d", i, got, i)
		}
	}
}
