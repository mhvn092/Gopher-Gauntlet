package pub_sub_fanout_slow_consumer

import (
	"slices"
	"sync"
	"testing"
)

func TestBrokerPoliciesAndRaceHammer(t *testing.T) {
	b := NewBroker[int]()
	fast, _ := b.Subscribe("ev", 10, DropNewest)
	dn, _ := b.Subscribe("ev", 2, DropNewest)
	do, _ := b.Subscribe("ev", 2, DropOldest)
	for i := 1; i <= 4; i++ {
		b.Publish("ev", i)
	}
	var fOut, dnOut, doOut []int
	for range 4 {
		fOut = append(fOut, <-fast)
	}
	for range 2 {
		dnOut = append(dnOut, <-dn)
		doOut = append(doOut, <-do)
	}
	if !slices.Equal(fOut, []int{1, 2, 3, 4}) || !slices.Equal(dnOut, []int{1, 2}) || !slices.Equal(doOut, []int{3, 4}) {
		t.Fatalf("fast=%v dn=%v do=%v", fOut, dnOut, doOut)
	}

	var wg sync.WaitGroup
	for range 6 {
		wg.Go(func() {
			for i := range 150 {
				b.Publish("hot", i)
			}
		})
		wg.Go(func() {
			for range 30 {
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
