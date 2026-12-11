package order

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"testing"
	"time"

	"raasta/internal/events"
	"raasta/internal/geo"
)

type fakeRepo struct {
	byID       map[string]*Order
	routes     map[string][]geo.Point
	dupCount   int // Create returns ErrDuplicate this many times
	createCall int
	updateCall int
	updateErr  error
	n          int
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{byID: map[string]*Order{}, routes: map[string][]geo.Point{}}
}

func (r *fakeRepo) Create(_ context.Context, o *Order, route []geo.Point) error {
	r.createCall++
	if r.dupCount > 0 {
		r.dupCount--
		return ErrDuplicate
	}
	r.n++
	o.ID = fmt.Sprintf("id-%d", r.n)
	o.CreatedAt = time.Now()
	c := *o
	r.byID[o.ID] = &c
	r.routes[o.ID] = route
	return nil
}

func (r *fakeRepo) Get(_ context.Context, id string) (*Order, error) {
	o, ok := r.byID[id]
	if !ok {
		return nil, ErrNotFound
	}
	c := *o
	return &c, nil
}

func (r *fakeRepo) GetByTrackingID(_ context.Context, tid string) (*Order, error) {
	for _, o := range r.byID {
		if o.TrackingID == tid {
			c := *o
			return &c, nil
		}
	}
	return nil, ErrNotFound
}

func (r *fakeRepo) UpdateState(_ context.Context, o *Order, from Status) error {
	r.updateCall++
	if r.updateErr != nil {
		return r.updateErr
	}
	cur := r.byID[o.ID]
	if cur.Status() != from {
		return ErrConflict
	}
	c := *o
	r.byID[o.ID] = &c
	return nil
}

func (r *fakeRepo) List(context.Context, ListFilter) ([]*Order, int, error) { return nil, 0, nil }
func (r *fakeRepo) Route(_ context.Context, id string) ([]geo.Point, error) {
	return r.routes[id], nil
}
func (r *fakeRepo) Timeline(context.Context, string) ([]TimelineEntry, error) { return nil, nil }

type fakeQuoter struct{}

func (fakeQuoter) Quote(context.Context, QuoteRequest) (Quote, error) {
	return Quote{PricePKR: 450, DistanceKm: 5}, nil
}

type fakeGeo struct {
	geocodeErr error
	geocoded   int
}

func (g *fakeGeo) Geocode(context.Context, string) (geo.Point, error) {
	g.geocoded++
	if g.geocodeErr != nil {
		return geo.Point{}, g.geocodeErr
	}
	return geo.Point{Lat: 33.7, Lng: 73.0}, nil
}
func (g *fakeGeo) Route(_ context.Context, a, b geo.Point) (geo.Route, error) {
	return geo.Route{Points: []geo.Point{a, b}, DistanceKm: 5}, nil
}
func (g *fakeGeo) Distance(geo.Point, geo.Point) float64 { return 5 }

type recorder struct{ evs []events.Event }

func (r *recorder) Publish(e events.Event) { r.evs = append(r.evs, e) }

type fixture struct {
	svc  *OrderService
	repo *fakeRepo
	geo  *fakeGeo
	bus  *recorder
}

func newFixture() *fixture {
	f := &fixture{repo: newFakeRepo(), geo: &fakeGeo{}, bus: &recorder{}}
	f.svc = NewOrderService(f.repo, fakeQuoter{}, f.geo, f.bus, func(p geo.Point) string {
		if p.Lat > 33 {
			return "G-10"
		}
		return "F-7"
	})
	return f
}

func validReq() BookRequest {
	return BookRequest{
		CustomerID:  "cust-1",
		Sender:      Contact{"Ali", "0300"},
		Recipient:   Contact{"Sara", "0311"},
		Pickup:      Location{Address: "A", Lat: 33.69, Lng: 73.05},
		Drop:        Location{Address: "B", Lat: 33.72, Lng: 73.08},
		Parcel:      ParcelSpec{WeightKg: 1, LengthCm: 10, WidthCm: 10, HeightCm: 10},
		ServiceType: ServiceStandard,
		PaymentType: PaymentCOD,
	}
}

