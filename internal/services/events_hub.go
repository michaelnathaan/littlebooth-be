package services

import (
	"sync"
	"time"
)

type Event struct {
	Type    string      `json:"type"`
	Payload interface{} `json:"payload"`
}

type subscriber struct {
	ch chan Event
}

type EventsHub struct {
	mu     sync.RWMutex
	rooms  map[string]map[*subscriber]struct{} // booth_id → subscribers
	closed chan struct{}
}

func NewEventsHub() *EventsHub {
	return &EventsHub{rooms: map[string]map[*subscriber]struct{}{}, closed: make(chan struct{})}
}

func (h *EventsHub) Subscribe(room string) (*subscriber, <-chan Event, func()) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := h.rooms[room]; !ok {
		h.rooms[room] = map[*subscriber]struct{}{}
	}
	s := &subscriber{ch: make(chan Event, 8)}
	h.rooms[room][s] = struct{}{}
	cancel := func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		if subs, ok := h.rooms[room]; ok {
			if _, ok2 := subs[s]; ok2 {
				delete(subs, s)
				close(s.ch)
			}
		}
	}
	return s, s.ch, cancel
}

func (h *EventsHub) Publish(room string, e Event) {
	h.mu.RLock()
	subs := h.rooms[room]
	h.mu.RUnlock()
	for s := range subs {
		select {
		case s.ch <- e:
		default:
		}
	}
}

func (h *EventsHub) Heartbeat(room string) {
	// optional: push keepalive pings
	h.Publish(room, Event{Type: "ping", Payload: time.Now().Unix()})
}
