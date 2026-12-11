package order

import (
	"context"
	"errors"
	"time"

	"raasta/internal/events"
	"raasta/internal/geo"
)

// Service-level errors. Handlers map them to HTTP codes:
// ErrNotFound 404, ErrValidation 400, ErrConflict 409, ErrIllegalTransition 409,
// ErrInvalidOTP 422, ErrPhotoNotAllowed 409, ErrPhotoTooLarge 413, ErrPhotoType 415, ErrReasonRequired/ErrRiderRequired 400, ErrUnknownAction 400.
var (
	ErrNotFound      = errors.New("not found")
	ErrValidation    = errors.New("validation failed") // wrap: fmt.Errorf("%w: weight must be > 0", ErrValidation)
	ErrConflict      = errors.New("order was changed concurrently")
	ErrUnknownAction = errors.New("unknown action")
	ErrDuplicate     = errors.New("duplicate tracking id")
	ErrRiderNotFound = errors.New("rider not found")
	ErrHubNotFound   = errors.New("hub not found")
)

// QuoteRequest is what PricingService needs to price a parcel.
type QuoteRequest struct {
	Pickup, Drop Location
	Parcel       ParcelSpec
	ServiceType  ServiceType
}

// Quote is PricingService's answer.
type Quote struct {
	PricePKR   int     `json:"pricePkr"`
	DistanceKm float64 `json:"distanceKm"`
}

// Quoter is implemented by pricing.PricingService (interface here so that
// order does not import pricing).
type Quoter interface {
	Quote(ctx context.Context, r QuoteRequest) (Quote, error)
}

// Publisher is implemented by *events.Bus.
type Publisher interface {
	Publish(e events.Event)
}

// ListFilter for Repository.List. Zero values mean "no filter".
type ListFilter struct {
	Statuses   []Status
	CustomerID string // customer "my parcels"
	RiderID    string
	Zone       string
	Search     string // matches tracking_id, recipient_name, sender_name (ILIKE)
	From, To   *time.Time
	// ByUpdated sorts by updated_at DESC (rider history) instead of created_at.
	ByUpdated bool
	Limit     int // default 20, max 100
	Offset    int
}

// TimelineEntry is one row of order_events for the order detail view.
type TimelineEntry struct {
	Type       string    `json:"type"`
	FromStatus string    `json:"from,omitempty"`
	ToStatus   string    `json:"to,omitempty"`
	Payload    any       `json:"payload,omitempty"`
	At         time.Time `json:"at"`
}

// Repository is implemented by store.OrdersRepo (dependency inversion: store
// imports order, never the other way round).
type Repository interface {
	// Create inserts o (ID, CreatedAt, UpdatedAt are set on o) and its route
	// points. Returns ErrDuplicate on tracking_id unique violation.
	Create(ctx context.Context, o *Order, route []geo.Point) error
	// Get / GetByTrackingID return the order with its State already set via
	// StateFor and the delivery OTP loaded. ErrNotFound if missing.
	Get(ctx context.Context, id string) (*Order, error)
	GetByTrackingID(ctx context.Context, trackingID string) (*Order, error)
	// UpdateState persists status, rider_id, hub_id, updated_at with
	// optimistic concurrency: WHERE id = o.ID AND status = from. Zero rows ->
	// ErrConflict. FK violation on rider_id -> ErrRiderNotFound, on hub_id ->
	// ErrHubNotFound. When the new status is delivered it also inserts a
	// proofs row (kind 'otp', verified_at now) in the same transaction.
	UpdateState(ctx context.Context, o *Order, from Status) error
	// List returns one page and the total count matching f.
	List(ctx context.Context, f ListFilter) ([]*Order, int, error)
	Route(ctx context.Context, orderID string) ([]geo.Point, error)
	Timeline(ctx context.Context, orderID string) ([]TimelineEntry, error)
	// SavePhoto upserts the (order, stage) photo into proofs (kind 'photo')
	// and returns its created_at. riderID "" stores NULL (dispatcher upload).
	SavePhoto(ctx context.Context, orderID string, stage PhotoStage, contentType string, data []byte, riderID string) (time.Time, error)
	// Photos lists photo metadata of one order, oldest first (never nil).
	Photos(ctx context.Context, orderID string) ([]PhotoMeta, error)
	// PhotosFor is Photos for many orders (list screens).
	PhotosFor(ctx context.Context, orderIDs []string) (map[string][]PhotoMeta, error)
	// PhotoData returns the stored bytes; ErrNotFound if none.
	PhotoData(ctx context.Context, orderID string, stage PhotoStage) (contentType string, data []byte, err error)
}

// BookRequest is the input of OrderService.Book.
type BookRequest struct {
	CustomerID   string
	Sender       Contact
	Recipient    Contact
	Pickup, Drop Location // Lat/Lng both 0 -> geocoded from Address
	Parcel       ParcelSpec
	ServiceType  ServiceType
	PaymentType  PaymentType
	Zone         string // optional; derived with geo.ZoneOf(pickup) if empty
}

// Action is a transition action name from POST /orders/{id}/transition.
type Action string

const (
	ActionReceiveAtHub   Action = "receive_at_hub"
	ActionPickUp         Action = "pickup"
	ActionDepart         Action = "depart"
	ActionOutForDelivery Action = "out_for_delivery"
	ActionDeliver        Action = "deliver"
	ActionFail           Action = "fail"
	ActionReschedule     Action = "reschedule"
	ActionReturn         Action = "return"
	ActionCancel         Action = "cancel"
)

// TransitionRequest is the input of OrderService.Transition.
type TransitionRequest struct {
	Action Action
	Reason string // fail
	OTP    string // deliver
	HubID  string // receive_at_hub
}

// TrackView is the public tracking view (no OTP, no phone numbers).
type TrackView struct {
	TrackingID  string          `json:"trackingId"`
	OrderID     string          `json:"orderId"`
	Status      Status          `json:"status"`
	ServiceType ServiceType     `json:"serviceType"`
	Pickup      geo.Point       `json:"pickup"`
	Drop        geo.Point       `json:"drop"`
	PickupArea  string          `json:"pickupArea"`
	DropArea    string          `json:"dropArea"`
	Parcel      ParcelSpec      `json:"parcel"`
	EtaAt       *time.Time      `json:"etaAt,omitempty"`
	Route       []geo.Point     `json:"route"`
	Timeline    []TimelineEntry `json:"timeline"`
	Photos      []PhotoView     `json:"photos"`
	// Rider is set only while the parcel is with the rider (see
	// riderVisible); first name, vehicle and photo flag, never phone or email.
	Rider *TrackRider `json:"rider,omitempty"`
}

// TrackRider is the public view of the assigned rider.
type TrackRider struct {
	Name     string `json:"name"` // first name only on the wire
	Vehicle  string `json:"vehicle"`
	HasPhoto bool   `json:"hasPhoto"`
}

// RiderLookup is the slice of the riders store that OrderService needs for the
// public tracking page. Implemented by store.RidersRepo; optional (without it
// the track view has no rider).
type RiderLookup interface {
	// TrackRider returns name (full), vehicle and photo flag; ErrNotFound if missing.
	TrackRider(ctx context.Context, riderID string) (TrackRider, error)
	// RiderPhoto returns the photo; the error is ErrNotFound-like when there is none.
	RiderPhoto(ctx context.Context, riderID string) (data []byte, contentType string, err error)
}
