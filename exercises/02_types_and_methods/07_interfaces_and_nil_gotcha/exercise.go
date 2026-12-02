// Package interfaces_and_nil_gotcha teaches implicit interfaces, type switches,
// and one of Go's most famous gotchas: the Typed-Nil Interface!
//
// Gotcha refresher:
//   An interface value holds TWO words: (type, value).
//   `var p *ValidationError = nil`
//   `var err error = p`  <-- `err` holds (*ValidationError, nil)
//   `err == nil` is FALSE because its dynamic type is non-nil!
package interfaces_and_nil_gotcha

import "fmt"

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	return fmt.Sprintf("invalid %s: %s", e.Field, e.Message)
}

// ValidateUsername checks that name is 3..20 chars and contains no spaces.
//
// BUG-PRONE TRAP: Do NOT declare `var verr *ValidationError` and `return verr`!
// If valid, you MUST return untyped `nil` so `err == nil` is true!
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

// Shape is an implicit interface satisfied by any type with Area() float64.
type Shape interface {
	Area() float64
}

type Rect struct{ W, H float64 }

func (r Rect) Area() float64 { return r.W * r.H }

type Circle struct{ R float64 }

func (c Circle) Area() float64 { return 3.141592653589793 * c.R * c.R }

// DescribeAny uses a type switch to format values:
//   - int: "int:<n>"
//   - string: "str:<s?>" (specifically fmt.Sprintf("str:%q", v))
//   - Shape: fmt.Sprintf("area:%.2f", v.Area())
//   - nil: "nil"
//   - anything else: fmt.Sprintf("other:%T", v)
func DescribeAny(v any) string {
	if v == nil {
		return "nil"
	}
	switch x := v.(type) {
	case int:
		return fmt.Sprintf("int:%d", x)
	case string:
		return fmt.Sprintf("str:%q", x)
	case Shape:
		return fmt.Sprintf("area:%.2f", x.Area())
	default:
		return fmt.Sprintf("other:%T", x)
	}
}
