package defer_closure_and_eval_traps

import (
	"fmt"
	"slices"
	"testing"
)

type fakeRes struct {
	id     int
	onExit func()
}

func (f *fakeRes) ReadAll() string { return fmt.Sprintf("item-%d", f.id) }
func (f *fakeRes) Close() error    { f.onExit(); return nil }

func TestProcessAllInOrderAndMeasureFinalStatus(t *testing.T) {
	openCount := 0
	got, err := ProcessAllInOrder(4, func(i int) (Resource, error) {
		openCount++
		if openCount > 1 {
			return nil, fmt.Errorf("leaked FD at i=%d", i)
		}
		return &fakeRes{id: i, onExit: func() { openCount-- }}, nil
	})
	if err != nil || !slices.Equal(got, []string{"item-0", "item-1", "item-2", "item-3"}) {
		t.Fatalf("got=%v err=%v", got, err)
	}

	var recorded string
	MeasureFinalStatus(func(s string) { recorded = s }, func(st *string) { *st = "committed" })
	if recorded != "committed" {
		t.Fatalf("recorded=%q, want committed", recorded)
	}
}
