package assignment

import (
	"context"
	"errors"
	"math"
	"reflect"
	"testing"

	"raasta/internal/geo"
	"raasta/internal/order"
	"raasta/internal/rider"
)

type fakeGeo struct{}

func (fakeGeo) Geocode(context.Context, string) (geo.Point, error) { return geo.Point{}, nil }
func (fakeGeo) Route(context.Context, geo.Point, geo.Point) (geo.Route, error) {
	return geo.Route{}, nil
}
func (fakeGeo) Distance(a, b geo.Point) float64 { return math.Hypot(a.Lat-b.Lat, a.Lng-b.Lng) }

func pos(lat, lng float64) (*float64, *float64) { return &lat, &lng }

func rd(id string, load int, zone string, lat, lng float64) rider.Rider {
	r := rider.Rider{ID: id, Active: true, Load: load, Zone: zone}
	if lat != 0 || lng != 0 {
		r.LastLat, r.LastLng = pos(lat, lng)
	}
	return r
}

func ord(zone string) *order.Order {
	o := order.NewOrder()
	o.Zone = zone
	o.Pickup = order.Location{Lat: 10, Lng: 10}
	return o
}

func runPick(t *testing.T, s Strategy, o *order.Order, riders []rider.Rider, want string) {
	t.Helper()
	got, err := s.Pick(o, riders)
	if want == "" {
		if !errors.Is(err, ErrNoRider) {
			t.Fatalf("err = %v, want ErrNoRider", err)
		}
		return
	}
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != want {
		t.Fatalf("picked %s, want %s", got.ID, want)
	}
}

func TestNearest(t *testing.T) {
	inactive := rd("near-inactive", 0, "", 10, 10)
	inactive.Active = false
	tests := []struct {
		name   string
		riders []rider.Rider
		want   string
	}{
		{"closest wins", []rider.Rider{rd("far", 0, "", 20, 20), rd("close", 5, "", 11, 11)}, "close"},
		{"tie lower load", []rider.Rider{rd("a", 3, "", 11, 10), rd("b", 1, "", 9, 10)}, "b"},
		{"tie same load lower id", []rider.Rider{rd("b", 1, "", 11, 10), rd("a", 1, "", 9, 10)}, "a"},
		{"skip inactive", []rider.Rider{inactive, rd("ok", 0, "", 30, 30)}, "ok"},
		{"skip overloaded", []rider.Rider{rd("full", MaxLoad, "", 10, 11), rd("ok", 0, "", 30, 30)}, "ok"},
		{"skip no position", []rider.Rider{rd("nopos", 0, "", 0, 0), rd("ok", 2, "", 30, 30)}, "ok"},
		{"none positioned", []rider.Rider{rd("nopos", 0, "", 0, 0)}, ""},
		{"empty", nil, ""},
	}
	s := NewNearestStrategy(fakeGeo{})
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) { runPick(t, s, ord(""), tc.riders, tc.want) })
	}
}

func TestLeastLoaded(t *testing.T) {
	off := rd("off", 0, "", 0, 0)
	off.Active = false
	tests := []struct {
		name   string
		riders []rider.Rider
		want   string
	}{
		{"lowest load", []rider.Rider{rd("a", 3, "", 0, 0), rd("b", 1, "", 0, 0)}, "b"},
		{"tie lowest id", []rider.Rider{rd("z", 2, "", 0, 0), rd("m", 2, "", 0, 0)}, "m"},
		{"skip inactive", []rider.Rider{off, rd("x", 4, "", 0, 0)}, "x"},
		{"skip overloaded", []rider.Rider{rd("full", MaxLoad, "", 0, 0), rd("x", 7, "", 0, 0)}, "x"},
		{"all overloaded", []rider.Rider{rd("full", MaxLoad, "", 0, 0)}, ""},
		{"empty", nil, ""},
	}
	s := NewLeastLoadedStrategy()
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) { runPick(t, s, ord(""), tc.riders, tc.want) })
	}
}

func withAreas(r rider.Rider, areas ...string) rider.Rider {
	r.Areas = areas
	return r
}

func TestZoneMultiArea(t *testing.T) {
	off := withAreas(rd("off", 0, "F-7", 0, 0), "F-7", "G-9")
	off.Active = false
	tests := []struct {
		name   string
		zone   string
		riders []rider.Rider
		want   string
	}{
		{"covers neighbouring area", "G-9",
			[]rider.Rider{withAreas(rd("a", 0, "F-7", 0, 0), "F-7", "G-9"), withAreas(rd("b", 0, "I-8", 0, 0), "I-8")}, "a"},
		{"least loaded among covering riders", "G-9",
			[]rider.Rider{withAreas(rd("a", 3, "F-7", 0, 0), "F-7", "G-9"), withAreas(rd("b", 1, "I-8", 0, 0), "I-8", "G-9")}, "b"},
		{"home zone without areas still counts", "F-7", []rider.Rider{rd("a", 0, "F-7", 0, 0)}, "a"},
		{"case-insensitive area", "g-9", []rider.Rider{withAreas(rd("a", 0, "F-7", 0, 0), "F-7", "G-9")}, "a"},
		{"area not covered", "Saddar", []rider.Rider{withAreas(rd("a", 0, "F-7", 0, 0), "F-7", "G-9")}, ""},
		{"covering rider inactive", "G-9", []rider.Rider{off}, ""},
		{"covering rider full", "G-9", []rider.Rider{withAreas(rd("full", MaxLoad, "F-7", 0, 0), "F-7", "G-9")}, ""},
		{"tie lowest id", "G-9",
			[]rider.Rider{withAreas(rd("b", 1, "F-7", 0, 0), "G-9"), withAreas(rd("a", 1, "I-8", 0, 0), "G-9")}, "a"},
	}
	s := NewZoneStrategy()
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) { runPick(t, s, ord(tc.zone), tc.riders, tc.want) })
	}
}

