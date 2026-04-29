package session

import "sync"

type StreamHub struct {
	mu      sync.RWMutex
	clients map[chan Event]struct{}
}

func NewStreamHub() *StreamHub {
	return &StreamHub{
		clients: make(map[chan Event]struct{}),
	}
}

func (h *StreamHub) Subscribe() chan Event {
	h.mu.Lock()
	defer h.mu.Unlock()
	ch := make(chan Event, 128)
	h.clients[ch] = struct{}{}
	return ch
}

func (h *StreamHub) Unsubscribe(ch chan Event) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, exists := h.clients[ch]; exists {
		delete(h.clients, ch)
		close(ch)
	}
}

func (h *StreamHub) Publish(event Event) {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for ch := range h.clients {
		select {
		case ch <- event:
		default:
			// English: Drop event for slow consumer to avoid global blocking.
			// 中文: 对慢消费端丢弃事件，避免阻塞全局发布链路。
		}
	}
}
