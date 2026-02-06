package service

import (
	"sync"

	"com.tomerab1.mclawdog/internal/models"
)

type LogBroker struct {
	mu          sync.RWMutex
	subscribers map[string]map[chan models.LogEntry]struct{}
}

func NewLogBroker() *LogBroker {
	return &LogBroker{
		subscribers: make(map[string]map[chan models.LogEntry]struct{}),
	}
}

func (b *LogBroker) Subscribe(sessionID string) chan models.LogEntry {
	b.mu.Lock()
	defer b.mu.Unlock()

	ch := make(chan models.LogEntry, 64)
	if b.subscribers[sessionID] == nil {
		b.subscribers[sessionID] = make(map[chan models.LogEntry]struct{})
	}
	b.subscribers[sessionID][ch] = struct{}{}

	return ch
}

func (b *LogBroker) Unsubscribe(sessionID string, ch chan models.LogEntry) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if subs, ok := b.subscribers[sessionID]; ok {
		delete(subs, ch)
		if len(subs) == 0 {
			delete(b.subscribers, sessionID)
		}
	}
	close(ch)
}

func (b *LogBroker) Publish(sessionID string, entry models.LogEntry) {
	b.mu.RLock()
	defer b.mu.RUnlock()

	subs, ok := b.subscribers[sessionID]
	if !ok {
		return
	}

	for ch := range subs {
		select {
		case ch <- entry:
		default:
			// Drop if subscriber channel is full
		}
	}
}
