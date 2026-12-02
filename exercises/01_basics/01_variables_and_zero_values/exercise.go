// Package variables_and_zero_values refreshes Go variable declarations,
// zero values, explicit numeric conversions, multiple returns, and iota bitmasks.
package variables_and_zero_values

import "fmt"

// ZeroValues declares zero-valued int, string, bool, and *int variables
// and returns: `i=0 s="" b=false ptr=nil`.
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

// SafeDivide converts integers explicitly to float64 and divides a by b.
// Returns (0, false) if b == 0, otherwise (float64(a)/float64(b), true).
func SafeDivide(a, b int) (float64, bool) {
	if b == 0 {
		return 0, false
	}
	return float64(a) / float64(b), true
}

// Swap returns (b, a).
func Swap(a, b string) (string, string) {
	return b, a
}

// Perm represents Unix-style permission bits using iota (`1 << iota`).
type Perm uint8

const (
	PermRead Perm = 1 << iota
	PermWrite
	PermExec
)

func HasPerm(mask, required Perm) bool { return mask&required == required }
func Grant(mask, add Perm) Perm        { return mask | add }
func Revoke(mask, remove Perm) Perm    { return mask &^ remove }
