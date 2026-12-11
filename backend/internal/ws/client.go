package ws

import (
	"context"
	"sync"

	"github.com/coder/websocket"

	"raasta/internal/auth"
)

const (
	sendBuffer = 64
	readLimit  = 4096
)

// client is one browser connection. Its send channel is written by Hub.Handle
// (non-blocking) and drained by exactly one writer goroutine.
type client struct {
	claims auth.Claims
	public bool // trackingId client: no identity, one fixed order
	conn   *websocket.Conn
	send   chan []byte
	done   chan struct{}
	once   sync.Once

	mu   sync.RWMutex
	subs map[string]struct{}
}

func newClient(conn *websocket.Conn, claims auth.Claims, public bool) *client {
	return &client{
		claims: claims,
		public: public,
		conn:   conn,
		send:   make(chan []byte, sendBuffer),
		done:   make(chan struct{}),
		subs:   make(map[string]struct{}),
	}
}

func (c *client) isStaff() bool {
	return !c.public && (c.claims.Role == auth.RoleDispatcher || c.claims.Role == auth.RoleAdmin)
}

func (c *client) subscribe(orderID string) {
	c.mu.Lock()
	c.subs[orderID] = struct{}{}
	c.mu.Unlock()
}

func (c *client) unsubscribe(orderID string) {
	c.mu.Lock()
	delete(c.subs, orderID)
	c.mu.Unlock()
}

func (c *client) subscribed(orderID string) bool {
	c.mu.RLock()
	_, ok := c.subs[orderID]
	c.mu.RUnlock()
	return ok
}

// enqueue is a non-blocking send; false means the buffer is full (or the
// client is already closed).
func (c *client) enqueue(b []byte) bool {
	select {
	case <-c.done:
		return false
	default:
	}
	select {
	case c.send <- b:
		return true
	default:
		return false
	}
}

// shutdown stops the client once and closes the socket in the background.
func (c *client) shutdown(code websocket.StatusCode, reason string) {
	c.once.Do(func() {
		close(c.done)
		if c.conn != nil {
			go c.conn.Close(code, reason)
		}
	})
}

func (c *client) isClosed() bool {
	select {
	case <-c.done:
		return true
	default:
		return false
	}
}

// writeLoop is the single writer: queued messages plus periodic pings.
func (c *client) writeLoop(ctx context.Context) {
	ping := newTicker(pingEvery)
	defer ping.Stop()
	for {
		select {
		case <-c.done:
			return
		case b := <-c.send:
			wctx, cancel := context.WithTimeout(ctx, writeTimeout)
			err := c.conn.Write(wctx, websocket.MessageText, b)
			cancel()
			if err != nil {
				c.shutdown(websocket.StatusInternalError, "write failed")
				return
			}
		case <-ping.C:
			pctx, cancel := context.WithTimeout(ctx, writeTimeout)
			err := c.conn.Ping(pctx)
			cancel()
			if err != nil {
				c.shutdown(websocket.StatusGoingAway, "ping failed")
				return
			}
		}
	}
}
