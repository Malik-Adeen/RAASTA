// Package ws holds Hub, an Observer (events.Handler) that pushes bus events to
// browsers over WebSocket. Pattern: Observer (see events/bus.go).
package ws

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"

	"raasta/internal/auth"
	"raasta/internal/events"
)

const (
	writeTimeout = 5 * time.Second
	pingEvery    = 30 * time.Second
)

func newTicker(d time.Duration) *time.Ticker { return time.NewTicker(d) }

// TokenVerifier validates a JWT (implemented by the auth service).
type TokenVerifier interface {
	Verify(token string) (auth.Claims, error)
}

// OrderLookup resolves orders for the hub (adapter over the orders repo).
type OrderLookup interface {
	OrderIDByTracking(ctx context.Context, trackingID string) (string, error)
	Parties(ctx context.Context, orderID string) (customerID, riderID string, err error)
}

// Hub fans bus events out to connected clients.
type Hub struct {
	verifier TokenVerifier
	lookup   OrderLookup
	origins  []string

	mu      sync.RWMutex
	clients map[*client]struct{}
}

// NewHub builds a Hub. Empty allowedOrigins means same-origin only.
func NewHub(v TokenVerifier, l OrderLookup, allowedOrigins []string) *Hub {
	return &Hub{verifier: v, lookup: l, origins: allowedOrigins, clients: make(map[*client]struct{})}
}

// Count returns the number of connected clients.
func (h *Hub) Count() int {
	h.mu.RLock()
	defer h.mu.RUnlock()
	return len(h.clients)
}

// Close disconnects every client (graceful shutdown).
func (h *Hub) Close() {
	h.mu.Lock()
	cs := make([]*client, 0, len(h.clients))
	for c := range h.clients {
		cs = append(cs, c)
	}
	h.clients = make(map[*client]struct{})
	h.mu.Unlock()
	for _, c := range cs {
		c.shutdown(websocket.StatusGoingAway, "server shutting down")
	}
}

func (h *Hub) add(c *client) {
	h.mu.Lock()
	h.clients[c] = struct{}{}
	h.mu.Unlock()
}

func (h *Hub) remove(c *client) {
	h.mu.Lock()
	delete(h.clients, c)
	h.mu.Unlock()
}

type outMsg struct {
	Type    string    `json:"type"`
	Payload any       `json:"payload"`
	TS      time.Time `json:"ts"`
}

type inMsg struct {
	Type    string `json:"type"`
	OrderID string `json:"orderId"`
}

// Handle implements events.Handler. It never blocks: delivery is a
// non-blocking channel send, and a full buffer drops the client.
func (h *Hub) Handle(e events.Event) {
	ts := e.TS
	if ts.IsZero() {
		ts = time.Now().UTC()
	}
	b, err := json.Marshal(outMsg{Type: string(e.Type), Payload: e.Payload, TS: ts})
	if err != nil {
		slog.Error("ws: marshal event", "type", string(e.Type), "err", err)
		return
	}
	var assignedRider string
	if ap, ok := e.Payload.(events.AssignedPayload); ok && e.Type == events.OrderAssigned {
		assignedRider = ap.RiderID
	}

	var notifyUser string
	if np, ok := e.Payload.(events.NotificationPayload); ok && e.Type == events.NotificationCreated {
		notifyUser = np.UserID
	}

	h.mu.RLock()
	snapshot := make([]*client, 0, len(h.clients))
	for c := range h.clients {
		snapshot = append(snapshot, c)
	}
	h.mu.RUnlock()

	for _, c := range snapshot {
		if e.Type == events.NotificationCreated {
			// Personal: only the addressed user's own authenticated sockets.
			// Never staff broadcast, never public tracking sockets.
			if notifyUser == "" || c.public || c.claims.UserID != notifyUser {
				continue
			}
		} else if !h.wants(c, e, assignedRider) {
			continue
		}
		if !c.enqueue(b) {
			if c.isClosed() {
				continue
			}
			slog.Warn("ws: slow consumer closed", "user", c.claims.UserID)
			h.remove(c)
			c.shutdown(websocket.StatusPolicyViolation, "slow consumer")
		}
	}
}

func (h *Hub) wants(c *client, e events.Event, assignedRider string) bool {
	if c.isStaff() {
		return true
	}
	if e.OrderID == "" {
		return false
	}
	if !c.public && c.claims.Role == auth.RoleRider && assignedRider != "" && assignedRider == c.claims.UserID {
		c.subscribe(e.OrderID)
		return true
	}
	return c.subscribed(e.OrderID)
}

// ServeHTTP handles GET /ws?token=JWT or GET /ws?trackingId=PK-...
func (h *Hub) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	var (
		claims  auth.Claims
		public  bool
		orderID string
	)
	switch {
	case q.Get("token") != "":
		cl, err := h.verifier.Verify(q.Get("token"))
		if err != nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		claims = cl
	case q.Get("trackingId") != "":
		id, err := h.lookup.OrderIDByTracking(r.Context(), q.Get("trackingId"))
		if err != nil || id == "" {
			http.Error(w, "not found", http.StatusNotFound)
			return
		}
		public, orderID = true, id
	default:
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: h.origins})
	if err != nil {
		return // Accept already wrote the error response
	}
	c := newClient(conn, claims, public)
	if public {
		c.subscribe(orderID)
	}
	h.add(c)

	ctx, cancel := context.WithCancel(context.Background())
	defer func() {
		cancel()
		h.remove(c)
		c.shutdown(websocket.StatusNormalClosure, "")
		conn.CloseNow()
	}()
	go func() {
		select {
		case <-c.done:
			cancel()
		case <-ctx.Done():
		}
	}()
	go c.writeLoop(ctx)
	conn.SetReadLimit(readLimit)
	h.readLoop(ctx, c)
}

func (h *Hub) readLoop(ctx context.Context, c *client) {
	for {
		_, data, err := c.conn.Read(ctx)
		if err != nil {
			return
		}
		var m inMsg
		if json.Unmarshal(data, &m) != nil || m.OrderID == "" {
			h.sendError(c, "bad message")
			continue
		}
		switch m.Type {
		case "subscribe":
			if h.allowed(ctx, c, m.OrderID) {
				c.subscribe(m.OrderID)
			} else {
				h.sendError(c, "forbidden")
			}
		case "unsubscribe":
			c.unsubscribe(m.OrderID)
		default:
			h.sendError(c, "unknown type")
		}
	}
}

func (h *Hub) allowed(ctx context.Context, c *client, orderID string) bool {
	if c.public {
		return false
	}
	if c.isStaff() {
		return true
	}
	cust, rider, err := h.lookup.Parties(ctx, orderID)
	if err != nil {
		if !errors.Is(err, context.Canceled) {
			slog.Debug("ws: parties lookup", "err", err)
		}
		return false
	}
	switch c.claims.Role {
	case auth.RoleCustomer:
		return cust != "" && cust == c.claims.UserID
	case auth.RoleRider:
		return rider != "" && rider == c.claims.UserID
	}
	return false
}

func (h *Hub) sendError(c *client, msg string) {
	b, _ := json.Marshal(outMsg{
		Type:    "error",
		Payload: map[string]string{"message": msg},
		TS:      time.Now().UTC(),
	})
	c.enqueue(b)
}
