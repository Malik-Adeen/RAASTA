// Package eta is an Observer subscriber (Observer pattern): ETAService
// recomputes an order's ETA on rider.location and publishes order.eta_changed.
package eta

import (
	"context"
	"log/slog"
	"time"

	"raasta/internal/events"
	"raasta/internal/geo"
)

const (
	opTimeout = 5 * time.Second
	minChange = time.Minute
)

// Repository is the persistence ETAService needs.
type Repository interface {
	Destination(ctx context.Context, orderID string) (drop geo.Point, status string, etaAt *time.Time, err error)
	SaveETA(ctx context.Context, orderID string, eta time.Time) error
}

// Publisher is implemented by *events.Bus.
type Publisher interface {
	Publish(e events.Event)
}

type ETAService struct {
	repo Repository
	geo  geo.Provider
	bus  Publisher
	now  func() time.Time
}

func NewETAService(repo Repository, g geo.Provider, bus Publisher) *ETAService {
	return &ETAService{repo: repo, geo: g, bus: bus, now: time.Now}
}

// Handle reacts to rider.location; it never panics or returns errors.
func (s *ETAService) Handle(e events.Event) {
	defer func() {
		if r := recover(); r != nil {
			slog.Error("eta panic", "panic", r)
		}
	}()
	if e.Type != events.RiderLocation {
		return
	}
	p, ok := e.Payload.(events.LocationPayload)
	if !ok {
		return
	}
	orderID := e.OrderID
	if orderID == "" {
		orderID = p.OrderID
	}
	if orderID == "" {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
	defer cancel()

	drop, status, prev, err := s.repo.Destination(ctx, orderID)
	if err != nil {
		slog.Error("eta: destination lookup failed", "order_id", orderID, "err", err)
		return
	}
	switch status {
	case "picked_up", "in_transit", "out_for_delivery":
	default:
		return
	}
	route, err := s.geo.Route(ctx, geo.Point{Lat: p.Lat, Lng: p.Lng}, drop)
	if err != nil {
		slog.Error("eta: route failed", "order_id", orderID, "err", err)
		return
	}
	next := s.now().Add(time.Duration(route.DurationMin * float64(time.Minute))).UTC()
	if prev != nil {
		d := next.Sub(*prev)
		if d < 0 {
			d = -d
		}
		if d < minChange {
			return
		}
	}
	if err := s.repo.SaveETA(ctx, orderID, next); err != nil {
		slog.Error("eta: save failed", "order_id", orderID, "err", err)
		return
	}
	s.bus.Publish(events.Event{
		Type:    events.OrderETAChanged,
		OrderID: orderID,
		Payload: events.ETAPayload{OrderID: orderID, EtaAt: next},
		TS:      s.now().UTC(),
	})
}
