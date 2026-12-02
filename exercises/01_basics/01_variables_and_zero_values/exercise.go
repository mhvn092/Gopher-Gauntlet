// Package variables_and_zero_values refreshes Go variable declarations,
// zero values, explicit numeric conversions, multiple returns, and iota bitmasks.
package variables_and_zero_values

// ZeroValues declares zero-valued int, string, bool, and *int variables
// and returns: `i=0 s="" b=false ptr=nil`.
func ZeroValues() string {
	// TODO: declare var i int, var s string, var b bool, var ptr *int and format them
	return ""
}

// SafeDivide converts integers explicitly to float64 and divides a by b.
// Returns (0, false) if b == 0, otherwise (float64(a)/float64(b), true).
func SafeDivide(a, b int) (float64, bool) {
	// TODO: handle b == 0 and divide using explicit float64 conversions
	return 0, false
}

// Swap returns (b, a).
func Swap(a, b string) (string, string) {
	// TODO: return b, a
	return "", ""
}

// Perm represents Unix-style permission bits using iota (`1 << iota`).
type Perm uint8

const (
	// TODO: define PermRead=1, PermWrite=2, PermExec=4 using `1 << iota`
	PermRead Perm = 0
	PermWrite Perm = 0
	PermExec Perm = 0
)

func HasPerm(mask, required Perm) bool {
	// TODO: return true iff all bits in required are set in mask
	return false
}

func Grant(mask, add Perm) Perm {
	// TODO: enable bits in add
	return 0
}

func Revoke(mask, remove Perm) Perm {
	// TODO: clear bits in remove using &^
	return 0
}
