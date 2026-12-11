// Package audit is an Observer subscriber that persists every event.
package audit

import (
	"context"
	"log/slog"
	"time"

	"raasta/internal/events"
)

// EventWriter persists an event.
type EventWriter interface {
	InsertEvent(ctx context.Context, e events.Event) error
}

// AuditLog writes every handled event through an EventWriter.
type AuditLog struct {
	w EventWriter
}

func New(w EventWriter) *AuditLog { return &AuditLog{w: w} }

// Handle writes e with a 5s timeout; errors are logged, never returned.
func (a *AuditLog) Handle(e events.Event) {
	defer func() {
		if r := recover(); r != nil {
			slog.Error("audit panic", "panic", r)
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := a.w.InsertEvent(ctx, e); err != nil {
		slog.Error("audit write failed", "type", string(e.Type), "order_id", e.OrderID, "err", err)
	}
}
