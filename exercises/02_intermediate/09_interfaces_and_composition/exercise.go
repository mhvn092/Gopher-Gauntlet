// Package interfaces_and_composition covers implicit interface satisfaction,
// composed interfaces, safe type assertions, type switches, and fmt.Stringer.
package interfaces_and_composition

import (
	"fmt"
	"io"
)

type Resetter interface {
	Reset()
}

// ReadResetter composes io.Reader and Resetter.
type ReadResetter interface {
	io.Reader
	Resetter
}

type Shape interface {
	Area() float64
}

type Rect struct{ W, H float64 }

func (r Rect) Area() float64  { return r.W * r.H }
func (r Rect) String() string { return fmt.Sprintf("Rect(%.1fx%.1f)", r.W, r.H) }

type Circle struct{ R float64 }

func (c Circle) Area() float64  { return 3.141592653589793 * c.R * c.R }
func (c Circle) String() string { return fmt.Sprintf("Circle(r=%.1f)", c.R) }

// TotalArea sums Area() for every Shape in shapes.
func TotalArea(shapes []Shape) float64 {
	total := 0.0
	for _, s := range shapes {
		if s != nil {
			total += s.Area()
		}
	}
	return total
}

// ResetIfSupported checks via type assertion whether r implements Resetter
// and calls Reset() if so, returning true. Otherwise returns false.
func ResetIfSupported(r io.Reader) bool {
	if rr, ok := r.(Resetter); ok {
		rr.Reset()
		return true
	}
	return false
}

// FormatAny uses a type switch:
//   - nil -> "nil"
//   - fmt.Stringer -> v.String()
//   - int -> fmt.Sprintf("int:%d", v)
//   - string -> fmt.Sprintf("str:%q", v)
//   - default -> fmt.Sprintf("other:%T", v)
func FormatAny(v any) string {
	if v == nil {
		return "nil"
	}
	switch x := v.(type) {
	case fmt.Stringer:
		return x.String()
	case int:
		return fmt.Sprintf("int:%d", x)
	case string:
		return fmt.Sprintf("str:%q", x)
	default:
		return fmt.Sprintf("other:%T", x)
	}
}
