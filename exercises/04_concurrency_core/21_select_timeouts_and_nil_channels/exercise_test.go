package select_timeouts_and_nil_channels

import (
	"context"
	"slices"
	"testing"
	"time"
)

func TestMergeTwoAndRecvTimeout(t *testing.T) {
	a := make(chan int)
	b := make(chan int)
	go func() { a <- 1; close(a) }()
	go func() { time.Sleep(25 * time.Millisecond); b <- 2; b <- 3; close(b) }()

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	var got []int
	for v := range MergeTwo(ctx, a, b) {
		got = append(got, v)
	}
	slices.Sort(got)
	if !slices.Equal(got, []int{1, 2, 3}) {
		t.Fatalf("MergeTwo got %v", got)
	}

	ch := make(chan string, 1)
	ch <- "ok"
	if v, ok := RecvWithTimeout(context.Background(), ch, 50*time.Millisecond); !ok || v != "ok" {
		t.Fatalf("RecvWithTimeout got (%q, %v)", v, ok)
	}
	if _, ok := RecvWithTimeout(context.Background(), make(chan string), 15*time.Millisecond); ok {
		t.Fatalf("expected timeout")
	}
}
