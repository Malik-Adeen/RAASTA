// Package alerts is an Observer subscriber (Observer pattern): AlertService
// turns failed/returned deliveries, unassigned orders and overdue ETAs into
// alerts (alert.raised) and closes them again when the cause goes away
// (alert.resolved, reason "auto"). A manual dismiss snoozes the sweep.
package alerts

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"raasta/internal/events"
)

// ErrNotFound is returned by Resolve when the alert does not exist.
var ErrNotFound = errors.New("alert not found")

const (
	KindFailed     = "failed"
	KindUnassigned = "unassigned"
	KindDelayed    = "delayed"
	KindReturned   = "returned"

	// DismissSnooze is how long the sweep leaves an unassigned/delayed alert
	// alone after a dispatcher dismissed it.
	DismissSnooze = 30 * time.Minute

	ReasonAuto      = "auto"
	ReasonDismissed = "dismissed"

	unassignedAfter = 15 * time.Minute
	opTimeout       = 5 * time.Second
)

// Alert is a dashboard alert.
type Alert struct {
	ID        string    `json:"id"`
	OrderID   string    `json:"orderId"`
	Kind      string    `json:"kind"`
	Message   string    `json:"message"`
	Resolved  bool      `json:"resolved"`
	CreatedAt time.Time `json:"createdAt"`
}

// Repository persists alerts.
type Repository interface {
	// Raise inserts an alert; the bool is false when an unresolved alert of the
	// same kind for the same order already exists (dedupe).
	Raise(ctx context.Context, orderID, kind, message string) (Alert, bool, error)
	List(ctx context.Context, onlyOpen bool, limit int) ([]Alert, error)
	// Resolve dismisses one alert (snoozes the sweep for DismissSnooze).
	Resolve(ctx context.Context, id string) (Alert, error)
	// ResolveForOrder auto-resolves the open alerts of the given kinds for an
	// order and returns the ones it closed.
	ResolveForOrder(ctx context.Context, orderID string, kinds ...string) ([]Alert, error)
	UnassignedOlderThan(ctx context.Context, d time.Duration) ([]string, error)
	OverdueETA(ctx context.Context) ([]string, error)
}

// Publisher is implemented by *events.Bus.
type Publisher interface {
	Publish(e events.Event)
}

// AlertService is the ConcreteObserver for order.status_changed.
type AlertService struct {
	repo Repository
	bus  Publisher
	now  func() time.Time
}

func NewAlertService(repo Repository, bus Publisher) *AlertService {
	return &AlertService{repo: repo, bus: bus, now: time.Now}
}

