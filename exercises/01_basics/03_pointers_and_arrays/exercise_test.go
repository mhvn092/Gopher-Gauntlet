package pointers_and_arrays

import "testing"

func TestSwapAndClampPointers(t *testing.T) {
	SwapInts(nil, nil)
	ClampPtr(nil, 0, 10)

	x, y := 10, 25
	SwapInts(&x, &y)
	if x != 25 || y != 10 {
		t.Fatalf("SwapInts got x=%d y=%d, want 25, 10", x, y)
	}
	SwapInts(&x, nil) // no-op when one is nil
	if x != 25 {
		t.Fatalf("x mutated on nil partner")
	}

	ClampPtr(&x, 0, 20)
	ClampPtr(&y, 15, 20)
	if x != 20 || y != 15 {
		t.Fatalf("ClampPtr got x=%d y=%d, want 20, 15", x, y)
	}
}

func TestArrayValueVsPointer(t *testing.T) {
	orig := [4]int{1, 2, 3, 4}
	out := IncrementArrayCopy(orig, 10)
	if orig != [4]int{1, 2, 3, 4} {
		t.Fatalf("orig mutated: %v", orig)
	}
	if out != [4]int{11, 12, 13, 14} {
		t.Fatalf("out = %v", out)
	}

	RotateArrayInPlace(nil)
	RotateArrayInPlace(&orig)
	if orig != [4]int{4, 1, 2, 3} {
		t.Fatalf("RotateArrayInPlace got %v, want [4 1 2 3]", orig)
	}
}
