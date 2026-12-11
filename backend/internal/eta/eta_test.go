package eta

import (
	"context"
	"testing"
	"time"

	"raasta/internal/events"
	"raasta/internal/geo"
)

type fakeRepo struct {
	status string
	prev   *time.Time
	saved  []time.Time
}

func (f *fakeRepo) Destination(context.Context, string) (geo.Point, string, *time.Time, error) {
	return geo.Point{Lat: 1, Lng: 2}, f.status, f.prev, nil
}
func (f *fakeRepo) SaveETA(_ context.Context, _ string, t time.Time) error {
	f.saved = append(f.saved, t)
	return nil
}

type fakeGeo struct{ min float64 }

func (g fakeGeo) Geocode(context.Context, string) (geo.Point, error) { return geo.Point{}, nil }
func (g fakeGeo) Route(context.Context, geo.Point, geo.Point) (geo.Route, error) {
	return geo.Route{DurationMin: g.min}, nil
}
func (g fakeGeo) Distance(geo.Point, geo.Point) float64 { return 0 }

type fakeBus struct{ got []events.Event }

func (b *fakeBus) Publish(e events.Event) { b.got = append(b.got, e) }

var t0 = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

func setup(status string, prev *time.Time) (*ETAService, *fakeRepo, *fakeBus) {
	r, b := &fakeRepo{status: status, prev: prev}, &fakeBus{}
	s := NewETAService(r, fakeGeo{min: 20}, b)
	s.now = func() time.Time { return t0 }
	return s, r, b
}

func loc(orderID string) events.Event {
	return events.Event{Type: events.RiderLocation, OrderID: orderID,
		Payload: events.LocationPayload{RiderID: "r", Lat: 1, Lng: 1}}
}

func TestPublishesWhenNoPrevious(t *testing.T) {
	s, r, b := setup("in_transit", nil)
	s.Handle(loc("o1"))
	want := t0.Add(20 * time.Minute)
	if len(r.saved) != 1 || !r.saved[0].Equal(want) || len(b.got) != 1 {
		t.Fatalf("saved=%v events=%d", r.saved, len(b.got))
	}
	p := b.got[0].Payload.(events.ETAPayload)
	if b.got[0].Type != events.OrderETAChanged || p.OrderID != "o1" || !p.EtaAt.Equal(want) {
		t.Fatalf("bad event %+v", b.got[0])
	}
}

func TestOrderIDFromPayload(t *testing.T) {
	s, _, b := setup("picked_up", nil)
	s.Handle(events.Event{Type: events.RiderLocation, Payload: events.LocationPayload{OrderID: "o2"}})
	if len(b.got) != 1 || b.got[0].OrderID != "o2" {
		t.Fatalf("events = %+v", b.got)
	}
}

func TestSkips(t *testing.T) {
	near := t0.Add(20*time.Minute + 30*time.Second)
	far := t0.Add(25 * time.Minute)
	cases := []struct {
		name    string
		status  string
		prev    *time.Time
		ev      events.Event
		publish bool
	}{
		{"no order", "in_transit", nil, loc(""), false},
		{"wrong status", "booked", nil, loc("o"), false},
		{"unchanged", "in_transit", &near, loc("o"), false},
		{"changed", "out_for_delivery", &far, loc("o"), true},
	}
	for _, c := range cases {
		s, r, b := setup(c.status, c.prev)
		s.Handle(c.ev)
		if (len(b.got) == 1) != c.publish || (len(r.saved) == 1) != c.publish {
			t.Errorf("%s: events=%d saved=%d", c.name, len(b.got), len(r.saved))
		}
	}
}

func TestHandleRecoversPanic(t *testing.T) {
	s := NewETAService(nil, fakeGeo{}, &fakeBus{})
	s.Handle(loc("o1"))
}
