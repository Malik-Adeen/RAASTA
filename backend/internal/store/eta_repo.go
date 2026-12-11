package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"raasta/internal/eta"
	"raasta/internal/geo"
)

var _ eta.Repository = (*ETARepo)(nil)

// ETARepo reads drop points and stores ETAs.
type ETARepo struct{ pool *pgxpool.Pool }

func NewETARepo(p *pgxpool.Pool) *ETARepo { return &ETARepo{pool: p} }

// Destination returns the drop point, status and current ETA of an order.
func (r *ETARepo) Destination(ctx context.Context, orderID string) (geo.Point, string, *time.Time, error) {
	var lat, lng *float64
	var status string
	var etaAt *time.Time
	err := r.pool.QueryRow(ctx,
		`SELECT drop_lat::float8, drop_lng::float8, status, eta_at FROM orders WHERE id = $1::uuid`, orderID).
		Scan(&lat, &lng, &status, &etaAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return geo.Point{}, "", nil, errors.New("order not found")
		}
		return geo.Point{}, "", nil, err
	}
	if lat == nil || lng == nil {
		// No coordinates: report a non-trackable status so ETAService skips it.
		return geo.Point{}, "booked", etaAt, nil
	}
	return geo.Point{Lat: *lat, Lng: *lng}, status, etaAt, nil
}

func (r *ETARepo) SaveETA(ctx context.Context, orderID string, t time.Time) error {
	_, err := r.pool.Exec(ctx, `UPDATE orders SET eta_at = $2 WHERE id = $1::uuid`, orderID, t)
	return err
}
