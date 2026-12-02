// Package reflection_and_struct_tags covers reflect.TypeOf/ValueOf, struct tag parsing,
// setting exported fields via reflection, and generic struct validation.
package reflection_and_struct_tags

import (
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

var ErrNotStructPtr = errors.New("dst must be a non-nil pointer to struct")

// BindEnv populates exported string, int, and bool fields of `dst` (a pointer to struct)
// from `lookup(envName)` using the `env:"VAR_NAME"` struct tag.
func BindEnv(dst any, lookup func(string) (string, bool)) error {
	rv := reflect.ValueOf(dst)
	if rv.Kind() != reflect.Pointer || rv.IsNil() || rv.Elem().Kind() != reflect.Struct {
		return ErrNotStructPtr
	}
	sv := rv.Elem()
	st := sv.Type()
	for i := range st.NumField() {
		ft := st.Field(i)
		fv := sv.Field(i)
		if !fv.CanSet() {
			continue
		}
		key, ok := ft.Tag.Lookup("env")
		if !ok || key == "" {
			continue
		}
		raw, found := lookup(key)
		if !found {
			continue
		}
		switch fv.Kind() {
		case reflect.String:
			fv.SetString(raw)
		case reflect.Int, reflect.Int64:
			n, err := strconv.ParseInt(raw, 10, 64)
			if err != nil {
				return fmt.Errorf("field %s: %w", ft.Name, err)
			}
			fv.SetInt(n)
		case reflect.Bool:
			b, err := strconv.ParseBool(raw)
			if err != nil {
				return fmt.Errorf("field %s: %w", ft.Name, err)
			}
			fv.SetBool(b)
		default:
			return fmt.Errorf("field %s: unsupported kind %s", ft.Name, fv.Kind())
		}
	}
	return nil
}

// ValidateRequired checks fields tagged `validate:"required"`:
// string must be non-empty, int/int64 must be != 0, pointer must be non-nil.
func ValidateRequired(v any) error {
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Pointer {
		if rv.IsNil() {
			return ErrNotStructPtr
		}
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Struct {
		return ErrNotStructPtr
	}
	rt := rv.Type()
	var errs []error
	for i := range rt.NumField() {
		ft := rt.Field(i)
		tag, ok := ft.Tag.Lookup("validate")
		if !ok {
			continue
		}
		if !slicesContains(strings.Split(tag, ","), "required") {
			continue
		}
		fv := rv.Field(i)
		if fv.IsZero() {
			errs = append(errs, fmt.Errorf("field %s is required", ft.Name))
		}
	}
	return errors.Join(errs...)
}

func slicesContains(xs []string, target string) bool {
	for _, x := range xs {
		if strings.TrimSpace(x) == target {
			return true
		}
	}
	return false
}
