package ws

import (
	"strings"
	"testing"
	"time"

	"raasta/internal/events"
)

// order.photo_added reaches dispatchers and the public tracker of that order
// only, and carries no image bytes.
func TestPhotoAddedForwarded(t *testing.T) {
	h, srv := setup(t)
	disp := dial(t, srv, "token=disp")
	pub := dial(t, srv, "trackingId=PK-1")
	waitCount(t, h, 2)
	h.Handle(events.Event{Type: events.OrderPhotoAdded, OrderID: "o2", Payload: events.PhotoAddedPayload{OrderID: "o2", Stage: "pickup", TakenAt: time.Now()}})
	h.Handle(events.Event{Type: events.OrderPhotoAdded, OrderID: "o1", Payload: events.PhotoAddedPayload{OrderID: "o1", Stage: "delivery", TakenAt: time.Now()}})
	m := read(t, pub)
	if m.Type != "order.photo_added" || !strings.Contains(string(m.Payload), `"stage":"delivery"`) || !strings.Contains(string(m.Payload), `"o1"`) {
		t.Fatalf("public got %+v", m)
	}
	if m := read(t, disp); m.Type != "order.photo_added" || !strings.Contains(string(m.Payload), `"o2"`) {
		t.Fatalf("dispatcher first msg %+v", m)
	}
}
