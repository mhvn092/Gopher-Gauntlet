package sync_pool_and_zero_alloc

import (
	"strings"
	"sync"
	"testing"
)

func TestFormatterConcurrentNoLeakOrCrossTalk(t *testing.T) {
	f := NewFormatter(256)

	// Trigger an oversized buffer (>256B) first
	big := strings.Repeat("x", 1024)
	gotBig := f.FormatPairs([][2]string{{"big", big}})
	if gotBig != "big="+big {
		t.Fatalf("unexpected big result len=%d", len(gotBig))
	}

	var wg sync.WaitGroup
	for g := range 16 {
		wg.Go(func() {
			for i := range 100 {
				want := "a=1;b=" + string(rune('A'+(g+i)%26))
				got := f.FormatPairs([][2]string{{"a", "1"}, {"b", string(rune('A' + (g+i)%26))}})
				if got != want {
					t.Errorf("cross-talk: got %q, want %q", got, want)
				}
			}
		})
	}
	wg.Wait()
}
