package slice_aliasing_and_memory_leaks

import (
	"runtime"
	"slices"
	"testing"
	"weak"
)

type BigBlob struct {
	Payload [4096]byte
}

func TestSplitAndAppendNoParentMutation(t *testing.T) {
	parent := []int{10, 20, 30, 40}
	got := SplitAndAppend(parent, 2, 999)
	if !slices.Equal(got, []int{10, 20, 999}) || !slices.Equal(parent, []int{10, 20, 30, 40}) {
		t.Fatalf("got=%v parent=%v", got, parent)
	}
}

func TestCopyTailWindowAndRemovePtrAtGC(t *testing.T) {
	var tail []byte
	var wp weak.Pointer[byte]
	func() {
		huge := make([]byte, 1<<20)
		huge[len(huge)-2], huge[len(huge)-1] = 'O', 'K'
		wp = weak.Make(&huge[0])
		tail = CopyTailWindow(huge, 2)
	}()
	for range 5 {
		runtime.GC()
	}
	if string(tail) != "OK" || wp.Value() != nil {
		t.Fatalf("tail=%q wp=%v (backing array leaked!)", tail, wp.Value())
	}

	b1, b2, b3 := &BigBlob{}, &BigBlob{}, &BigBlob{}
	wpBlob := weak.Make(b2)
	s := []*BigBlob{b1, b2, b3}
	s = RemovePtrAt(s, 1)
	b2 = nil
	if full := s[:cap(s)]; full[2] != nil {
		t.Fatalf("vacated trailing slot not zeroed!")
	}
	for range 5 {
		runtime.GC()
	}
	if wpBlob.Value() != nil {
		t.Fatalf("removed BigBlob still pinned in memory")
	}
	runtime.KeepAlive(s)
}
