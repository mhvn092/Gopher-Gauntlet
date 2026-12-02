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
		{-5, "negative"}, {0, "zero"}, {1, "small"}, {10, "small"},
		{11, "medium"}, {100, "medium"}, {101, "large"},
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
	want := []string{"1", "2", "Fizz", "4", "Buzz", "Fizz", "7", "8", "Fizz", "Buzz", "11", "Fizz", "13", "14", "FizzBuzz"}
	if got := FizzBuzz(15); !slices.Equal(got, want) {
		t.Fatalf("FizzBuzz(15) = %v, want %v", got, want)
	}
}

func TestFindFirstCoordsAndClosures(t *testing.T) {
	grid := [][]int{{1, 2, 3}, {4, 5, 5}, {6, 7, 8}}
	r, c, ok := FindFirstCoords(grid, 5)
	if !ok || r != 1 || c != 1 {
		t.Fatalf("FindFirstCoords = (%d, %d, %v), want (1, 1, true)", r, c, ok)
	}
	r, c, ok = FindFirstCoords(grid, 99)
	if ok || r != -1 || c != -1 {
		t.Fatalf("missing target got (%d, %d, %v)", r, c, ok)
	}
	fns := MakeClosures(5)
	for i, fn := range fns {
		if fn() != i {
			t.Fatalf("fns[%d]() = %d", i, fn())
		}
	}
}
