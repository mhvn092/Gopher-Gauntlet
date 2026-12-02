// Package typed_nil_and_interface_equality covers three subtle interface traps:
//  1. Returning a typed-nil `*ValidationError` as `error` produces a NON-NIL interface!
//  2. Comparing `any(a) == any(b)` PANICS at runtime if both dynamic types are
//     uncomparable (e.g. slices, maps, funcs)!
//  3. Pointer receivers only belong to `*T`'s method set, not `T`'s!
package typed_nil_and_interface_equality

import "fmt"

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("invalid %s: %s", e.Field, e.Message)
}

// ValidateUsername checks that name is 3..20 chars and contains no spaces.
// Must return untyped `nil` when valid (NEVER a typed-nil `*ValidationError`),
// or `*ValidationError` when invalid.
func ValidateUsername(name string) error {
	// TODO: validate length (3..20) and no spaces; return untyped nil when valid
	return &ValidationError{Field: "username", Message: "not implemented"}
}

// SafeEqual compares two `any` values WITHOUT panicking when either holds an
// uncomparable dynamic type like `[]int`, `map[string]int`, or `func()`.
// Hint: check nil, compare reflect.TypeOf, use `==` if Type.Comparable(), else `reflect.DeepEqual`.
func SafeEqual(a, b any) bool {
	// TODO: safely compare a and b without panicking on slices/maps/funcs
	return false
}
