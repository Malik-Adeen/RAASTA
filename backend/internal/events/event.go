// Package events implements the Observer pattern: Bus is the Subject,
// Handler is the Observer.
package events

import "time"

// EventType identifies the kind of domain event.
type EventType string

const (
	OrderCreated       EventType = "order.created"
	OrderAssigned      EventType = "order.assigned"
	OrderStatusChanged EventType = "order.status_changed"
	RiderLocation      EventType = "rider.location"
	OrderETAChanged    EventType = "order.eta_changed"
	OrderPhotoAdded    EventType = "order.photo_added"
	RiderPhotoUpdated  EventType = "rider.photo_updated"
	RiderAreasChanged  EventType = "rider.areas_changed"
	AlertRaised        EventType = "alert.raised"
	AlertResolved      EventType = "alert.resolved"
	// NotificationCreated is published by notify.NotificationService, itself
	// an Observer of order events. Not audited: see cmd/api/main.go.
	NotificationCreated EventType = "notification.created"
)

// Event is a domain event published on the Bus.
type Event struct {
	Type    EventType
	OrderID string // "" when not about an order
	Payload any
	TS      time.Time
}

// Handler is the Observer.
type Handler interface {
	Handle(e Event)
}

// HandlerFunc lets a plain func be a Handler.
type HandlerFunc func(e Event)

// Handle calls f(e).
func (f HandlerFunc) Handle(e Event) { f(e) }
