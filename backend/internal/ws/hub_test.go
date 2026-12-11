package ws

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/coder/websocket/wsjson"

	"raasta/internal/auth"
	"raasta/internal/events"
)

type fakeVerifier map[string]auth.Claims

func (f fakeVerifier) Verify(t string) (auth.Claims, error) {
	if c, ok := f[t]; ok {
		return c, nil
	}
	return auth.Claims{}, auth.ErrInvalidToken
}

type fakeLookup struct {
	tracking map[string]string    // trackingId -> orderId
	parties  map[string][2]string // orderId -> customer, rider
}

func (f fakeLookup) OrderIDByTracking(_ context.Context, t string) (string, error) {
	if id, ok := f.tracking[t]; ok {
		return id, nil
	}
	return "", errors.New("not found")
}

func (f fakeLookup) Parties(_ context.Context, o string) (string, string, error) {
	p, ok := f.parties[o]
	if !ok {
		return "", "", errors.New("not found")
	}
	return p[0], p[1], nil
}

type msg struct {
	Type    string          `json:"type"`
	Payload json.RawMessage `json:"payload"`
	TS      string          `json:"ts"`
}

func setup(t *testing.T) (*Hub, *httptest.Server) {
	t.Helper()
	h := NewHub(
		fakeVerifier{
			"disp":  {UserID: "d1", Role: auth.RoleDispatcher},
			"cust":  {UserID: "c1", Role: auth.RoleCustomer},
			"rider": {UserID: "r1", Role: auth.RoleRider},
		},
		fakeLookup{
			tracking: map[string]string{"PK-1": "o1"},
			parties:  map[string][2]string{"o1": {"c1", "r1"}, "o2": {"c2", "r2"}},
		},
		nil,
	)
	srv := httptest.NewServer(h)
	t.Cleanup(func() { h.Close(); srv.Close() })
	return h, srv
}

func dial(t *testing.T, srv *httptest.Server, query string) *websocket.Conn {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	c, _, err := websocket.Dial(ctx, "ws"+strings.TrimPrefix(srv.URL, "http")+"/?"+query, nil)
	if err != nil {
		t.Fatalf("dial %q: %v", query, err)
	}
	t.Cleanup(func() { c.CloseNow() })
	return c
}

func read(t *testing.T, c *websocket.Conn) msg {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	var m msg
	if err := wsjson.Read(ctx, c, &m); err != nil {
		t.Fatalf("read: %v", err)
	}
	return m
}

func waitCount(t *testing.T, h *Hub, n int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if h.Count() == n {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("hub count = %d, want %d", h.Count(), n)
}

func send(t *testing.T, c *websocket.Conn, v any) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := wsjson.Write(ctx, c, v); err != nil {
		t.Fatal(err)
	}
}

func TestDispatcherReceivesAll(t *testing.T) {
	h, srv := setup(t)
	c := dial(t, srv, "token=disp")
	waitCount(t, h, 1)
	h.Handle(events.Event{Type: events.OrderStatusChanged, OrderID: "o1", Payload: events.StatusChangedPayload{OrderID: "o1", To: "picked_up"}})
	h.Handle(events.Event{Type: events.RiderLocation, Payload: events.LocationPayload{RiderID: "r9", Lat: 1, Lng: 2}})
	m := read(t, c)
	if m.Type != "order.status_changed" || m.TS == "" || !strings.Contains(string(m.Payload), `"to":"picked_up"`) {
		t.Fatalf("bad msg %+v", m)
	}
	if m2 := read(t, c); m2.Type != "rider.location" {
		t.Fatalf("got %s", m2.Type)
	}
}

func TestPublicTrackingOnlyOwnOrder(t *testing.T) {
	h, srv := setup(t)
	c := dial(t, srv, "trackingId=PK-1")
	waitCount(t, h, 1)
	h.Handle(events.Event{Type: events.OrderETAChanged, OrderID: "o2", Payload: events.ETAPayload{OrderID: "o2"}})
	h.Handle(events.Event{Type: events.AlertRaised, Payload: events.AlertPayload{Kind: "failed"}})
	// The first message received must be the o1 event: o2 and the
	// order-less alert were filtered out before it.
	h.Handle(events.Event{Type: events.OrderETAChanged, OrderID: "o1", Payload: events.ETAPayload{OrderID: "o1"}})
	if m := read(t, c); m.Type != "order.eta_changed" || !strings.Contains(string(m.Payload), `"o1"`) {
		t.Fatalf("bad msg %+v", m)
	}
	// Public clients cannot subscribe to other orders.
	send(t, c, map[string]string{"type": "subscribe", "orderId": "o2"})
	if m := read(t, c); m.Type != "error" || !strings.Contains(string(m.Payload), "forbidden") {
		t.Fatalf("want forbidden, got %+v", m)
	}
}

