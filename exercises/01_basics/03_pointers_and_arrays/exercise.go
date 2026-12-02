// Package pointers_and_arrays refreshes Go pointers (`&`, `*`, nil safety)
// and fixed-size arrays `[N]T` (value semantics).
package pointers_and_arrays

// SwapInts swaps the values pointed to by a and b in-place.
// Must safely do nothing if either pointer is nil.
func SwapInts(a, b *int) {
	if a == nil || b == nil {
		return
	}
	*a, *b = *b, *a
}

// ClampPtr clamps *p into [minVal, maxVal]. Does nothing if p is nil.
func ClampPtr(p *int, minVal, maxVal int) {
	if p == nil {
		return
	}
	if *p < minVal {
		*p = minVal
	} else if *p > maxVal {
		*p = maxVal
	}
}

// IncrementArrayCopy receives a fixed-size [4]int by VALUE, adds delta to every
// element, and returns the modified copy without affecting the caller's array.
func IncrementArrayCopy(arr [4]int, delta int) [4]int {
	for i := range arr {
		arr[i] += delta
	}
	return arr
}

// RotateArrayInPlace rotates a fixed-size [4]int right by 1 via a pointer `*[4]int`.
// E.g. [1, 2, 3, 4] -> [4, 1, 2, 3]. Guard against nil pointer.
func RotateArrayInPlace(arr *[4]int) {
	if arr == nil {
		return
	}
	last := arr[3]
	arr[3] = arr[2]
	arr[2] = arr[1]
	arr[1] = arr[0]
	arr[0] = last
}
