package defer_in_loops_and_eval

import (
	"fmt"
	"slices"
	"testing"
)

type fakeRes struct {
	id     int
	onRead func()
	onExit func()
}

func (f *fakeRes) ReadAll() string {
	f.onRead()
	return fmt.Sprintf("item-%d", f.id)
}

func (f *fakeRes) Close() error {
	f.onExit()
	return nil
}

func TestProcessAllInOrderClosesPerIteration(t *testing.T) {
	openCount := 0
	maxOpen := 0
	got, err := ProcessAllInOrder(5, func(i int) (Resource, error) {
		openCount++
		if openCount > maxOpen {
			maxOpen = openCount
		}
		if openCount > 1 {
			return nil, fmt.Errorf("resource leak at i=%d: %d open simultaneously", i, openCount)
		}
		return &fakeRes{
			id:     i,
			onRead: func() {},
			onExit: func() { openCount-- },
		}, nil
	})
	if err != nil {
		t.Fatalf("ProcessAllInOrder failed: %v", err)
	}
	if maxOpen != 1 {
		t.Fatalf("maxOpen = %d, want 1", maxOpen)
	}
	want := []string{"item-0", "item-1", "item-2", "item-3", "item-4"}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestMeasureFinalStatus(t *testing.T) {
	var recorded string
	MeasureFinalStatus(
		func(s string) { recorded = s },
		func(status *string) { *status = "committed" },
	)
	if recorded != "committed" {
		t.Fatalf("recorded = %q, want \"committed\" (deferred arg evaluated too early?)", recorded)
	}
}
