package order

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"strings"
	"time"

	"raasta/internal/events"
	"raasta/internal/geo"
)

// OrderService books orders and drives the State pattern: it is the
// Context's user (asks the current state for the next one) and the Observer
// pattern's publisher (emits events after the state change is persisted).
type OrderService struct {
	repo   Repository
	quoter Quoter
	geo    geo.Provider
	bus    Publisher
	zoneOf func(geo.Point) string
	now    func() time.Time
	riders RiderLookup // optional, see SetRiderLookup
}

// NewOrderService wires the service. zoneOf derives a zone from a point.
func NewOrderService(repo Repository, q Quoter, g geo.Provider, bus Publisher, zoneOf func(geo.Point) string) *OrderService {
	if zoneOf == nil {
		zoneOf = func(geo.Point) string { return "" }
	}
	return &OrderService{repo: repo, quoter: q, geo: g, bus: bus, zoneOf: zoneOf, now: time.Now}
}

// SetRiderLookup enables the rider block of the public track view and the
// rider photo route. Without it Track never includes a rider.
func (s *OrderService) SetRiderLookup(l RiderLookup) { s.riders = l }

func validationf(format string, a ...any) error {
	return fmt.Errorf("%w: %s", ErrValidation, fmt.Sprintf(format, a...))
}

func (s *OrderService) validate(r BookRequest) error {
	switch {
	case strings.TrimSpace(r.CustomerID) == "":
		return validationf("customer id required")
	case strings.TrimSpace(r.Sender.Name) == "" || strings.TrimSpace(r.Sender.Phone) == "":
		return validationf("sender name and phone required")
	case strings.TrimSpace(r.Recipient.Name) == "" || strings.TrimSpace(r.Recipient.Phone) == "":
		return validationf("recipient name and phone required")
	case strings.TrimSpace(r.Pickup.Address) == "" || strings.TrimSpace(r.Drop.Address) == "":
		return validationf("pickup and drop address required")
	}
	switch r.ServiceType {
	case ServiceStandard, ServiceSameDay, ServiceFragile:
	default:
		return validationf("invalid service type %q", r.ServiceType)
	}
	switch r.PaymentType {
	case PaymentCOD, PaymentPrepaid:
	default:
		return validationf("invalid payment type %q", r.PaymentType)
	}
	return nil
}

// resolve geocodes loc when it has no coordinates.
func (s *OrderService) resolve(ctx context.Context, loc Location) (Location, error) {
	if loc.Lat != 0 || loc.Lng != 0 {
		return loc, nil
	}
	p, err := s.geo.Geocode(ctx, loc.Address)
	if errors.Is(err, geo.ErrNotFound) {
		return loc, validationf("address not found: %q", loc.Address)
	}
	if err != nil {
		return loc, fmt.Errorf("geocode: %w", err)
	}
	loc.Lat, loc.Lng = p.Lat, p.Lng
	return loc, nil
}

// Book validates, routes, prices and stores a new order, then publishes
// order.created (sequence-1-book).
func (s *OrderService) Book(ctx context.Context, r BookRequest) (*Order, error) {
	if err := s.validate(r); err != nil {
		return nil, err
	}
	var err error
	if r.Pickup, err = s.resolve(ctx, r.Pickup); err != nil {
		return nil, err
	}
	if r.Drop, err = s.resolve(ctx, r.Drop); err != nil {
		return nil, err
	}
	from := geo.Point{Lat: r.Pickup.Lat, Lng: r.Pickup.Lng}
	to := geo.Point{Lat: r.Drop.Lat, Lng: r.Drop.Lng}
	route, err := s.geo.Route(ctx, from, to)
	if err != nil {
		return nil, fmt.Errorf("route: %w", err)
	}
	quote, err := s.quoter.Quote(ctx, QuoteRequest{Pickup: r.Pickup, Drop: r.Drop, Parcel: r.Parcel, ServiceType: r.ServiceType})
	if err != nil {
		return nil, err
	}
	zone := r.Zone
	if zone == "" {
		zone = s.zoneOf(from)
	}
	otp, err := randDigits(4)
	if err != nil {
		return nil, err
	}

	o := NewOrder()
	o.CustomerID = r.CustomerID
	o.Sender, o.Recipient = r.Sender, r.Recipient
	o.Pickup, o.Drop = r.Pickup, r.Drop
	o.Parcel = r.Parcel
	o.ServiceType, o.PaymentType = r.ServiceType, r.PaymentType
	o.PricePKR = quote.PricePKR
	o.Zone = zone
	o.SetDeliveryOTP(otp)

	const attempts = 5
	for i := 0; ; i++ {
		if o.TrackingID, err = s.newTrackingID(); err != nil {
			return nil, err
		}
		err = s.repo.Create(ctx, o, route.Points)
		if err == nil {
			break
		}
		if !errors.Is(err, ErrDuplicate) || i == attempts-1 {
			return nil, err
		}
	}

	s.bus.Publish(events.Event{
		Type:    events.OrderCreated,
		OrderID: o.ID,
		TS:      s.now(),
		Payload: events.OrderSummary{
			OrderID: o.ID, TrackingID: o.TrackingID, Status: string(o.Status()),
			ServiceType: string(o.ServiceType), PricePKR: o.PricePKR, Zone: o.Zone,
			PickupAddress: o.Pickup.Address, DropAddress: o.Drop.Address,
			PickupLat: o.Pickup.Lat, PickupLng: o.Pickup.Lng,
			DropLat: o.Drop.Lat, DropLng: o.Drop.Lng,
			CreatedAt: o.CreatedAt,
		},
	})
	return o, nil
}

