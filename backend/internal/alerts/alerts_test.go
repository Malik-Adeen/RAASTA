package alerts

import (
	"context"
	"sync"
	"testing"
	"time"

	"raasta/internal/events"
)

type fakeRepo struct {
	mu         sync.Mutex
	open       map[string]bool
	byID       map[string]Alert
	snoozed    map[string]bool // order/kind dismissed within the snooze window
	unassigned []string
	overdue    []string
	n          int
}

func (f *fakeRepo) Raise(_ context.Context, orderID, kind, msg string) (Alert, bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.open == nil {
		f.open = map[string]bool{}
	}
	k := orderID + "/" + kind
	if f.open[k] || f.snoozed[k] {
		return Alert{}, false, nil
	}
	f.open[k] = true
	f.n++
	a := Alert{ID: "a" + string(rune('0'+f.n)), OrderID: orderID, Kind: kind, Message: msg, CreatedAt: time.Now()}
	if f.byID == nil {
		f.byID = map[string]Alert{}
	}
	f.byID[a.ID] = a
	return a, true, nil
}
func (f *fakeRepo) List(context.Context, bool, int) ([]Alert, error) { return nil, nil }
func (f *fakeRepo) Resolve(_ context.Context, id string) (Alert, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	a, ok := f.byID[id]
	if !ok {
		return Alert{}, ErrNotFound
	}
	k := a.OrderID + "/" + a.Kind
	delete(f.open, k)
	if f.snoozed == nil {
		f.snoozed = map[string]bool{}
	}
	f.snoozed[k] = true
	return a, nil
}
func (f *fakeRepo) ResolveForOrder(_ context.Context, orderID string, kinds ...string) ([]Alert, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []Alert
	for _, kind := range kinds {
		k := orderID + "/" + kind
		if !f.open[k] {
			continue
		}
		delete(f.open, k)
		for _, a := range f.byID {
			if a.OrderID == orderID && a.Kind == kind {
				out = append(out, a)
			}
		}
	}
	return out, nil
}
func (f *fakeRepo) UnassignedOlderThan(context.Context, time.Duration) ([]string, error) {
	return f.unassigned, nil
}
func (f *fakeRepo) OverdueETA(context.Context) ([]string, error) { return f.overdue, nil }

type fakeBus struct{ got []events.Event }

func (b *fakeBus) Publish(e events.Event) { b.got = append(b.got, e) }

func statusEvt(to, reason string) events.Event {
	return events.Event{Type: events.OrderStatusChanged, OrderID: "o1",
		Payload: events.StatusChangedPayload{OrderID: "o1", From: "out_for_delivery", To: to, Reason: reason}}
}

func TestHandleRaisesAndPublishes(t *testing.T) {
	for _, c := range []struct{ to, kind string }{{"failed", "failed"}, {"returned_to_sender", "returned"}} {
		repo, bus := &fakeRepo{}, &fakeBus{}
		s := NewAlertService(repo, bus)
		s.Handle(statusEvt(c.to, "no one home"))
		if len(bus.got) != 1 {
			t.Fatalf("%s: published %d", c.to, len(bus.got))
		}
		p := bus.got[0].Payload.(events.AlertPayload)
		if bus.got[0].Type != events.AlertRaised || bus.got[0].OrderID != "o1" || p.Kind != c.kind {
			t.Fatalf("%s: bad event %+v", c.to, bus.got[0])
		}
		if c.to == "failed" && p.Message != "Delivery failed: no one home" {
			t.Fatalf("message = %q", p.Message)
		}
	}
}

func TestHandleDedupeAndIgnore(t *testing.T) {
	repo, bus := &fakeRepo{}, &fakeBus{}
	s := NewAlertService(repo, bus)
	s.Handle(statusEvt("failed", "x"))
	s.Handle(statusEvt("failed", "x"))
	s.Handle(statusEvt("delivered", ""))
	s.Handle(events.Event{Type: events.OrderStatusChanged, Payload: "bad"})
	if len(bus.got) != 1 {
		t.Fatalf("published %d, want 1", len(bus.got))
	}
}

func TestSweep(t *testing.T) {
	repo, bus := &fakeRepo{unassigned: []string{"u1"}, overdue: []string{"d1"}}, &fakeBus{}
	s := NewAlertService(repo, bus)
	s.Sweep(context.Background())
	s.Sweep(context.Background()) // deduped
	if len(bus.got) != 2 {
		t.Fatalf("published %d, want 2", len(bus.got))
	}
	kinds := map[string]bool{}
	for _, e := range bus.got {
		kinds[e.Payload.(events.AlertPayload).Kind] = true
	}
	if !kinds["unassigned"] || !kinds["delayed"] {
		t.Fatalf("kinds = %v", kinds)
	}
}

