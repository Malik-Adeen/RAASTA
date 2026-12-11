package audit

import (
	"context"
	"errors"
	"sync"
	"testing"

	"raasta/internal/events"
)

type fakeWriter struct {
	mu  sync.Mutex
	got []events.Event
	err error
}

func (f *fakeWriter) InsertEvent(_ context.Context, e events.Event) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.got = append(f.got, e)
	return f.err
}

func TestAuditThroughBus(t *testing.T) {
	w := &fakeWriter{}
	bus := events.NewBus(8)
	a := New(w)
	bus.Subscribe(events.OrderCreated, a)
	bus.Subscribe(events.RiderLocation, a)
	bus.Publish(events.Event{Type: events.OrderCreated, OrderID: "o1"})
	bus.Publish(events.Event{Type: events.RiderLocation})
	bus.Publish(events.Event{Type: events.AlertRaised}) // not subscribed
	bus.Close()
	// Each subscription has its own goroutine, so cross-topic order is not defined.
	seen := map[events.EventType]bool{}
	for _, e := range w.got {
		seen[e.Type] = true
	}
	if len(w.got) != 2 || !seen[events.OrderCreated] || !seen[events.RiderLocation] {
		t.Fatalf("got %+v", w.got)
	}
}

func TestAuditWriterErrorDoesNotPanic(t *testing.T) {
	w := &fakeWriter{err: errors.New("db down")}
	bus := events.NewBus(1)
	bus.Subscribe(events.OrderCreated, New(w))
	bus.Publish(events.Event{Type: events.OrderCreated})
	bus.Publish(events.Event{Type: events.OrderCreated})
	bus.Close()
	if len(w.got) != 2 {
		t.Fatalf("got %d", len(w.got))
	}
}
