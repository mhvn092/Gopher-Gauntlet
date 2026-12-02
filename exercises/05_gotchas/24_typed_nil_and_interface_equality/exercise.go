// Package typed_nil_and_interface_equality covers three subtle interface traps:
//  1. Returning a typed-nil `*ValidationError` as `error` produces a NON-NIL interface!
//  2. Comparing `any(a) == any(b)` PANICS at runtime if both dynamic types are
//     uncomparable (e.g. slices, maps, funcs)!
//  3. Pointer receivers only belong to `*T`'s method set, not `T`'s!
package typed_nil_and_interface_equality

import (
	"fmt"
	"reflect"
)

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("invalid %s: %s", e.Field, e.Message)
}

// ValidateUsername returns untyped `nil` when valid (3..20 chars, no spaces),
// or `*ValidationError` otherwise.
func ValidateUsername(name string) error {
	if len(name) < 3 || len(name) > 20 {
		return &ValidationError{Field: "username", Message: "length must be 3..20"}
	}
	for _, r := range name {
		if r == ' ' {
			return &ValidationError{Field: "username", Message: "cannot contain spaces"}
		}
	}
	return nil
}

// SafeEqual compares two `any` values WITHOUT panicking when either holds an
// uncomparable dynamic type like `[]int`, `map[string]int`, or `func()`.
// If comparable, use `==`; if uncomparable, return `reflect.DeepEqual(a, b)`.
func SafeEqual(a, b any) bool {
	if a == nil || b == nil {
		return a == b
	}
	ta, tb := reflect.TypeOf(a), reflect.TypeOf(b)
	if ta != tb {
		return false
	}
	if ta.Comparable() {
		return a == b
	}
	return reflect.DeepEqual(a, b)
}
