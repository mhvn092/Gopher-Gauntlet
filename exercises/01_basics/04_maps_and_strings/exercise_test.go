package maps_and_strings

import "testing"

func TestWordCount(t *testing.T) {
	got := WordCount("go go gopher\nrun  go")
	if got["go"] != 3 || got["gopher"] != 1 || got["run"] != 1 || len(got) != 3 {
		t.Fatalf("unexpected WordCount: %v", got)
	}
}

func TestLookupOrDefault(t *testing.T) {
	var nilMap map[string]int
	if v, ok := LookupOrDefault(nilMap, "x", 99); v != 99 || ok {
		t.Fatalf("nil map lookup = (%d, %v), want (99, false)", v, ok)
	}

	m := map[string]int{"zero": 0, "one": 1}
	if v, ok := LookupOrDefault(m, "zero", 99); v != 0 || !ok {
		t.Fatalf("explicit zero value should be found: got (%d, %v)", v, ok)
	}
	if v, ok := LookupOrDefault(m, "missing", 99); v != 99 || ok {
		t.Fatalf("missing key = (%d, %v), want (99, false)", v, ok)
	}
}

func TestFormatSortedMap(t *testing.T) {
	m := map[string]int{"zebra": 3, "alpha": 1, "middle": 2}
	for range 20 {
		if got := FormatSortedMap(m); got != "alpha=1, middle=2, zebra=3" {
			t.Fatalf("FormatSortedMap = %q, want %q", got, "alpha=1, middle=2, zebra=3")
		}
	}
	if got := FormatSortedMap(nil); got != "" {
		t.Fatalf("FormatSortedMap(nil) = %q, want empty", got)
	}
}

func TestReverseRunes(t *testing.T) {
	rev, count := ReverseRunes("Go🚀سلام")
	if count != 7 {
		t.Fatalf("rune count = %d, want 7", count)
	}
	if rev != "مالس🚀oG" {
		t.Fatalf("ReverseRunes = %q, want %q", rev, "مالس🚀oG")
	}
}
