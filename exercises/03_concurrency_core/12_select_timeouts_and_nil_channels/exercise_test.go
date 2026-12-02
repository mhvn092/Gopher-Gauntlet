package select_timeouts_and_nil_channels

import (
	"context"
	"slices"
	"testing"
	"time"
)

func TestMergeTwoAsymmetricClose(t *testing.T) {
	a := make(chan int)
	b := make(chan int)

	go func() {
		a <- 1
		close(a) // closes long before b!
	}()
	go func() {
		time.Sleep(30 * time.Millisecond)
		b <- 2
		b <- 3
		close(b)
	}()

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	var got []int
	for v := range MergeTwo(ctx, a, b) {
		got = append(got, v)
	}
	slices.Sort(got)
	if !slices.Equal(got, []int{1, 2, 3}) {
		t.Fatalf("MergeTwo got %v, want [1 2 3]", got)
	}
}

func TestRecvWithTimeout(t *testing.T) {
	ch := make(chan string, 1)
	ch <- "ok"
	if v, ok := RecvWithTimeout(context.Background(), ch, 50*time.Millisecond); !ok || v != "ok" {
		t.Fatalf("got (%q, %v), want (\"ok\", true)", v, ok)
	}

	empty := make(chan string)
	if v, ok := RecvWithTimeout(context.Background(), empty, 15*time.Millisecond); ok || v != "" {
		t.Fatalf("expected timeout, got (%q, %v)", v, ok)
	}

	closed := make(chan string)
	close(closed)
	if v, ok := RecvWithTimeout(context.Background(), closed, 50*time.Millisecond); ok || v != "" {
		t.Fatalf("expected false on closed channel, got (%q, %v)", v, ok)
	}
}
