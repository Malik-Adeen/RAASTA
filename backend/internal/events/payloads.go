package events

import "time"

// Payload types carried in Event.Payload. JSON tags are the WebSocket wire
// format in docs/06-api.md.

// OrderSummary is the payload of order.created.
type OrderSummary struct {
	OrderID       string    `json:"orderId"`
	TrackingID    string    `json:"trackingId"`
	Status        string    `json:"status"`
	ServiceType   string    `json:"serviceType"`
	PricePKR      int       `json:"pricePkr"`
	Zone          string    `json:"zone"`
	PickupAddress string    `json:"pickupAddress"`
	DropAddress   string    `json:"dropAddress"`
	PickupLat     float64   `json:"pickupLat"`
	PickupLng     float64   `json:"pickupLng"`
	DropLat       float64   `json:"dropLat"`
	DropLng       float64   `json:"dropLng"`
	CreatedAt     time.Time `json:"createdAt"`
}

// AssignedPayload is the payload of order.assigned.
type AssignedPayload struct {
	OrderID  string `json:"orderId"`
	RiderID  string `json:"riderId"`
	Strategy string `json:"strategy"` // "manual" for POST /orders/{id}/assign
}

// StatusChangedPayload is the payload of order.status_changed.
type StatusChangedPayload struct {
	OrderID string `json:"orderId"`
	From    string `json:"from"`
	To      string `json:"to"`
	Reason  string `json:"reason,omitempty"`
}

// LocationPayload is the payload of rider.location.
type LocationPayload struct {
	RiderID string  `json:"riderId"`
	OrderID string  `json:"orderId,omitempty"`
	Lat     float64 `json:"lat"`
	Lng     float64 `json:"lng"`
}

// ETAPayload is the payload of order.eta_changed.
type ETAPayload struct {
	OrderID string    `json:"orderId"`
	EtaAt   time.Time `json:"etaAt"`
}

// AlertPayload is the payload of alert.raised.
type AlertPayload struct {
	AlertID   string    `json:"alertId"`
	OrderID   string    `json:"orderId,omitempty"`
	Kind      string    `json:"kind"` // failed | unassigned | delayed | returned
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"createdAt"`
}

// AlertResolvedPayload is the payload of alert.resolved.
type AlertResolvedPayload struct {
	AlertID string `json:"alertId"`
	OrderID string `json:"orderId,omitempty"`
	Kind    string `json:"kind"`
	Reason  string `json:"reason"` // auto | dismissed
}

// PhotoAddedPayload is the payload of order.photo_added. It never carries
// image bytes; clients refetch the order and load the photo by URL.
type PhotoAddedPayload struct {
	OrderID string    `json:"orderId"`
	Stage   string    `json:"stage"` // pickup | delivery
	TakenAt time.Time `json:"takenAt"`
}

// RiderPhotoPayload is the payload of rider.photo_updated. It never carries
// image bytes.
type RiderPhotoPayload struct {
	RiderID string `json:"riderId"`
}

// RiderAreasPayload is the payload of rider.areas_changed: the rider's full
// area set after the change (home area included).
type RiderAreasPayload struct {
	RiderID string   `json:"riderId"`
	Areas   []string `json:"areas"`
}

// NotificationPayload is the payload of notification.created. The hub sends
// it only to the connection of UserID.
type NotificationPayload struct {
	ID         string    `json:"id"`
	UserID     string    `json:"userId"`
	OrderID    string    `json:"orderId"`
	TrackingID string    `json:"trackingId"`
	Text       string    `json:"text"`
	CreatedAt  time.Time `json:"createdAt"`
	Status     string    `json:"status"` // order status that caused it
}
