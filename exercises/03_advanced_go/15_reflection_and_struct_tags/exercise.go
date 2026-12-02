// Package reflection_and_struct_tags covers reflect.TypeOf/ValueOf, struct tag parsing,
// setting exported fields via reflection, and generic struct validation.
package reflection_and_struct_tags

import "errors"

var ErrNotStructPtr = errors.New("dst must be a non-nil pointer to struct")

// BindEnv populates exported string, int, and bool fields of `dst` (a pointer to struct)
// from `lookup(envName)` using the `env:"VAR_NAME"` struct tag.
// Returns ErrNotStructPtr if dst is not a non-nil pointer to a struct.
func BindEnv(dst any, lookup func(string) (string, bool)) error {
	// TODO: inspect fields with reflect, look up `env` tag, parse & set string/int/bool
	return nil
}

// ValidateRequired checks fields tagged `validate:"required"`:
// rejects zero-value fields (empty string, 0 int, nil ptr) and returns joined errors.
func ValidateRequired(v any) error {
	// TODO: inspect struct (or pointer to struct) fields and check `validate:"required"`
	return nil
}
