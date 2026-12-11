package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"raasta/internal/alerts"
)

var _ alerts.Repository = (*AlertsRepo)(nil)

// AlertsRepo persists alerts.
type AlertsRepo struct{ pool *pgxpool.Pool }

func NewAlertsRepo(p *pgxpool.Pool) *AlertsRepo { return &AlertsRepo{pool: p} }

const alertCols = `id::text, COALESCE(order_id::text, ''), kind, message, resolved, created_at`

func scanAlert(row pgx.Row) (alerts.Alert, error) {
	var a alerts.Alert
	err := row.Scan(&a.ID, &a.OrderID, &a.Kind, &a.Message, &a.Resolved, &a.CreatedAt)
	return a, err
}

// Raise inserts unless an unresolved alert of the same kind exists for the order.
func (r *AlertsRepo) Raise(ctx context.Context, orderID, kind, message string) (alerts.Alert, bool, error) {
	a, err := scanAlert(r.pool.QueryRow(ctx,
		`INSERT INTO alerts (order_id, kind, message)
		 SELECT $1::uuid, $2, $3
		 WHERE NOT EXISTS (SELECT 1 FROM alerts WHERE order_id = $1::uuid AND kind = $2 AND NOT resolved)
		   AND NOT EXISTS (SELECT 1 FROM alerts WHERE order_id = $1::uuid AND kind = $2
		                   AND kind IN ('unassigned','delayed') AND resolution = 'dismissed'
		                   AND resolved_at > now() - make_interval(secs => $4::float8))
		 RETURNING `+alertCols, orderID, kind, message, alerts.DismissSnooze.Seconds()))
	if errors.Is(err, pgx.ErrNoRows) {
		return alerts.Alert{}, false, nil
	}
	if err != nil {
		return alerts.Alert{}, false, err
	}
	return a, true, nil
}

func (r *AlertsRepo) List(ctx context.Context, onlyOpen bool, limit int) ([]alerts.Alert, error) {
	if limit <= 0 {
		limit = 100
	}
	rows, err := r.pool.Query(ctx,
		`SELECT `+alertCols+` FROM alerts WHERE ($1 = false OR NOT resolved)
		 ORDER BY created_at DESC LIMIT $2`, onlyOpen, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []alerts.Alert{}
	for rows.Next() {
		a, err := scanAlert(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// Resolve dismisses one alert (resolution "dismissed"); the sweep then leaves
// the same kind alone for alerts.DismissSnooze. Already-resolved alerts are
// returned unchanged.
func (r *AlertsRepo) Resolve(ctx context.Context, id string) (alerts.Alert, error) {
	a, err := scanAlert(r.pool.QueryRow(ctx,
		`UPDATE alerts SET resolved = true,
		        resolved_at = CASE WHEN resolved THEN resolved_at ELSE now() END,
		        resolution  = CASE WHEN resolved THEN resolution ELSE 'dismissed' END
		 WHERE id = $1::uuid RETURNING `+alertCols, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return alerts.Alert{}, alerts.ErrNotFound
	}
	return a, err
}

// ResolveForOrder auto-resolves the open alerts of the given kinds for an
// order (resolution "auto", no snooze) and returns the ones it closed.
func (r *AlertsRepo) ResolveForOrder(ctx context.Context, orderID string, kinds ...string) ([]alerts.Alert, error) {
	if len(kinds) == 0 {
		return nil, nil
	}
	rows, err := r.pool.Query(ctx,
		`UPDATE alerts SET resolved = true, resolved_at = now(), resolution = 'auto'
		 WHERE order_id = $1::uuid AND kind = ANY($2) AND NOT resolved
		 RETURNING `+alertCols, orderID, kinds)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []alerts.Alert{}
	for rows.Next() {
		a, err := scanAlert(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (r *AlertsRepo) UnassignedOlderThan(ctx context.Context, d time.Duration) ([]string, error) {
	return r.ids(ctx,
		`SELECT id::text FROM orders
		 WHERE status IN ('booked','at_hub','rescheduled') AND rider_id IS NULL
		   AND updated_at < now() - make_interval(secs => $1::float8)`, d.Seconds())
}

func (r *AlertsRepo) OverdueETA(ctx context.Context) ([]string, error) {
	return r.ids(ctx,
		`SELECT id::text FROM orders
		 WHERE eta_at < now() AND status NOT IN ('delivered','returned_to_sender','cancelled','failed')`)
}

func (r *AlertsRepo) ids(ctx context.Context, q string, args ...any) ([]string, error) {
	rows, err := r.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}