func TestBookHappyPath(t *testing.T) {
	f := newFixture()
	o, err := f.svc.Book(context.Background(), validReq())
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^PK-\d{2}-\d{5}$`).MatchString(o.TrackingID) {
		t.Errorf("tracking id %q", o.TrackingID)
	}
	if !regexp.MustCompile(`^\d{4}$`).MatchString(o.DeliveryOTP()) {
		t.Errorf("otp %q", o.DeliveryOTP())
	}
	if o.PricePKR != 450 || o.Zone != "G-10" || o.Status() != StatusBooked {
		t.Errorf("order %+v", o)
	}
	if len(f.repo.routes[o.ID]) != 2 {
		t.Errorf("route not stored")
	}
	if len(f.bus.evs) != 1 || f.bus.evs[0].Type != events.OrderCreated || f.bus.evs[0].OrderID != o.ID {
		t.Fatalf("events %+v", f.bus.evs)
	}
	sum, ok := f.bus.evs[0].Payload.(events.OrderSummary)
	if !ok || sum.TrackingID != o.TrackingID || sum.Status != "booked" {
		t.Errorf("payload %+v", f.bus.evs[0].Payload)
	}
}

func TestBookExplicitZone(t *testing.T) {
	f := newFixture()
	r := validReq()
	r.Zone = "I-8"
	o, err := f.svc.Book(context.Background(), r)
	if err != nil || o.Zone != "I-8" {
		t.Fatalf("%v %+v", err, o)
	}
}

func TestBookGeocodeFallback(t *testing.T) {
	f := newFixture()
	r := validReq()
	r.Pickup.Lat, r.Pickup.Lng = 0, 0
	o, err := f.svc.Book(context.Background(), r)
	if err != nil {
		t.Fatal(err)
	}
	if f.geo.geocoded != 1 || o.Pickup.Lat != 33.7 {
		t.Errorf("geocoded=%d pickup=%+v", f.geo.geocoded, o.Pickup)
	}
}

func TestBookGeocodeNotFound(t *testing.T) {
	f := newFixture()
	f.geo.geocodeErr = geo.ErrNotFound
	r := validReq()
	r.Drop.Lat, r.Drop.Lng = 0, 0
	_, err := f.svc.Book(context.Background(), r)
	if !errors.Is(err, ErrValidation) {
		t.Fatalf("err = %v", err)
	}
}

func TestBookDuplicateRetry(t *testing.T) {
	f := newFixture()
	f.repo.dupCount = 2
	if _, err := f.svc.Book(context.Background(), validReq()); err != nil {
		t.Fatal(err)
	}
	if f.repo.createCall != 3 || len(f.bus.evs) != 1 {
		t.Errorf("creates=%d events=%d", f.repo.createCall, len(f.bus.evs))
	}

	f2 := newFixture()
	f2.repo.dupCount = 99
	_, err := f2.svc.Book(context.Background(), validReq())
	if !errors.Is(err, ErrDuplicate) || f2.repo.createCall != 5 || len(f2.bus.evs) != 0 {
		t.Errorf("err=%v creates=%d events=%d", err, f2.repo.createCall, len(f2.bus.evs))
	}
}

func TestBookValidation(t *testing.T) {
	cases := map[string]func(*BookRequest){
		"no customer":    func(r *BookRequest) { r.CustomerID = "" },
		"sender name":    func(r *BookRequest) { r.Sender.Name = " " },
		"sender phone":   func(r *BookRequest) { r.Sender.Phone = "" },
		"recipient name": func(r *BookRequest) { r.Recipient.Name = "" },
		"recipient ph":   func(r *BookRequest) { r.Recipient.Phone = "" },
		"pickup addr":    func(r *BookRequest) { r.Pickup.Address = "" },
		"drop addr":      func(r *BookRequest) { r.Drop.Address = "" },
		"service":        func(r *BookRequest) { r.ServiceType = "teleport" },
		"payment":        func(r *BookRequest) { r.PaymentType = "" },
	}
	for name, mut := range cases {
		t.Run(name, func(t *testing.T) {
			f := newFixture()
			r := validReq()
			mut(&r)
			_, err := f.svc.Book(context.Background(), r)
			if !errors.Is(err, ErrValidation) {
				t.Fatalf("err = %v", err)
			}
			if f.repo.createCall != 0 || len(f.bus.evs) != 0 {
				t.Error("side effects on invalid request")
			}
		})
	}
}

func book(t *testing.T, f *fixture) *Order {
	t.Helper()
	o, err := f.svc.Book(context.Background(), validReq())
	if err != nil {
		t.Fatal(err)
	}
	f.bus.evs = nil
	return o
}

func TestAssign(t *testing.T) {
	f := newFixture()
	o := book(t, f)
	got, err := f.svc.Assign(context.Background(), o.ID, "rider-1", "")
	if err != nil {
		t.Fatal(err)
	}
	if got.Status() != StatusAssigned || got.RiderID == nil || *got.RiderID != "rider-1" {
		t.Errorf("order %+v", got)
	}
	if len(f.bus.evs) != 1 || f.bus.evs[0].Type != events.OrderAssigned {
		t.Fatalf("events %+v", f.bus.evs)
	}
	p := f.bus.evs[0].Payload.(events.AssignedPayload)
	if p.Strategy != "manual" || p.RiderID != "rider-1" {
		t.Errorf("payload %+v", p)
	}
	_, err = f.svc.Assign(context.Background(), o.ID, "", "nearest")
	if !errors.Is(err, ErrRiderRequired) {
		t.Errorf("err = %v", err)
	}
}

func TestTransitionHappyPath(t *testing.T) {
	f := newFixture()
	ctx := context.Background()
	o := book(t, f)
	otp := o.DeliveryOTP()
	if _, err := f.svc.Assign(ctx, o.ID, "rider-1", "nearest"); err != nil {
		t.Fatal(err)
	}
	steps := []TransitionRequest{
		{Action: ActionPickUp}, {Action: ActionDepart}, {Action: ActionOutForDelivery},
		{Action: ActionDeliver, OTP: otp},
	}
	want := []Status{StatusPickedUp, StatusInTransit, StatusOutForDelivery, StatusDelivered}
	f.bus.evs = nil
	for i, st := range steps {
		got, err := f.svc.Transition(ctx, o.ID, st)
		if err != nil {
			t.Fatalf("step %d: %v", i, err)
		}
		if got.Status() != want[i] {
			t.Fatalf("step %d status %s", i, got.Status())
		}
	}
	if len(f.bus.evs) != 4 {
		t.Fatalf("events = %d", len(f.bus.evs))
	}
	last := f.bus.evs[3].Payload.(events.StatusChangedPayload)
	if last.From != "out_for_delivery" || last.To != "delivered" || f.bus.evs[3].Type != events.OrderStatusChanged {
		t.Errorf("last event %+v", last)
	}
}

func TestTransitionIllegal(t *testing.T) {
	f := newFixture()
	o := book(t, f)
	_, err := f.svc.Transition(context.Background(), o.ID, TransitionRequest{Action: ActionDeliver, OTP: o.DeliveryOTP()})
	if !errors.Is(err, ErrIllegalTransition) {
		t.Fatalf("err = %v", err)
	}
	if f.repo.updateCall != 0 || len(f.bus.evs) != 0 {
		t.Errorf("updates=%d events=%d", f.repo.updateCall, len(f.bus.evs))
	}
}

func TestTransitionWrongOTP(t *testing.T) {
	f := newFixture()
	ctx := context.Background()
	o := book(t, f)
	f.svc.Assign(ctx, o.ID, "r", "")
	for _, a := range []Action{ActionPickUp, ActionDepart, ActionOutForDelivery} {
		if _, err := f.svc.Transition(ctx, o.ID, TransitionRequest{Action: a}); err != nil {
			t.Fatal(err)
		}
	}
	f.bus.evs = nil
	calls := f.repo.updateCall
	_, err := f.svc.Transition(ctx, o.ID, TransitionRequest{Action: ActionDeliver, OTP: "nope"})
	if !errors.Is(err, ErrInvalidOTP) || f.repo.updateCall != calls || len(f.bus.evs) != 0 {
		t.Errorf("err=%v", err)
	}
}

func TestTransitionReceiveAtHub(t *testing.T) {
	f := newFixture()
	ctx := context.Background()
	o := book(t, f)
	if _, err := f.svc.Transition(ctx, o.ID, TransitionRequest{Action: ActionReceiveAtHub}); !errors.Is(err, ErrValidation) {
		t.Fatalf("missing hub: %v", err)
	}
	got, err := f.svc.Transition(ctx, o.ID, TransitionRequest{Action: ActionReceiveAtHub, HubID: "hub-1"})
	if err != nil {
		t.Fatal(err)
	}
	if got.Status() != StatusAtHub || got.HubID == nil || *got.HubID != "hub-1" {
		t.Errorf("order %+v", got)
	}
	if f.repo.byID[o.ID].HubID == nil {
		t.Error("hub not persisted")
	}
}

func TestTransitionUnknownAction(t *testing.T) {
	f := newFixture()
	o := book(t, f)
	_, err := f.svc.Transition(context.Background(), o.ID, TransitionRequest{Action: "dance"})
	if !errors.Is(err, ErrUnknownAction) || f.repo.updateCall != 0 {
		t.Errorf("err = %v", err)
	}
}

func TestConflictPropagates(t *testing.T) {
	f := newFixture()
	o := book(t, f)
	f.repo.updateErr = ErrConflict
	_, err := f.svc.Transition(context.Background(), o.ID, TransitionRequest{Action: ActionCancel})
	if !errors.Is(err, ErrConflict) || len(f.bus.evs) != 0 {
		t.Errorf("err=%v events=%d", err, len(f.bus.evs))
	}
	_, err = f.svc.Assign(context.Background(), o.ID, "r", "")
	if !errors.Is(err, ErrConflict) || len(f.bus.evs) != 0 {
		t.Errorf("assign err=%v events=%d", err, len(f.bus.evs))
	}
}

func TestTrackHidesPrivateData(t *testing.T) {
	f := newFixture()
	o := book(t, f)
	v, err := f.svc.Track(context.Background(), o.TrackingID)
	if err != nil {
		t.Fatal(err)
	}
	if v.OrderID != o.ID || v.PickupArea != "G-10" || v.Status != StatusBooked || len(v.Route) != 2 {
		t.Errorf("view %+v", v)
	}
	if _, err := f.svc.Track(context.Background(), "PK-00-00000"); !errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v", err)
	}
}

func TestListClampAndLookup(t *testing.T) {
	f := newFixture()
	o := book(t, f)
	if _, _, err := f.svc.List(context.Background(), ListFilter{Limit: 1000, Offset: -5}); err != nil {
		t.Fatal(err)
	}
	id, err := f.svc.OrderIDByTracking(context.Background(), o.TrackingID)
	if err != nil || id != o.ID {
		t.Errorf("id=%q err=%v", id, err)
	}
	cust, rider, err := f.svc.Parties(context.Background(), o.ID)
	if err != nil || cust != "cust-1" || rider != "" {
		t.Errorf("%q %q %v", cust, rider, err)
	}
	if _, _, _, err := f.svc.Detail(context.Background(), o.ID); err != nil {
		t.Error(err)
	}
}

func TestListClampValues(t *testing.T) {
	var got ListFilter
	repo := &capRepo{fakeRepo: newFakeRepo(), got: &got}
	svc := NewOrderService(repo, fakeQuoter{}, &fakeGeo{}, &recorder{}, nil)
	svc.List(context.Background(), ListFilter{Limit: 1000, Offset: -5})
	if got.Limit != 100 || got.Offset != 0 {
		t.Errorf("%+v", got)
	}
	svc.List(context.Background(), ListFilter{})
	if got.Limit != 20 {
		t.Errorf("%+v", got)
	}
}

type capRepo struct {
	*fakeRepo
	got *ListFilter
}

func (c *capRepo) List(_ context.Context, f ListFilter) ([]*Order, int, error) {
	*c.got = f
	return nil, 0, nil
}
