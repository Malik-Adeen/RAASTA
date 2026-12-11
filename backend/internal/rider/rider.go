// Package rider holds the Rider entity and RiderService (location updates,
// rider management). RiderService publishes rider.location on the bus.
package rider

import (
	"context"
	"errors"
	"time"

	"raasta/internal/geo"
)

var (
	ErrNotFound   = errors.New("rider not found")
	ErrValidation = errors.New("validation failed")
	ErrEmailTaken = errors.New("email already registered")
	// ErrInvalidAreas: an empty list or a name that is not in the gazetteer
	// (handlers map it to 422).
	ErrInvalidAreas = errors.New("invalid areas")

	// Photo errors. Handlers map them to 413 and 415.
	ErrPhotoTooLarge = errors.New("photo too large")
	ErrPhotoType     = errors.New("photo must be a jpeg, png or webp image")
)

// MaxPhotoBytes is the server-side size limit of a rider photo (2 MiB).
const MaxPhotoBytes = 2 << 20

// Rider is a user with role rider plus the riders row. Load is derived:
// count of the rider's orders in assigned/picked_up/in_transit/out_for_delivery.
type Rider struct {
	ID         string     `json:"id"` // = users.id
	Name       string     `json:"name"`
	Phone      string     `json:"phone"`
	Vehicle    string     `json:"vehicle"` // bike | van
	Zone       string     `json:"zone"`    // home area: the rider's base, always in Areas
	Areas      []string   `json:"areas"`   // every area the rider covers (home included), sorted
	Active     bool       `json:"active"`
	LastLat    *float64   `json:"lastLat,omitempty"`
	LastLng    *float64   `json:"lastLng,omitempty"`
	LastSeenAt *time.Time `json:"lastSeenAt,omitempty"`
	Load       int        `json:"load"`
	HasPhoto   bool       `json:"hasPhoto"` // the bytes are never in the list/get query
}

// DayStats is a rider's counters for one calendar day (GET /riders/me).
type DayStats struct {
	DeliveredCount int `json:"deliveredCount"`
	FailedCount    int `json:"failedCount"`
	// CodCollectedPKR sums pricePkr of COD orders delivered in the day.
	CodCollectedPKR int `json:"codCollectedPkr"`
	// ActiveCount is the current load (assigned .. out_for_delivery), not a
	// per-day figure.
	ActiveCount int `json:"activeCount"`
}

// Profile is the rider's own view of themself: the Rider plus today's stats.
type Profile struct {
	Rider
	Today DayStats `json:"today"`
}

// HasPosition reports whether the rider has sent at least one location.
func (r Rider) HasPosition() bool { return r.LastLat != nil && r.LastLng != nil }

// NewRider is the input to create a rider account (admin).
type NewRider struct {
	Name, Email, Phone string
	PasswordHash       string
	Vehicle, Zone      string // Zone is the home area
	// Areas is the full coverage set. RiderService.Create fills it (default
	// [Zone]) and always includes Zone.
	Areas []string
}

// AreaRider is a rider as shown on the coverage page.
type AreaRider struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	HasPhoto bool   `json:"hasPhoto"`
}

// AreaUsage is what the store knows about one area: the active riders that
// cover it and the orders whose zone is the area.
type AreaUsage struct {
	Riders        []AreaRider
	WaitingOrders int // booked / at_hub / rescheduled with no rider
	ActiveOrders  int // assigned / picked_up / in_transit / out_for_delivery
}

// RiderTask is one order a rider is working on (live map card).
type RiderTask struct {
	OrderID    string `json:"orderId"`
	TrackingID string `json:"trackingId"`
	Status     string `json:"status"`
	DropArea   string `json:"dropArea"`
	RiderID    string `json:"-"`
}

// Live statuses of a rider on the map.
const (
	LiveFree    = "free"
	LiveBusy    = "busy"
	LiveOffline = "offline"
)

// OfflineAfter is how long without a location ping makes a rider offline.
const OfflineAfter = 10 * time.Minute

// LiveRider is an active rider with position, state and tasks (GET /riders/live).
type LiveRider struct {
	ID            string      `json:"id"`
	Name          string      `json:"name"`
	Vehicle       string      `json:"vehicle"`
	Zone          string      `json:"zone"`
	Areas         []string    `json:"areas"`
	HasPhoto      bool        `json:"hasPhoto"`
	LastLat       *float64    `json:"lastLat,omitempty"`
	LastLng       *float64    `json:"lastLng,omitempty"`
	LastSeenAt    *time.Time  `json:"lastSeenAt,omitempty"`
	Status        string      `json:"status"` // free | busy | offline
	CurrentTask   *RiderTask  `json:"currentTask"`
	AssignedTasks []RiderTask `json:"assignedTasks"`
}

// AreaCoverage is one gazetteer area with its coverage (GET /areas).
type AreaCoverage struct {
	Name          string      `json:"name"`
	Center        geo.Point   `json:"center"`
	Riders        []AreaRider `json:"riders"`
	WaitingOrders int         `json:"waitingOrders"`
	ActiveOrders  int         `json:"activeOrders"`
}

// Repository is implemented by store.RidersRepo.
type Repository interface {
	// Create inserts users(role=rider) + riders in one transaction.
	// Unique email violation -> ErrEmailTaken.
	Create(ctx context.Context, n NewRider) (Rider, error)
	Get(ctx context.Context, id string) (Rider, error) // ErrNotFound
	List(ctx context.Context) ([]Rider, error)
	ListAvailable(ctx context.Context) ([]Rider, error) // active = true
	SetActive(ctx context.Context, id string, active bool) error
	// SetRiderAreas replaces the rider's area set in one transaction;
	// ErrNotFound if the rider does not exist.
	SetRiderAreas(ctx context.Context, riderID string, areas []string) error
	// ActiveTasks returns the in-progress orders (assigned .. out_for_delivery)
	// of every active rider in one query.
	ActiveTasks(ctx context.Context) ([]RiderTask, error)
	// AreaUsage returns per-area rider coverage (active riders only) and order
	// counts, keyed by area name. Areas with nothing are absent.
	AreaUsage(ctx context.Context) (map[string]AreaUsage, error)
	// SetRiderPhoto stores (or replaces) the verification photo; ErrNotFound if
	// the rider does not exist.
	SetRiderPhoto(ctx context.Context, riderID, contentType string, data []byte) error
	// RiderPhoto returns the stored photo; ErrNotFound if the rider or the
	// photo does not exist.
	RiderPhoto(ctx context.Context, riderID string) (data []byte, contentType string, err error)
	// DayStats counts the rider's deliveries and failures whose status event
	// falls in [from, to) plus the current active load.
	DayStats(ctx context.Context, riderID string, from, to time.Time) (DayStats, error)
	// SaveLocation inserts rider_locations and updates riders.last_lat/lng/seen_at.
	SaveLocation(ctx context.Context, riderID string, orderID *string, lat, lng float64, at time.Time) error
}
