// Package pub_sub_fanout_slow_consumer builds an in-memory Pub/Sub broker where:
//   - Slow or stuck subscribers NEVER block `Publish` or fast subscribers.
//   - Supports `DropNewest` (drop incoming message when buffer full) and
//     `DropOldest` (evict oldest buffered message to make room for newest).
//   - Concurrent `Publish`, `Subscribe`, `Unsubscribe`, and `Close` NEVER panic
//     with "send on closed channel" and pass `-race`!
package pub_sub_fanout_slow_consumer

import (
	"sync"
	"sync/atomic"
)

type Policy int

const (
	DropNewest Policy = iota
	DropOldest
)

type subscriber[T any] struct {
	id     uint64
	topic  string
	policy Policy
	mu     sync.Mutex
	closed bool
	ch     chan T
}

func (s *subscriber[T]) tryDeliver(msg T) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return false
	}
	if s.policy == DropNewest {
		select {
		case s.ch <- msg:
			return true
		default:
			return false
		}
	}
	// DropOldest
	for {
		select {
		case s.ch <- msg:
			return true
		default:
			select {
			case <-s.ch:
			default:
			}
		}
	}
}

func (s *subscriber[T]) close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.closed {
		s.closed = true
		close(s.ch)
	}
}

type Broker[T any] struct {
	mu     sync.RWMutex
	closed bool
	nextID atomic.Uint64
	subs   map[string]map[uint64]*subscriber[T]
}

func NewBroker[T any]() *Broker[T] {
	return &Broker[T]{
		subs: make(map[string]map[uint64]*subscriber[T]),
	}
}

func (b *Broker[T]) Subscribe(topic string, bufSize int, policy Policy) (<-chan T, func()) {
	if bufSize <= 0 {
		bufSize = 1
	}
	id := b.nextID.Add(1)
	sub := &subscriber[T]{
		id:     id,
		topic:  topic,
		policy: policy,
		ch:     make(chan T, bufSize),
	}

	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		sub.close()
		return sub.ch, func() {}
	}
	if b.subs[topic] == nil {
		b.subs[topic] = make(map[uint64]*subscriber[T])
	}
	b.subs[topic][id] = sub
	b.mu.Unlock()

	var once sync.Once
	unsub := func() {
		once.Do(func() {
			b.mu.Lock()
			if topicSubs, ok := b.subs[topic]; ok {
				delete(topicSubs, id)
				if len(topicSubs) == 0 {
					delete(b.subs, topic)
				}
			}
			b.mu.Unlock()
			sub.close()
		})
	}
	return sub.ch, unsub
}

func (b *Broker[T]) Publish(topic string, msg T) (delivered int, dropped int) {
	b.mu.RLock()
	if b.closed {
		b.mu.RUnlock()
		return 0, 0
	}
	topicSubs := b.subs[topic]
	snapshot := make([]*subscriber[T], 0, len(topicSubs))
	for _, s := range topicSubs {
		snapshot = append(snapshot, s)
	}
	b.mu.RUnlock()

	for _, s := range snapshot {
		if s.tryDeliver(msg) {
			delivered++
		} else {
			dropped++
		}
	}
	return delivered, dropped
}

func (b *Broker[T]) Close() {
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		return
	}
	b.closed = true
	var all []*subscriber[T]
	for _, m := range b.subs {
		for _, s := range m {
			all = append(all, s)
		}
	}
	b.subs = nil
	b.mu.Unlock()

	for _, s := range all {
		s.close()
	}
}
