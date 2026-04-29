package session

import (
	"context"
	"errors"
	"sync/atomic"
)

var ErrBusFull = errors.New("event queue is full")

type Bus struct {
	ch        chan Event
	published atomic.Int64
	dropped   atomic.Int64
}

func NewBus(size int) *Bus {
	return &Bus{ch: make(chan Event, size)}
}

func (b *Bus) Publish(event Event) error {
	select {
	case b.ch <- event:
		b.published.Add(1)
		return nil
	default:
		b.dropped.Add(1)
		return ErrBusFull
	}
}

func (b *Bus) Consume(ctx context.Context, handler func(Event)) {
	for {
		select {
		case <-ctx.Done():
			return
		case event := <-b.ch:
			handler(event)
		}
	}
}

func (b *Bus) Len() int {
	return len(b.ch)
}

func (b *Bus) Snapshot() map[string]int64 {
	return map[string]int64{
		"queueLen":  int64(len(b.ch)),
		"published": b.published.Load(),
		"dropped":   b.dropped.Load(),
	}
}
