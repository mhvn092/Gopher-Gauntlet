// Package interfaces_and_composition covers implicit interface satisfaction,
// composed interfaces, safe type assertions, type switches, and fmt.Stringer.
package interfaces_and_composition

import "io"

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

func (r Rect) Area() float64 {
	// TODO: return W * H
	return 0
}

func (r Rect) String() string {
	// TODO: return "Rect(<W>x<H>)" with %.1f formatting
	return ""
}

type Circle struct{ R float64 }

func (c Circle) Area() float64 {
	// TODO: return pi * R * R
	return 0
}

func (c Circle) String() string {
	// TODO: return "Circle(r=<R>)" with %.1f formatting
	return ""
}

// TotalArea sums Area() for every non-nil Shape in shapes.
func TotalArea(shapes []Shape) float64 {
	// TODO: sum non-nil shape areas
	return 0
}

// ResetIfSupported checks via type assertion whether r implements Resetter
// and calls Reset() if so, returning true. Otherwise returns false.
func ResetIfSupported(r io.Reader) bool {
	// TODO: type-assert r to Resetter
	return false
}

// FormatAny uses a type switch:
//   - nil -> "nil"
//   - fmt.Stringer -> v.String()
//   - int -> fmt.Sprintf("int:%d", v)
//   - string -> fmt.Sprintf("str:%q", v)
//   - default -> fmt.Sprintf("other:%T", v)
func FormatAny(v any) string {
	// TODO: implement type switch
	return ""
}
