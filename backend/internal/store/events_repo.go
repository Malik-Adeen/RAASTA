package store

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"raasta/internal/events"
)

// EventsRepo persists domain events into order_events.
type EventsRepo struct {
	pool *pgxpool.Pool
}

func NewEventsRepo(p *pgxpool.Pool) *EventsRepo { return &EventsRepo{pool: p} }

// InsertEvent stores e. order_id is NULL when e.OrderID is empty. from_status
// and to_status are filled for order.status_changed payloads, else NULL.
func (r *EventsRepo) InsertEvent(ctx context.Context, e events.Event) error {
	payload, err := json.Marshal(e.Payload)
	if err != nil {
		return fmt.Errorf("marshal payload: %w", err)
	}
	if e.Payload == nil {
		payload = []byte("{}")
	}
	var orderID *string
	if e.OrderID != "" {
		orderID = &e.OrderID
	}
	var from, to *string
	switch p := e.Payload.(type) {
	case events.StatusChangedPayload:
		from, to = &p.From, &p.To
	case *events.StatusChangedPayload:
		if p != nil {
			from, to = &p.From, &p.To
		}
	}
	_, err = r.pool.Exec(ctx,
		`INSERT INTO order_events (order_id, type, from_status, to_status, payload, created_at)
		 VALUES ($1, $2, $3, $4, $5::jsonb, $6)`,
		orderID, string(e.Type), from, to, string(payload), e.TS)
	return err
}
