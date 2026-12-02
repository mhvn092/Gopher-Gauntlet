package maps_deep_dive

import (
	"slices"
	"testing"
)

func TestIntersectSets(t *testing.T) {
	got := IntersectSets([]string{"go", "rust", "go", "zig"}, []string{"zig", "c", "go", "zig"})
	if !slices.Equal(got, []string{"go", "zig"}) {
		t.Fatalf("IntersectSets = %v, want [go zig]", got)
	}
	if IntersectSets(nil, []string{"a"}) != nil {
		t.Fatalf("expected nil on empty")
	}
}

func TestTallyByCategoryAndFormat(t *testing.T) {
	tally := TallyByCategory([][2]string{
		{"fruit", "apple"},
		{"veg", "carrot"},
		{"fruit", "apple"},
		{"fruit", "pear"},
	})
	if tally["fruit"]["apple"] != 2 || tally["fruit"]["pear"] != 1 || tally["veg"]["carrot"] != 1 {
		t.Fatalf("unexpected tally: %v", tally)
	}
	if got := FormatSorted(tally["fruit"]); got != "apple=2, pear=1" {
		t.Fatalf("FormatSorted = %q", got)
	}
	if FormatSorted(nil) != "" {
		t.Fatalf("FormatSorted(nil) should be empty")
	}
}

func TestInvertUnique(t *testing.T) {
	inv := InvertUnique(map[string]int{"b": 1, "a": 1, "c": 2})
	if !slices.Equal(inv[1], []string{"a", "b"}) || !slices.Equal(inv[2], []string{"c"}) {
		t.Fatalf("InvertUnique = %v", inv)
	}
}
