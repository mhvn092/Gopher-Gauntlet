package copy_by_value_and_cond

import (
	"sync"
	"sync/atomic"
	"testing"
)

func TestSafeBoxConcurrent(t *testing.T) {
	var box SafeBox[int]
	var wg sync.WaitGroup
	for g := range 8 {
		wg.Go(func() {
			for i := range 100 {
				box.Set(g*100 + i)
				_ = box.Get()
			}
		})
	}
	wg.Wait()
}

func TestBoundedQueueMultiProducerConsumer(t *testing.T) {
	q := NewBoundedQueue[int](4)
	const producers = 4
	const perProducer = 200

	var pwg sync.WaitGroup
	for p := range producers {
		pwg.Go(func() {
			for i := range perProducer {
				if !q.Push(p*1000 + i) {
					t.Errorf("Push returned false unexpectedly")
				}
			}
		})
	}

	var count atomic.Int64
	var cwg sync.WaitGroup
	for range 4 {
		cwg.Go(func() {
			for {
				_, ok := q.Pop()
				if !ok {
					return
				}
				count.Add(1)
			}
		})
	}

	pwg.Wait()
	q.Close()
	cwg.Wait()

	if count.Load() != producers*perProducer {
		t.Fatalf("consumed %d items, want %d", count.Load(), producers*perProducer)
	}
	if q.Push(1) {
		t.Fatalf("Push on closed queue must return false")
	}
}