func (s *OrderService) newTrackingID() (string, error) {
	digits, err := randDigits(5)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("PK-%02d-%s", s.now().Year()%100, digits), nil
}

// randDigits returns n random decimal digits from crypto/rand.
func randDigits(n int) (string, error) {
	b := make([]byte, n)
	for i := range b {
		d, err := rand.Int(rand.Reader, big.NewInt(10))
		if err != nil {
			return "", fmt.Errorf("random digits: %w", err)
		}
		b[i] = byte('0' + d.Int64())
	}
	return string(b), nil
}

// Assign moves an order to AssignedState with riderID (sequence-2).
func (s *OrderService) Assign(ctx context.Context, orderID, riderID, strategy string) (*Order, error) {
	o, err := s.repo.Get(ctx, orderID)
	if err != nil {
		return nil, err
	}
	from := o.Status()
	next, err := o.State().Assign(o, riderID)
	if err != nil {
		return nil, err
	}
	o.SetState(next)
	if err := s.repo.UpdateState(ctx, o, from); err != nil {
		return nil, err
	}
	if strategy == "" {
		strategy = "manual"
	}
	s.bus.Publish(events.Event{
		Type: events.OrderAssigned, OrderID: o.ID, TS: s.now(),
		Payload: events.AssignedPayload{OrderID: o.ID, RiderID: riderID, Strategy: strategy},
	})
	return o, nil
}

// Transition applies one action through the current OrderState.
func (s *OrderService) Transition(ctx context.Context, orderID string, t TransitionRequest) (*Order, error) {
	o, err := s.repo.Get(ctx, orderID)
	if err != nil {
		return nil, err
	}
	from := o.Status()
	st := o.State()
	var next OrderState
	switch t.Action {
	case ActionReceiveAtHub:
		if strings.TrimSpace(t.HubID) == "" {
			return nil, validationf("hubId required")
		}
		if next, err = st.ReceiveAtHub(o); err == nil {
			hub := t.HubID
			o.HubID = &hub
		}
	case ActionPickUp:
		next, err = st.PickUp(o)
	case ActionDepart:
		next, err = st.Depart(o)
	case ActionOutForDelivery:
		next, err = st.OutForDelivery(o)
	case ActionDeliver:
		next, err = st.Deliver(o, t.OTP)
	case ActionFail:
		next, err = st.Fail(o, t.Reason)
	case ActionReschedule:
		next, err = st.Reschedule(o)
	case ActionReturn:
		next, err = st.Return(o)
	case ActionCancel:
		next, err = st.Cancel(o)
	default:
		return nil, fmt.Errorf("%w: %q", ErrUnknownAction, t.Action)
	}
	if err != nil {
		return nil, err
	}
	o.SetState(next)
	if err := s.repo.UpdateState(ctx, o, from); err != nil {
		return nil, err
	}
	s.bus.Publish(events.Event{
		Type: events.OrderStatusChanged, OrderID: o.ID, TS: s.now(),
		Payload: events.StatusChangedPayload{OrderID: o.ID, From: string(from), To: string(o.Status()), Reason: t.Reason},
	})
	return o, nil
}

func (s *OrderService) Get(ctx context.Context, id string) (*Order, error) {
	return s.repo.Get(ctx, id)
}

func (s *OrderService) GetByTrackingID(ctx context.Context, tid string) (*Order, error) {
	return s.repo.GetByTrackingID(ctx, tid)
}

