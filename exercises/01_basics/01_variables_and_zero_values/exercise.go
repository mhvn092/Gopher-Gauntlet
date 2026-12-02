// Package variables_and_zero_values refreshes Go variable declarations,
// zero values, multiple return values, and iota bitmask constants.
//
// Syntax refresher:
//   - `var x int` declares `x` initialized to its zero value (0).
//   - `x := 42` is short variable declaration (only allowed inside functions).
//   - Zero values: numeric=0, bool=false, string="", pointer/slice/map/func/chan/interface=nil.
//   - `const ( A = 1 << iota; B; C )` generates 1, 2, 4.
package variables_and_zero_values

import "fmt"

// ZeroValues returns a formatted summary of Go's zero values for int, string, bool,
// and a nil *int pointer, formatted as: "i=0 s="" b=false ptr=nil".
func ZeroValues() string {
	var i int
	var s string
	var b bool
	var ptr *int
	ptrStr := "nil"
	if ptr != nil {
		ptrStr = "non-nil"
	}
	return fmt.Sprintf("i=%d s=%q b=%t ptr=%s", i, s, b, ptrStr)
}

// Swap returns (b, a) using Go's multiple return values.
func Swap(a, b string) (string, string) {
	return b, a
}

// Perm represents Unix-style permission bits constructed with iota.
type Perm uint8

const (
	// TODO: Fix these iota definitions on the unsolved branch; here we define Read, Write, Exec as 1, 2, 4.
	PermRead Perm = 1 << iota
	PermWrite
	PermExec
)

// HasPerm reports whether mask includes every bit in required.
func HasPerm(mask, required Perm) bool {
	return mask&required == required
}

// Grant returns a new Perm mask with all bits in add enabled.
func Grant(mask, add Perm) Perm {
	return mask | add
}

// Revoke returns a new Perm mask with all bits in remove cleared.
func Revoke(mask, remove Perm) Perm {
	return mask &^ remove
}
