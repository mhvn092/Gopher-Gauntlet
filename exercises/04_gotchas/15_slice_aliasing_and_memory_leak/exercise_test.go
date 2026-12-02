package slice_aliasing_and_memory_leak

import (
	"runtime"
	"slices"
	"testing"
	"weak"
)

type BigBlob struct {
	Payload [4096]byte
}

func TestSplitAndAppendDoesNotMutateParent(t *testing.T) {
	parent := []int{10, 20, 30, 40}
	got := SplitAndAppend(parent, 2, 999)
	if !slices.Equal(got, []int{10, 20, 999}) {
		t.Fatalf("got %v, want [10 20 999]", got)
	}
	if !slices.Equal(parent, []int{10, 20, 30, 40}) {
		t.Fatalf("parent mutated to %v", parent)
	}
}

func TestCopyTailWindowReleasesBackingArray(t *testing.T) {
	var tail []byte
	var wp weak.Pointer[byte]

	func() {
		huge := make([]byte, 1<<20) // 1 MiB
		huge[len(huge)-2] = 'O'
		huge[len(huge)-1] = 'K'
		wp = weak.Make(&huge[0])
		tail = CopyTailWindow(huge, 2)
	}()

	for range 5 {
		runtime.GC()
	}
	if string(tail) != "OK" {
		t.Fatalf("tail = %q, want OK", tail)
	}
	if wp.Value() != nil {
		t.Fatalf("huge backing array was retained in memory instead of being garbage collected")
	}
}

func TestRemovePtrAtZerosTrailingSlot(t *testing.T) {
	b1 := &BigBlob{}
	b2 := &BigBlob{}
	b3 := &BigBlob{}
	wp := weak.Make(b2)

	s := []*BigBlob{b1, b2, b3}
	s = RemovePtrAt(s, 1)
	b2 = nil

	if len(s) != 2 || s[0] != b1 || s[1] != b3 {
		t.Fatalf("unexpected remaining slice: %v", s)
	}

	// Inspect the full capacity backing array directly: slot 2 must be nil!
	fullCap := s[:cap(s)]
	if fullCap[2] != nil {
		t.Fatalf("vacated trailing slot in backing array was NOT zeroed — memory leak!")
	}

	for range 5 {
		runtime.GC()
	}
	if wp.Value() != nil {
		t.Fatalf("removed BigBlob was still pinned in memory")
	}
	runtime.KeepAlive(s)
}