// List clamps paging (limit default 20, max 100, offset >= 0).
func (s *OrderService) List(ctx context.Context, f ListFilter) ([]*Order, int, error) {
	if f.Limit <= 0 {
		f.Limit = 20
	}
	if f.Limit > 100 {
		f.Limit = 100
	}
	if f.Offset < 0 {
		f.Offset = 0
	}
	return s.repo.List(ctx, f)
}

// Detail returns the order with its timeline and route geometry.
func (s *OrderService) Detail(ctx context.Context, id string) (*Order, []TimelineEntry, []geo.Point, error) {
	o, err := s.repo.Get(ctx, id)
	if err != nil {
		return nil, nil, nil, err
	}
	tl, err := s.repo.Timeline(ctx, id)
	if err != nil {
		return nil, nil, nil, err
	}
	rt, err := s.repo.Route(ctx, id)
	if err != nil {
		return nil, nil, nil, err
	}
	return o, tl, rt, nil
}

// Track builds the public view: no OTP, no phone numbers, only areas.
func (s *OrderService) Track(ctx context.Context, trackingID string) (TrackView, error) {
	o, err := s.repo.GetByTrackingID(ctx, trackingID)
	if err != nil {
		return TrackView{}, err
	}
	tl, err := s.repo.Timeline(ctx, o.ID)
	if err != nil {
		return TrackView{}, err
	}
	rt, err := s.repo.Route(ctx, o.ID)
	if err != nil {
		return TrackView{}, err
	}
	photos, err := s.repo.Photos(ctx, o.ID)
	if err != nil {
		return TrackView{}, err
	}
	pickup := geo.Point{Lat: o.Pickup.Lat, Lng: o.Pickup.Lng}
	drop := geo.Point{Lat: o.Drop.Lat, Lng: o.Drop.Lng}
	return TrackView{
		Rider:      s.trackRider(ctx, o),
		TrackingID: o.TrackingID, OrderID: o.ID, Status: o.Status(), ServiceType: o.ServiceType,
		Pickup: pickup, Drop: drop,
		PickupArea: s.zoneOf(pickup), DropArea: s.zoneOf(drop),
		Parcel: o.Parcel, EtaAt: o.EtaAt, Route: rt, Timeline: tl,
		Photos: PhotoViews(o.TrackingID, photos),
	}, nil
}

// riderVisible reports whether the customer may see who is carrying the
// parcel: only while it is with the rider.
func riderVisible(st Status) bool {
	switch st {
	case StatusAssigned, StatusPickedUp, StatusInTransit, StatusOutForDelivery:
		return true
	}
	return false
}

// trackRider builds the public rider block: first name, vehicle, photo flag.
// nil (omitted) when the parcel is not with a rider, or on any lookup failure
// (the rider block is informational and must not break tracking).
func (s *OrderService) trackRider(ctx context.Context, o *Order) *TrackRider {
	if s.riders == nil || o.RiderID == nil || !riderVisible(o.Status()) {
		return nil
	}
	tr, err := s.riders.TrackRider(ctx, *o.RiderID)
	if err != nil {
		return nil
	}
	if f := strings.Fields(tr.Name); len(f) > 0 {
		tr.Name = f[0]
	}
	return &tr
}

// RiderPhotoByTracking returns the photo of the rider currently carrying the
// order with that tracking id. ErrNotFound unless the order is in a status
// where the rider is shown (see riderVisible), has a rider, and the rider has
// a photo.
func (s *OrderService) RiderPhotoByTracking(ctx context.Context, trackingID string) ([]byte, string, error) {
	if s.riders == nil {
		return nil, "", ErrNotFound
	}
	o, err := s.repo.GetByTrackingID(ctx, trackingID)
	if err != nil {
		return nil, "", err
	}
	if o.RiderID == nil || !riderVisible(o.Status()) {
		return nil, "", ErrNotFound
	}
	return s.riders.RiderPhoto(ctx, *o.RiderID)
}

// OrderIDByTracking resolves a tracking ID (ws.OrderLookup).
func (s *OrderService) OrderIDByTracking(ctx context.Context, tid string) (string, error) {
	o, err := s.repo.GetByTrackingID(ctx, tid)
	if err != nil {
		return "", err
	}
	return o.ID, nil
}

// Parties returns the customer and rider (empty if unassigned) of an order
// (ws.OrderLookup).
func (s *OrderService) Parties(ctx context.Context, orderID string) (customerID, riderID string, err error) {
	o, err := s.repo.Get(ctx, orderID)
	if err != nil {
		return "", "", err
	}
	if o.RiderID != nil {
		riderID = *o.RiderID
	}
	return o.CustomerID, riderID, nil
}
