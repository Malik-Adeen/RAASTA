package events

import (
	"log/slog"
	"sync"
	"time"
)

type subscriber struct {
	ch chan Event
	h  Handler
}

// Bus is the Subject. Each Subscribe call creates one subscriber with its own
// buffered channel and goroutine, so every subscriber sees events in publish
// order.
type Bus struct {
	mu     sync.RWMutex
	subs   map[EventType][]*subscriber
	wg     sync.WaitGroup
	buffer int
	closed bool
}

// NewBus creates a Bus whose per-subscriber queues hold buffer events.
func NewBus(buffer int) *Bus {
	if buffer < 0 {
		buffer = 0
	}
	return &Bus{subs: make(map[EventType][]*subscriber), buffer: buffer}
}

// Subscribe registers h for events of the given topic. No-op after Close.
func (b *Bus) Subscribe(topic EventType, h Handler) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed {
		return
	}
	s := &subscriber{ch: make(chan Event, b.buffer), h: h}
	b.subs[topic] = append(b.subs[topic], s)
	b.wg.Add(1)
	go b.run(s)
}

func (b *Bus) run(s *subscriber) {
	defer b.wg.Done()
	for e := range s.ch {
		b.safeHandle(s, e)
	}
}

func (b *Bus) safeHandle(s *subscriber, e Event) {
	defer func() {
		if r := recover(); r != nil {
			slog.Error("event handler panic", "type", string(e.Type), "panic", r)
		}
	}()
	s.h.Handle(e)
}

// Publish fans e out to every subscriber of e.Type, setting e.TS to now (UTC)
// if zero. Back-pressure: if a subscriber's channel is full, Publish blocks on
// that send until there is room; events are never dropped. It is a no-op after
// Close.
func (b *Bus) Publish(e Event) {
	if e.TS.IsZero() {
		e.TS = time.Now()
	}
	e.TS = e.TS.UTC() // one wire format for every publisher
	// The read lock is held during sends so Close (write lock) cannot close
	// channels while a send is in flight.
	b.mu.RLock()
	defer b.mu.RUnlock()
	if b.closed {
		return
	}
	for _, s := range b.subs[e.Type] {
		s.ch <- e
	}
}

// Close stops accepting events, drains queued events, and waits for all
// subscriber goroutines to finish. Safe to call more than once.
func (b *Bus) Close() {
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		b.wg.Wait()
		return
	}
	b.closed = true
	for _, list := range b.subs {
		for _, s := range list {
			close(s.ch)
		}
	}
	b.mu.Unlock()
	b.wg.Wait()
}
