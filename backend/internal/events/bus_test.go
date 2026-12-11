package events

import (
	"sync"
	"sync/atomic"
	"testing"
)

type collector struct {
	mu  sync.Mutex
	got []Event
}

func (c *collector) Handle(e Event) {
	c.mu.Lock()
	c.got = append(c.got, e)
	c.mu.Unlock()
}

func (c *collector) events() []Event {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]Event(nil), c.got...)
}

func TestFanOut(t *testing.T) {
	b := NewBus(8)
	c1, c2 := &collector{}, &collector{}
	b.Subscribe(OrderCreated, c1)
	b.Subscribe(OrderCreated, c2)
	b.Publish(Event{Type: OrderCreated, OrderID: "o1"})
	b.Close()
	for i, c := range []*collector{c1, c2} {
		got := c.events()
		if len(got) != 1 || got[0].OrderID != "o1" {
			t.Fatalf("subscriber %d got %v", i, got)
		}
		if got[0].TS.IsZero() {
			t.Fatalf("TS not set")
		}
	}
}

func TestNoDeliveryToOtherTopics(t *testing.T) {
	b := NewBus(8)
	c := &collector{}
	b.Subscribe(OrderAssigned, c)
	b.Publish(Event{Type: OrderCreated})
	b.Close()
	if n := len(c.events()); n != 0 {
		t.Fatalf("got %d events, want 0", n)
	}
}

func TestPerSubscriberOrdering(t *testing.T) {
	b := NewBus(4) // small buffer exercises back-pressure
	c := &collector{}
	b.Subscribe(RiderLocation, c)
	for i := 0; i < 1000; i++ {
		b.Publish(Event{Type: RiderLocation, Payload: i})
	}
	b.Close()
	got := c.events()
	if len(got) != 1000 {
		t.Fatalf("got %d events", len(got))
	}
	for i, e := range got {
		if e.Payload.(int) != i {
			t.Fatalf("out of order at %d: %v", i, e.Payload)
		}
	}
}

func TestPanicRecovery(t *testing.T) {
	b := NewBus(8)
	c := &collector{}
	b.Subscribe(AlertRaised, HandlerFunc(func(e Event) {
		if e.Payload == "boom" {
			panic("boom")
		}
		c.Handle(e)
	}))
	b.Publish(Event{Type: AlertRaised, Payload: "boom"})
	b.Publish(Event{Type: AlertRaised, Payload: "ok"})
	b.Close()
	got := c.events()
	if len(got) != 1 || got[0].Payload != "ok" {
		t.Fatalf("got %v", got)
	}
}

func TestCloseDrains(t *testing.T) {
	b := NewBus(100)
	var n atomic.Int64
	b.Subscribe(OrderCreated, HandlerFunc(func(Event) { n.Add(1) }))
	b.Subscribe(OrderCreated, HandlerFunc(func(Event) { n.Add(1) }))
	for i := 0; i < 100; i++ {
		b.Publish(Event{Type: OrderCreated})
	}
	b.Close()
	if n.Load() != 200 {
		t.Fatalf("delivered %d, want 200", n.Load())
	}
}

func TestPublishAfterClose(t *testing.T) {
	b := NewBus(1)
	c := &collector{}
	b.Subscribe(OrderCreated, c)
	b.Close()
	b.Publish(Event{Type: OrderCreated})
	b.Subscribe(OrderCreated, c)
	b.Close()
	if len(c.events()) != 0 {
		t.Fatal("event delivered after close")
	}
}

func TestConcurrentPublish(t *testing.T) {
	b := NewBus(16)
	var n atomic.Int64
	b.Subscribe(OrderStatusChanged, HandlerFunc(func(Event) { n.Add(1) }))
	var wg sync.WaitGroup
	for g := 0; g < 10; g++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := 0; i < 100; i++ {
				b.Publish(Event{Type: OrderStatusChanged})
			}
		}()
	}
	wg.Wait()
	b.Close()
	if n.Load() != 1000 {
		t.Fatalf("delivered %d, want 1000", n.Load())
	}
}
