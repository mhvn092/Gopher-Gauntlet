package pub_sub_fanout_slow_consumer

import (
	"slices"
	"sync"
	"testing"
)

func TestBrokerSlowConsumerPolicies(t *testing.T) {
	b := NewBroker[int]()
	defer b.Close()

	fastCh, _ := b.Subscribe("events", 10, DropNewest)
	dropNewCh, _ := b.Subscribe("events", 2, DropNewest)
	dropOldCh, _ := b.Subscribe("events", 2, DropOldest)

	for i := 1; i <= 4; i++ {
		b.Publish("events", i)
	}

	var fast, dn, do []int
	for range 4 {
		fast = append(fast, <-fastCh)
	}
	for range 2 {
		dn = append(dn, <-dropNewCh)
		do = append(do, <-dropOldCh)
	}

	if !slices.Equal(fast, []int{1, 2, 3, 4}) {
		t.Fatalf("fast got %v, want [1 2 3 4]", fast)
	}
	if !slices.Equal(dn, []int{1, 2}) {
		t.Fatalf("DropNewest got %v, want [1 2]", dn)
	}
	if !slices.Equal(do, []int{3, 4}) {
		t.Fatalf("DropOldest got %v, want [3 4]", do)
	}
}

func TestBrokerConcurrentPublishUnsubscribeNoPanic(t *testing.T) {
	b := NewBroker[int]()
	var wg sync.WaitGroup

	for range 6 {
		wg.Go(func() {
			for i := range 200 {
				b.Publish("hot", i)
			}
		})
	}

	for range 6 {
		wg.Go(func() {
			for range 40 {
				ch, unsub := b.Subscribe("hot", 2, DropOldest)
				select {
				case <-ch:
				default:
				}
				unsub()
			}
		})
	}

	wg.Wait()
	b.Close()
}
