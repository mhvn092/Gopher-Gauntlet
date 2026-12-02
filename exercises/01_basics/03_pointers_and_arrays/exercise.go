// Package pointers_and_arrays refreshes Go pointers (`&`, `*`, nil safety)
// and fixed-size arrays `[N]T` (value semantics).
package pointers_and_arrays

// SwapInts swaps the values pointed to by a and b in-place.
// Must safely do nothing if either pointer is nil.
func SwapInts(a, b *int) {
	// TODO: guard nil pointers and swap *a and *b
}

// ClampPtr clamps *p into [minVal, maxVal]. Does nothing if p is nil.
func ClampPtr(p *int, minVal, maxVal int) {
	// TODO: guard nil pointer and clamp *p
}

// IncrementArrayCopy receives a fixed-size [4]int by VALUE, adds delta to every
// element, and returns the modified copy without affecting the caller's array.
func IncrementArrayCopy(arr [4]int, delta int) [4]int {
	// TODO: increment each element of arr and return it
	return [4]int{}
}

// RotateArrayInPlace rotates a fixed-size [4]int right by 1 via a pointer `*[4]int`.
// E.g. [1, 2, 3, 4] -> [4, 1, 2, 3]. Guard against nil pointer.
func RotateArrayInPlace(arr *[4]int) {
	// TODO: guard nil pointer and rotate elements right by 1
}
