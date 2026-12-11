package order

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"time"

	"raasta/internal/events"
)

// PhotoStage says when in the parcel's life a photo was taken.
type PhotoStage string

const (
	StagePickup   PhotoStage = "pickup"   // rider collected the parcel
	StageDelivery PhotoStage = "delivery" // parcel handed to the recipient
)

// MaxPhotoBytes is the server-side size limit of one photo (2 MiB).
const MaxPhotoBytes = 2 << 20

// Photo errors. Handlers map them to 409, 413 and 415.
var (
	ErrPhotoNotAllowed = errors.New("photo not allowed in this order status")
	ErrPhotoTooLarge   = errors.New("photo too large")
	ErrPhotoType       = errors.New("photo must be a jpeg, png or webp image")
)

// ValidStage reports whether s is a known stage.
func ValidStage(s PhotoStage) bool { return s == StagePickup || s == StageDelivery }

// PhotoMeta describes a stored photo (never the bytes).
type PhotoMeta struct {
	Stage   PhotoStage `json:"stage"`
	TakenAt time.Time  `json:"takenAt"`
}

// PhotoView is PhotoMeta plus the public URL, as sent to clients.
type PhotoView struct {
	Stage   PhotoStage `json:"stage"`
	TakenAt time.Time  `json:"takenAt"`
	URL     string     `json:"url"`
}

// PhotoURL is the public URL of a photo; v busts caches after a re-upload.
func PhotoURL(trackingID string, m PhotoMeta) string {
	return fmt.Sprintf("/api/v1/track/%s/photos/%s?v=%d", url.PathEscape(trackingID), m.Stage, m.TakenAt.Unix())
}

// PhotoViews converts metas to client views; the result is never nil.
func PhotoViews(trackingID string, metas []PhotoMeta) []PhotoView {
	out := make([]PhotoView, 0, len(metas))
	for _, m := range metas {
		out = append(out, PhotoView{Stage: m.Stage, TakenAt: m.TakenAt, URL: PhotoURL(trackingID, m)})
	}
	return out
}

func photoAllowed(stage PhotoStage, st Status) bool {
	switch stage {
	case StagePickup:
		switch st {
		case StatusAssigned, StatusPickedUp, StatusAtHub, StatusInTransit:
			return true
		}
	case StageDelivery:
		return st == StatusOutForDelivery || st == StatusDelivered
	}
	return false
}

func photoTypeOK(ct string) bool {
	switch ct {
	case "image/jpeg", "image/png", "image/webp":
		return true
	}
	return false
}

// AddPhoto stores (or replaces) the photo of one stage and publishes
// order.photo_added (no image bytes in the event). riderID is "" for
// dispatcher/admin uploads. Transitions never require a photo here; the rider
// UI enforces it.
func (s *OrderService) AddPhoto(ctx context.Context, orderID string, stage PhotoStage, contentType string, data []byte, riderID string) (PhotoMeta, error) {
	if !ValidStage(stage) {
		return PhotoMeta{}, validationf("unknown photo stage %q", stage)
	}
	if !photoTypeOK(contentType) {
		return PhotoMeta{}, ErrPhotoType
	}
	if len(data) == 0 {
		return PhotoMeta{}, validationf("empty photo")
	}
	if len(data) > MaxPhotoBytes {
		return PhotoMeta{}, ErrPhotoTooLarge
	}
	o, err := s.repo.Get(ctx, orderID)
	if err != nil {
		return PhotoMeta{}, err
	}
	if !photoAllowed(stage, o.Status()) {
		return PhotoMeta{}, fmt.Errorf("%w: %s photo while %s", ErrPhotoNotAllowed, stage, o.Status())
	}
	takenAt, err := s.repo.SavePhoto(ctx, o.ID, stage, contentType, data, riderID)
	if err != nil {
		return PhotoMeta{}, err
	}
	s.bus.Publish(events.Event{
		Type: events.OrderPhotoAdded, OrderID: o.ID, TS: s.now(),
		Payload: events.PhotoAddedPayload{OrderID: o.ID, Stage: string(stage), TakenAt: takenAt},
	})
	return PhotoMeta{Stage: stage, TakenAt: takenAt}, nil
}

// Photos lists the photos of one order (metadata only).
func (s *OrderService) Photos(ctx context.Context, orderID string) ([]PhotoMeta, error) {
	return s.repo.Photos(ctx, orderID)
}

// PhotosFor lists photo metadata for many orders at once (list screens).
func (s *OrderService) PhotosFor(ctx context.Context, orderIDs []string) (map[string][]PhotoMeta, error) {
	if len(orderIDs) == 0 {
		return map[string][]PhotoMeta{}, nil
	}
	return s.repo.PhotosFor(ctx, orderIDs)
}

// PhotoByTracking returns the bytes of one photo of the order with that
// tracking id. ErrNotFound if the order or the photo does not exist.
func (s *OrderService) PhotoByTracking(ctx context.Context, trackingID string, stage PhotoStage) (string, []byte, error) {
	if !ValidStage(stage) {
		return "", nil, ErrNotFound
	}
	o, err := s.repo.GetByTrackingID(ctx, trackingID)
	if err != nil {
		return "", nil, err
	}
	return s.repo.PhotoData(ctx, o.ID, stage)
}
