package interfaces_and_composition

import (
	"io"
	"math"
	"strings"
	"testing"
)

type resettableReader struct {
	resetCount int
}

func (r *resettableReader) Read(p []byte) (int, error) { return 0, io.EOF }
func (r *resettableReader) Reset()                     { r.resetCount++ }

func TestInterfacesAndComposition(t *testing.T) {
	area := TotalArea([]Shape{Rect{W: 3, H: 4}, nil, Circle{R: 1}})
	if math.Abs(area-(12+math.Pi)) > 1e-6 {
		t.Fatalf("TotalArea = %v", area)
	}

	rr := &resettableReader{}
	var iface ReadResetter = rr
	if !ResetIfSupported(iface) || rr.resetCount != 1 {
		t.Fatalf("ResetIfSupported failed on resettableReader")
	}
	if ResetIfSupported(strings.NewReader("abc")) {
		t.Fatalf("strings.Reader does not implement Resetter")
	}

	if FormatAny(nil) != "nil" ||
		FormatAny(Rect{W: 2, H: 5}) != "Rect(2.0x5.0)" ||
		FormatAny(7) != "int:7" ||
		FormatAny("hi") != `str:"hi"` ||
		FormatAny(true) != "other:bool" {
		t.Fatalf("FormatAny mismatch")
	}
}