func TestRunStopsOnCancel(t *testing.T) {
	s := NewAlertService(&fakeRepo{}, &fakeBus{})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { s.Run(ctx, time.Millisecond); close(done) }()
	cancel()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Run did not stop")
	}
}

func TestHandleRecoversPanic(t *testing.T) {
	s := NewAlertService(nil, &fakeBus{}) // nil repo panics
	s.Handle(statusEvt("failed", ""))
}

func resolvedEvents(bus *fakeBus) []events.AlertResolvedPayload {
	var out []events.AlertResolvedPayload
	for _, e := range bus.got {
		if e.Type == events.AlertResolved {
			out = append(out, e.Payload.(events.AlertResolvedPayload))
		}
	}
	return out
}

func TestAutoResolveUnassignedOnAssigned(t *testing.T) {
	repo, bus := &fakeRepo{unassigned: []string{"o1"}}, &fakeBus{}
	s := NewAlertService(repo, bus)
	s.Sweep(context.Background())
	s.Handle(events.Event{Type: events.OrderAssigned, OrderID: "o1",
		Payload: events.AssignedPayload{OrderID: "o1", RiderID: "r1", Strategy: "least_loaded"}})
	got := resolvedEvents(bus)
	if len(got) != 1 || got[0].Kind != KindUnassigned || got[0].OrderID != "o1" || got[0].Reason != "auto" {
		t.Fatalf("resolved = %+v", got)
	}
	if bus.got[len(bus.got)-1].Type != events.AlertResolved {
		t.Fatal("alert.resolved not published")
	}
}

func TestAutoResolveDelayedOnDeliveredAndETA(t *testing.T) {
	repo, bus := &fakeRepo{overdue: []string{"o1"}}, &fakeBus{}
	s := NewAlertService(repo, bus)
	s.Sweep(context.Background())
	// ETA still in the past: stays open.
	s.Handle(events.Event{Type: events.OrderETAChanged, OrderID: "o1",
		Payload: events.ETAPayload{OrderID: "o1", EtaAt: time.Now().Add(-time.Minute)}})
	if len(resolvedEvents(bus)) != 0 {
		t.Fatal("resolved on a past ETA")
	}
	s.Handle(events.Event{Type: events.OrderETAChanged, OrderID: "o1",
		Payload: events.ETAPayload{OrderID: "o1", EtaAt: time.Now().Add(10 * time.Minute)}})
	if got := resolvedEvents(bus); len(got) != 1 || got[0].Kind != KindDelayed {
		t.Fatalf("eta resolve = %+v", got)
	}

	repo, bus = &fakeRepo{overdue: []string{"o1"}}, &fakeBus{}
	s = NewAlertService(repo, bus)
	s.Sweep(context.Background())
	s.Handle(statusEvt("delivered", ""))
	if got := resolvedEvents(bus); len(got) != 1 || got[0].Kind != KindDelayed || got[0].Reason != "auto" {
		t.Fatalf("delivered resolve = %+v", got)
	}
}

func TestAutoResolveFailedOnReschedule(t *testing.T) {
	for _, to := range []string{"rescheduled", "returned_to_sender", "cancelled"} {
		repo, bus := &fakeRepo{}, &fakeBus{}
		s := NewAlertService(repo, bus)
		s.Handle(statusEvt("failed", "no one home"))
		s.Handle(statusEvt(to, ""))
		got := resolvedEvents(bus)
		if len(got) != 1 || got[0].Kind != KindFailed {
			t.Fatalf("%s: resolved = %+v", to, got)
		}
	}
}

func TestReturnedAlertStaysOpen(t *testing.T) {
	repo, bus := &fakeRepo{}, &fakeBus{}
	s := NewAlertService(repo, bus)
	s.Handle(statusEvt("returned_to_sender", "refused"))
	s.Handle(statusEvt("cancelled", ""))
	if len(resolvedEvents(bus)) != 0 {
		t.Fatal("returned alert was auto-resolved")
	}
}

func TestDismissSnoozesSweep(t *testing.T) {
	repo, bus := &fakeRepo{unassigned: []string{"o1"}}, &fakeBus{}
	s := NewAlertService(repo, bus)
	s.Sweep(context.Background())
	id := bus.got[0].Payload.(events.AlertPayload).AlertID
	if err := s.Resolve(context.Background(), id); err != nil {
		t.Fatal(err)
	}
	if got := resolvedEvents(bus); len(got) != 1 || got[0].Reason != "dismissed" {
		t.Fatalf("dismiss event = %+v", got)
	}
	n := len(bus.got)
	s.Sweep(context.Background())
	if len(bus.got) != n {
		t.Fatal("sweep re-raised a dismissed alert inside the snooze window")
	}
	if err := s.Resolve(context.Background(), "nope"); err != ErrNotFound {
		t.Fatalf("missing alert: %v", err)
	}
}