func TestCustomerSubscribe(t *testing.T) {
	h, srv := setup(t)
	c := dial(t, srv, "token=cust")
	waitCount(t, h, 1)

	send(t, c, map[string]string{"type": "subscribe", "orderId": "o2"})
	if m := read(t, c); m.Type != "error" || !strings.Contains(string(m.Payload), "forbidden") {
		t.Fatalf("want forbidden, got %+v", m)
	}
	send(t, c, map[string]string{"type": "subscribe", "orderId": "o1"})
	// Subscribe is processed asynchronously: wait until the hub sees it.
	deadline := time.Now().Add(2 * time.Second)
	for !hubHasSub(h, "o1") {
		if time.Now().After(deadline) {
			t.Fatal("subscription never registered")
		}
		time.Sleep(5 * time.Millisecond)
	}
	h.Handle(events.Event{Type: events.OrderStatusChanged, OrderID: "o2", Payload: events.StatusChangedPayload{OrderID: "o2"}})
	h.Handle(events.Event{Type: events.OrderStatusChanged, OrderID: "o1", Payload: events.StatusChangedPayload{OrderID: "o1"}})
	if m := read(t, c); m.Type != "order.status_changed" || !strings.Contains(string(m.Payload), `"o1"`) {
		t.Fatalf("got %+v", m)
	}
}

func hubHasSub(h *Hub, orderID string) bool {
	h.mu.RLock()
	defer h.mu.RUnlock()
	for c := range h.clients {
		if c.subscribed(orderID) {
			return true
		}
	}
	return false
}

func TestRiderAutoSubscribedOnAssign(t *testing.T) {
	h, srv := setup(t)
	c := dial(t, srv, "token=rider")
	waitCount(t, h, 1)
	// Not assigned to o2: nothing delivered.
	h.Handle(events.Event{Type: events.OrderAssigned, OrderID: "o2", Payload: events.AssignedPayload{OrderID: "o2", RiderID: "r2"}})
	// The first message must be o1's assignment (o2's was filtered).
	h.Handle(events.Event{Type: events.OrderAssigned, OrderID: "o1", Payload: events.AssignedPayload{OrderID: "o1", RiderID: "r1"}})
	if m := read(t, c); m.Type != "order.assigned" || !strings.Contains(string(m.Payload), `"o1"`) {
		t.Fatalf("got %+v", m)
	}
	h.Handle(events.Event{Type: events.OrderStatusChanged, OrderID: "o1", Payload: events.StatusChangedPayload{OrderID: "o1"}})
	if m := read(t, c); m.Type != "order.status_changed" {
		t.Fatalf("got %s", m.Type)
	}
}

func TestConnectRejections(t *testing.T) {
	_, srv := setup(t)
	for _, tc := range []struct {
		query string
		want  int
	}{
		{"", http.StatusUnauthorized},
		{"token=bad", http.StatusUnauthorized},
		{"trackingId=PK-nope", http.StatusNotFound},
	} {
		resp, err := http.Get(srv.URL + "/?" + tc.query)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != tc.want {
			t.Errorf("%q: status %d, want %d", tc.query, resp.StatusCode, tc.want)
		}
	}
}

func TestDisconnectRemovesClient(t *testing.T) {
	h, srv := setup(t)
	c := dial(t, srv, "token=disp")
	waitCount(t, h, 1)
	c.Close(websocket.StatusNormalClosure, "")
	waitCount(t, h, 0)
}

func TestSlowClientDoesNotBlockHandle(t *testing.T) {
	h := NewHub(nil, nil, nil)
	slow := newClient(nil, auth.Claims{UserID: "d1", Role: auth.RoleDispatcher}, false)
	h.add(slow) // no writer: the buffer only fills
	start := time.Now()
	for i := 0; i < sendBuffer*3; i++ {
		h.Handle(events.Event{Type: events.RiderLocation, Payload: events.LocationPayload{RiderID: "r1"}})
	}
	if d := time.Since(start); d > time.Second {
		t.Fatalf("Handle took %v", d)
	}
	if !slow.isClosed() {
		t.Fatal("slow client not closed")
	}
	if h.Count() != 0 {
		t.Fatalf("count = %d, want 0", h.Count())
	}
}

func notifEvent(userID string) events.Event {
	return events.Event{Type: events.NotificationCreated, OrderID: "o1",
		Payload: events.NotificationPayload{ID: "n1", UserID: userID, OrderID: "o1", TrackingID: "PK-1", Text: "hi"}}
}

// notification.created is personal: only the addressed user's authenticated
// sockets get it. Staff and public tracking sockets do not, even for o1.
func TestNotificationCreatedOnlyToAddressee(t *testing.T) {
	h, srv := setup(t)
	cust := dial(t, srv, "token=cust")
	disp := dial(t, srv, "token=disp")
	pub := dial(t, srv, "trackingId=PK-1")
	waitCount(t, h, 3)

	h.Handle(notifEvent("c1"))
	m := read(t, cust)
	if m.Type != "notification.created" || !strings.Contains(string(m.Payload), `"userId":"c1"`) {
		t.Fatalf("customer got %+v", m)
	}
	// A different user's notification reaches nobody here. The following
	// sentinel must be the first message the dispatcher and public client see.
	h.Handle(notifEvent("c2"))
	h.Handle(events.Event{Type: events.OrderETAChanged, OrderID: "o1", Payload: events.ETAPayload{OrderID: "o1"}})
	for name, c := range map[string]*websocket.Conn{"dispatcher": disp, "public": pub} {
		if m := read(t, c); m.Type != "order.eta_changed" {
			t.Fatalf("%s received %s", name, m.Type)
		}
	}
	// The customer was never sent c2's notification: the next one is c1's again.
	e2 := notifEvent("c1")
	p := e2.Payload.(events.NotificationPayload)
	p.ID = "n2"
	e2.Payload = p
	h.Handle(e2)
	if m := read(t, cust); m.Type != "notification.created" || !strings.Contains(string(m.Payload), `"id":"n2"`) {
		t.Fatalf("customer got %+v", m)
	}
}