func TestZone(t *testing.T) {
	off := rd("off", 0, "North", 0, 0)
	off.Active = false
	tests := []struct {
		name   string
		zone   string
		riders []rider.Rider
		want   string
	}{
		{"case and trim", " north ", []rider.Rider{rd("a", 2, "NORTH", 0, 0), rd("b", 1, "South", 0, 0)}, "a"},
		{"least loaded in zone", "North", []rider.Rider{rd("a", 3, "North", 0, 0), rd("b", 1, " north", 0, 0)}, "b"},
		{"tie lowest id", "North", []rider.Rider{rd("b", 1, "North", 0, 0), rd("a", 1, "North", 0, 0)}, "a"},
		{"empty order zone", "", []rider.Rider{rd("a", 0, "", 0, 0)}, ""},
		{"blank order zone", "  ", []rider.Rider{rd("a", 0, "", 0, 0)}, ""},
		{"no match", "East", []rider.Rider{rd("a", 0, "North", 0, 0)}, ""},
		{"skip inactive", "North", []rider.Rider{off}, ""},
		{"skip overloaded", "North", []rider.Rider{rd("full", MaxLoad, "North", 0, 0)}, ""},
	}
	s := NewZoneStrategy()
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) { runPick(t, s, ord(tc.zone), tc.riders, tc.want) })
	}
}

type fakeLister struct {
	riders []rider.Rider
	err    error
}

func (f fakeLister) ListAvailable(context.Context) ([]rider.Rider, error) { return f.riders, f.err }

type fakeOrders struct {
	o        *order.Order
	getErr   error
	assigned []string
}

func (f *fakeOrders) Get(context.Context, string) (*order.Order, error) { return f.o, f.getErr }
func (f *fakeOrders) Assign(_ context.Context, oid, rid, strat string) (*order.Order, error) {
	f.assigned = append(f.assigned, oid, rid, strat)
	return f.o, nil
}

func newSvc(riders []rider.Rider, ord *fakeOrders) *AssignmentService {
	return NewAssignmentService(fakeLister{riders: riders}, ord,
		NewNearestStrategy(fakeGeo{}), NewLeastLoadedStrategy(), NewZoneStrategy())
}

func TestAutoAssignHappyPath(t *testing.T) {
	fo := &fakeOrders{o: ord("")}
	svc := newSvc([]rider.Rider{rd("far", 0, "", 20, 20), rd("close", 0, "", 11, 11)}, fo)
	id, err := svc.AutoAssign(context.Background(), "o1", "nearest")
	if err != nil || id != "close" {
		t.Fatalf("id=%q err=%v", id, err)
	}
	if !reflect.DeepEqual(fo.assigned, []string{"o1", "close", "nearest"}) {
		t.Fatalf("assign call = %v", fo.assigned)
	}
}

func TestAutoAssignUnknownStrategy(t *testing.T) {
	fo := &fakeOrders{o: ord("")}
	_, err := newSvc(nil, fo).AutoAssign(context.Background(), "o1", "random")
	if !errors.Is(err, ErrUnknownStrategy) {
		t.Fatalf("err = %v", err)
	}
	if len(fo.assigned) != 0 {
		t.Fatal("assign must not be called")
	}
}

func TestAutoAssignNoRiderLeavesOrderUnassigned(t *testing.T) {
	fo := &fakeOrders{o: ord("")}
	_, err := newSvc([]rider.Rider{rd("full", MaxLoad, "", 1, 1)}, fo).AutoAssign(context.Background(), "o1", "least_loaded")
	if !errors.Is(err, ErrNoRider) {
		t.Fatalf("err = %v", err)
	}
	if len(fo.assigned) != 0 {
		t.Fatal("assign must not be called")
	}
}

func TestAutoAssignPropagatesErrors(t *testing.T) {
	boom := errors.New("boom")
	fo := &fakeOrders{getErr: boom}
	if _, err := newSvc(nil, fo).AutoAssign(context.Background(), "o1", "zone"); !errors.Is(err, boom) {
		t.Fatalf("get err = %v", err)
	}
	svc := NewAssignmentService(fakeLister{err: boom}, &fakeOrders{o: ord("")}, NewZoneStrategy())
	if _, err := svc.AutoAssign(context.Background(), "o1", "zone"); !errors.Is(err, boom) {
		t.Fatalf("list err = %v", err)
	}
}

func TestStrategiesSorted(t *testing.T) {
	got := newSvc(nil, &fakeOrders{}).Strategies()
	if !reflect.DeepEqual(got, []string{"least_loaded", "nearest", "zone"}) {
		t.Fatalf("got %v", got)
	}
}
