// Package relay carries bus events between API replicas through PostgreSQL
// LISTEN/NOTIFY, so a WebSocket on one replica sees events published on
// another (for example a rider ping that landed on replica A reaching a
// tracking page connected to replica B).
//
// Pattern: Observer. Relay is one more events.Handler on the in-process Bus
// (the Subject). It forwards every local event to the channel "raasta_events"
// with pg_notify, and a listener goroutine hands events that other replicas
// sent to the local WebSocket hub only. Remote events never go back on the
// local Bus, so audit, alerts, ETA and notifications run exactly once, on the
// replica that published the event.
package relay

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"raasta/internal/events"
)

// Channel is the Postgres NOTIFY channel.
const Channel = "raasta_events"

// maxPayload stays under Postgres' 8000-byte NOTIFY limit.
const maxPayload = 7900

// envelope is the NOTIFY payload.
type envelope struct {
	Origin  string          `json:"o"`
	Type    string          `json:"t"`
	OrderID string          `json:"id,omitempty"`
	TS      time.Time       `json:"ts"`
	Payload json.RawMessage `json:"p"`
}

// Relay forwards local events to the other replicas and delivers theirs to
// local (the WebSocket hub).
type Relay struct {
	pool   *pgxpool.Pool
	local  events.Handler
	origin string
}

// New builds a Relay with a random origin id for this process.
func New(pool *pgxpool.Pool, local events.Handler) *Relay {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return &Relay{pool: pool, local: local, origin: hex.EncodeToString(b)}
}

// Handle implements events.Handler: it publishes a local event to the other
// replicas. It runs on the Bus's goroutine for this subscriber, so a slow
// database only delays relayed events, never the publisher.
func (r *Relay) Handle(e events.Event) {
	b, err := encode(r.origin, e)
	if err != nil {
		slog.Warn("relay: encode", "type", string(e.Type), "err", err)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if _, err := r.pool.Exec(ctx, "SELECT pg_notify($1, $2)", Channel, string(b)); err != nil {
		slog.Warn("relay: notify", "type", string(e.Type), "err", err)
	}
}

// Run listens for other replicas' events until ctx ends, reconnecting with
// back-off if the connection drops.
func (r *Relay) Run(ctx context.Context) {
	wait := time.Second
	for ctx.Err() == nil {
		err := r.listen(ctx)
		if ctx.Err() != nil {
			return
		}
		slog.Warn("relay: listener stopped, retrying", "err", err, "in", wait)
		select {
		case <-ctx.Done():
			return
		case <-time.After(wait):
		}
		if wait < 30*time.Second {
			wait *= 2
		}
	}
}

func (r *Relay) listen(ctx context.Context) error {
	pc, err := r.pool.Acquire(ctx)
	if err != nil {
		return err
	}
	conn := pc.Hijack() // LISTEN state must not go back to the pool
	defer conn.Close(context.Background())
	if _, err := conn.Exec(ctx, "LISTEN "+Channel); err != nil {
		return err
	}
	slog.Info("relay: listening", "channel", Channel, "origin", r.origin)
	for {
		n, err := conn.WaitForNotification(ctx)
		if err != nil {
			return err
		}
		e, origin, err := decode([]byte(n.Payload))
		if err != nil {
			slog.Warn("relay: decode", "err", err)
			continue
		}
		if origin == r.origin {
			continue // our own event: the hub already got it from the Bus
		}
		r.local.Handle(e)
	}
}

func encode(origin string, e events.Event) ([]byte, error) {
	p, err := json.Marshal(e.Payload)
	if err != nil {
		return nil, err
	}
	b, err := json.Marshal(envelope{Origin: origin, Type: string(e.Type), OrderID: e.OrderID, TS: e.TS, Payload: p})
	if err != nil {
		return nil, err
	}
	if len(b) > maxPayload {
		return nil, errors.New("event too large for NOTIFY")
	}
	return b, nil
}

// decode rebuilds the Event. Payloads the hub inspects for routing come back
// as their Go types; every other payload stays raw JSON, which the hub writes
// to the socket unchanged.
func decode(b []byte) (events.Event, string, error) {
	var env envelope
	if err := json.Unmarshal(b, &env); err != nil {
		return events.Event{}, "", err
	}
	e := events.Event{Type: events.EventType(env.Type), OrderID: env.OrderID, TS: env.TS}
	switch e.Type {
	case events.OrderAssigned:
		var p events.AssignedPayload
		if err := json.Unmarshal(env.Payload, &p); err != nil {
			return events.Event{}, "", err
		}
		e.Payload = p
	case events.NotificationCreated:
		var p events.NotificationPayload
		if err := json.Unmarshal(env.Payload, &p); err != nil {
			return events.Event{}, "", err
		}
		e.Payload = p
	default:
		e.Payload = env.Payload
	}
	return e, env.Origin, nil
}