// Handle reacts to order.status_changed, order.assigned and
// order.eta_changed; it never panics or returns errors.
func (s *AlertService) Handle(e events.Event) {
	defer func() {
		if r := recover(); r != nil {
			slog.Error("alerts panic", "panic", r)
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
	defer cancel()
	switch p := e.Payload.(type) {
	case events.StatusChangedPayload:
		if e.Type == events.OrderStatusChanged {
			s.onStatus(ctx, orderIDOf(e, p.OrderID), p)
		}
	case events.AssignedPayload:
		if e.Type == events.OrderAssigned {
			s.resolve(ctx, orderIDOf(e, p.OrderID), KindUnassigned)
		}
	case events.ETAPayload:
		if e.Type == events.OrderETAChanged && p.EtaAt.After(s.now()) {
			s.resolve(ctx, orderIDOf(e, p.OrderID), KindDelayed)
		}
	}
}

func orderIDOf(e events.Event, fromPayload string) string {
	if e.OrderID != "" {
		return e.OrderID
	}
	return fromPayload
}

func (s *AlertService) onStatus(ctx context.Context, orderID string, p events.StatusChangedPayload) {
	if orderID == "" {
		return
	}
	// The cause went away: close what no longer applies.
	var gone []string
	switch p.To {
	case "booked", "at_hub", "rescheduled":
	default:
		gone = append(gone, KindUnassigned)
	}
	switch p.To {
	case "delivered", "failed", "returned_to_sender", "cancelled":
		gone = append(gone, KindDelayed)
	}
	switch p.To {
	case "rescheduled", "returned_to_sender", "cancelled":
		gone = append(gone, KindFailed)
	}
	s.resolve(ctx, orderID, gone...)

	var kind, msg string
	switch p.To {
	case "failed":
		kind, msg = KindFailed, "Delivery failed"
	case "returned_to_sender":
		kind, msg = KindReturned, "Parcel returned to sender"
	default:
		return
	}
	if p.Reason != "" {
		msg += ": " + p.Reason
	}
	s.raise(ctx, orderID, kind, msg)
}

// resolve auto-resolves open alerts and publishes alert.resolved for each.
func (s *AlertService) resolve(ctx context.Context, orderID string, kinds ...string) {
	if orderID == "" || len(kinds) == 0 {
		return
	}
	closed, err := s.repo.ResolveForOrder(ctx, orderID, kinds...)
	if err != nil {
		slog.Error("alert auto-resolve failed", "order_id", orderID, "err", err)
		return
	}
	for _, a := range closed {
		s.publishResolved(a, ReasonAuto)
	}
}

func (s *AlertService) publishResolved(a Alert, reason string) {
	s.bus.Publish(events.Event{
		Type:    events.AlertResolved,
		OrderID: a.OrderID,
		Payload: events.AlertResolvedPayload{AlertID: a.ID, OrderID: a.OrderID, Kind: a.Kind, Reason: reason},
		TS:      s.now().UTC(),
	})
}

func (s *AlertService) raise(ctx context.Context, orderID, kind, msg string) {
	a, created, err := s.repo.Raise(ctx, orderID, kind, msg)
	if err != nil {
		slog.Error("alert raise failed", "order_id", orderID, "kind", kind, "err", err)
		return
	}
	if !created {
		return
	}
	s.bus.Publish(events.Event{
		Type:    events.AlertRaised,
		OrderID: orderID,
		Payload: events.AlertPayload{
			AlertID: a.ID, OrderID: orderID, Kind: a.Kind, Message: a.Message, CreatedAt: a.CreatedAt,
		},
		TS: s.now().UTC(),
	})
}

// Sweep raises "unassigned" and "delayed" alerts (a monitoring check, not a
// simulation).
func (s *AlertService) Sweep(ctx context.Context) {
	defer func() {
		if r := recover(); r != nil {
			slog.Error("alerts sweep panic", "panic", r)
		}
	}()
	ids, err := s.repo.UnassignedOlderThan(ctx, unassignedAfter)
	if err != nil {
		slog.Error("alerts: unassigned query failed", "err", err)
	}
	for _, id := range ids {
		s.raise(ctx, id, KindUnassigned, fmt.Sprintf("Order unassigned for over %d minutes", int(unassignedAfter.Minutes())))
	}
	ids, err = s.repo.OverdueETA(ctx)
	if err != nil {
		slog.Error("alerts: overdue query failed", "err", err)
	}
	for _, id := range ids {
		s.raise(ctx, id, KindDelayed, "Order is past its estimated delivery time")
	}
}

// Run calls Sweep every interval until ctx is done.
func (s *AlertService) Run(ctx context.Context, every time.Duration) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			sc, cancel := context.WithTimeout(ctx, opTimeout)
			s.Sweep(sc)
			cancel()
		}
	}
}

func (s *AlertService) List(ctx context.Context, onlyOpen bool, limit int) ([]Alert, error) {
	return s.repo.List(ctx, onlyOpen, limit)
}

// Resolve dismisses an alert by hand. The sweep will not re-raise the same
// kind for that order for DismissSnooze.
func (s *AlertService) Resolve(ctx context.Context, id string) error {
	a, err := s.repo.Resolve(ctx, id)
	if err != nil {
		return err
	}
	s.publishResolved(a, ReasonDismissed)
	return nil
}
