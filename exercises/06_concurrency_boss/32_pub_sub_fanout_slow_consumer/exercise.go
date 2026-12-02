// Package pub_sub_fanout_slow_consumer builds an in-memory Pub/Sub broker where
// slow consumers never stall Publish, supporting DropNewest & DropOldest policies.
package pub_sub_fanout_slow_consumer

import "sync"

type Policy int

const (
	DropNewest Policy = iota
	DropOldest
)

type Broker[T any] struct {
	mu sync.RWMutex
	// TODO: store closed flag, nextID, and map[topic]map[subID]*subscriber[T]
}

func NewBroker[T any]() *Broker[T] {
	// TODO: initialize Broker
	return &Broker[T]{}
}

func (b *Broker[T]) Subscribe(topic string, bufSize int, policy Policy) (<-chan T, func()) {
	// TODO: register buffered subscriber and return (ch, idempotent unsub)
	ch := make(chan T)
	close(ch)
	return ch, func() {}
}

func (b *Broker[T]) Publish(topic string, msg T) (delivered int, dropped int) {
	// TODO: snapshot subscribers under RLock, deliver non-blockingly using Policy
	return 0, 0
}

func (b *Broker[T]) Close() {
	// TODO: mark closed and safely close all subscriber channels without send-on-closed panics
}
