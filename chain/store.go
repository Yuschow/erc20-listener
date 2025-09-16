package chain

import (
	"sync"
)

type EventStore struct {
	mu     sync.RWMutex
	events []TransferEvent
	limit  int
}

func NewEventStore(limit int) *EventStore {
	return &EventStore{limit: limit}
}

func (s *EventStore) Add(ev TransferEvent) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.events = append(s.events, ev)
	// 简单裁剪
	if s.limit > 0 && len(s.events) > s.limit {
		s.events = s.events[len(s.events)-s.limit:]
	}
}

func (s *EventStore) List() []TransferEvent {
	s.mu.RLock()
	defer s.mu.RUnlock()
	// 浅拷贝
	out := make([]TransferEvent, len(s.events))
	copy(out, s.events)
	return out
}
