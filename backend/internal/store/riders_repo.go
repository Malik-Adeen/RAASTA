package store

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"raasta/internal/geo"
	"raasta/internal/order"
	"raasta/internal/rider"
)

// RidersRepo is the Postgres implementation of rider.Repository.
type RidersRepo struct {
	pool *pgxpool.Pool
}

var (
	_ rider.Repository  = (*RidersRepo)(nil)
	_ order.RiderLookup = (*RidersRepo)(nil)
)

func NewRidersRepo(p *pgxpool.Pool) *RidersRepo { return &RidersRepo{pool: p} }

// Load is derived from orders, so it cannot drift.
const riderSelect = `SELECT r.user_id, u.name, COALESCE(u.phone,''), r.vehicle, COALESCE(r.zone,''),
	r.active, r.last_lat, r.last_lng, r.last_seen_at,
	(SELECT count(*) FROM orders o WHERE o.rider_id = r.user_id
	   AND o.status IN ('assigned','picked_up','in_transit','out_for_delivery')),
	(r.photo IS NOT NULL),
	COALESCE((SELECT array_agg(ra.area ORDER BY ra.area) FROM rider_areas ra WHERE ra.rider_id = r.user_id), '{}'::text[])
	FROM riders r JOIN users u ON u.id = r.user_id`

func scanRider(row pgx.Row) (rider.Rider, error) {
	var r rider.Rider
	err := row.Scan(&r.ID, &r.Name, &r.Phone, &r.Vehicle, &r.Zone, &r.Active,
		&r.LastLat, &r.LastLng, &r.LastSeenAt, &r.Load, &r.HasPhoto, &r.Areas)
	return r, err
}

func (r *RidersRepo) Create(ctx context.Context, n rider.NewRider) (rider.Rider, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return rider.Rider{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var id string
	err = tx.QueryRow(ctx,
		`INSERT INTO users (name, email, phone, password_hash, role)
		 VALUES ($1, $2, NULLIF($3,''), $4, 'rider') RETURNING id`,
		n.Name, strings.ToLower(strings.TrimSpace(n.Email)), n.Phone, n.PasswordHash).Scan(&id)
	if err != nil {
		var pe *pgconn.PgError
		if errors.As(err, &pe) && pe.Code == "23505" {
			return rider.Rider{}, rider.ErrEmailTaken
		}
		return rider.Rider{}, err
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO riders (user_id, vehicle, zone) VALUES ($1, $2, NULLIF($3,''))`,
		id, n.Vehicle, n.Zone); err != nil {
		return rider.Rider{}, err
	}
	areas := n.Areas
	if n.Zone != "" && !hasArea(areas, n.Zone) { // the home area is always covered
		areas = append(append([]string{}, areas...), n.Zone)
	}
	if err := insertAreas(ctx, tx, id, areas); err != nil {
		return rider.Rider{}, err
	}
	out, err := scanRider(tx.QueryRow(ctx, riderSelect+` WHERE r.user_id = $1`, id))
	if err != nil {
		return rider.Rider{}, err
	}
	return out, tx.Commit(ctx)
}

func (r *RidersRepo) Get(ctx context.Context, id string) (rider.Rider, error) {
	out, err := scanRider(r.pool.QueryRow(ctx, riderSelect+` WHERE r.user_id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return rider.Rider{}, rider.ErrNotFound
	}
	var pe *pgconn.PgError
	if errors.As(err, &pe) && pe.Code == "22P02" { // malformed uuid
		return rider.Rider{}, rider.ErrNotFound
	}
	return out, err
}

func (r *RidersRepo) list(ctx context.Context, where string) ([]rider.Rider, error) {
	rows, err := r.pool.Query(ctx, riderSelect+where+` ORDER BY u.name, r.user_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []rider.Rider{}
	for rows.Next() {
		x, err := scanRider(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

func (r *RidersRepo) List(ctx context.Context) ([]rider.Rider, error) { return r.list(ctx, "") }

func (r *RidersRepo) ListAvailable(ctx context.Context) ([]rider.Rider, error) {
	return r.list(ctx, ` WHERE r.active`)
}

func (r *RidersRepo) SetActive(ctx context.Context, id string, active bool) error {
	tag, err := r.pool.Exec(ctx, `UPDATE riders SET active = $2 WHERE user_id = $1`, id, active)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return rider.ErrNotFound
	}
	return nil
}

func hasArea(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func insertAreas(ctx context.Context, tx pgx.Tx, riderID string, areas []string) error {
	for _, a := range areas {
		if _, err := tx.Exec(ctx,
			`INSERT INTO rider_areas (rider_id, area) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
			riderID, a); err != nil {
			return err
		}
	}
	return nil
}

// SetRiderAreas replaces the rider's area set in one transaction.
func (r *RidersRepo) SetRiderAreas(ctx context.Context, riderID string, areas []string) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var exists bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM riders WHERE user_id = $1)`, riderID).Scan(&exists); err != nil {
		return mapRiderUUID(err)
	}
	if !exists {
		return rider.ErrNotFound
	}
	if _, err := tx.Exec(ctx, `DELETE FROM rider_areas WHERE rider_id = $1`, riderID); err != nil {
		return err
	}
	if err := insertAreas(ctx, tx, riderID, areas); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// ActiveTasks returns the in-progress orders of active riders, most advanced
// status first. The drop area is the gazetteer area near the drop point, else
// the drop address.
func (r *RidersRepo) ActiveTasks(ctx context.Context) ([]rider.RiderTask, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT o.rider_id, o.id, o.tracking_id, o.status, COALESCE(o.drop_lat,0), COALESCE(o.drop_lng,0), o.drop_address
		 FROM orders o JOIN riders r ON r.user_id = o.rider_id AND r.active
		 WHERE o.status IN ('assigned','picked_up','in_transit','out_for_delivery')
		 ORDER BY CASE o.status WHEN 'out_for_delivery' THEN 0 WHEN 'in_transit' THEN 1 WHEN 'picked_up' THEN 2 ELSE 3 END,
		          o.updated_at DESC, o.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []rider.RiderTask{}
	for rows.Next() {
		var t rider.RiderTask
		var lat, lng float64
		var addr string
		if err := rows.Scan(&t.RiderID, &t.OrderID, &t.TrackingID, &t.Status, &lat, &lng, &addr); err != nil {
			return nil, err
		}
		t.DropArea = geo.ZoneOf(geo.Point{Lat: lat, Lng: lng})
		if t.DropArea == "" {
			t.DropArea = addr
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// AreaUsage returns, per area, the active riders that cover it and the number
// of waiting (booked/at_hub/rescheduled, no rider) and active orders there.
func (r *RidersRepo) AreaUsage(ctx context.Context) (map[string]rider.AreaUsage, error) {
	out := map[string]rider.AreaUsage{}
	rows, err := r.pool.Query(ctx,
		`SELECT ra.area, r.user_id, u.name, (r.photo IS NOT NULL)
		 FROM rider_areas ra
		 JOIN riders r ON r.user_id = ra.rider_id AND r.active
		 JOIN users u ON u.id = r.user_id
		 ORDER BY ra.area, u.name, r.user_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var area string
		var ar rider.AreaRider
		if err := rows.Scan(&area, &ar.ID, &ar.Name, &ar.HasPhoto); err != nil {
			return nil, err
		}
		u := out[area]
		u.Riders = append(u.Riders, ar)
		out[area] = u
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	orows, err := r.pool.Query(ctx,
		`SELECT zone,
		   count(*) FILTER (WHERE status IN ('booked','at_hub','rescheduled') AND rider_id IS NULL),
		   count(*) FILTER (WHERE status IN ('assigned','picked_up','in_transit','out_for_delivery'))
		 FROM orders WHERE zone IS NOT NULL AND zone <> '' GROUP BY zone`)
	if err != nil {
		return nil, err
	}
	defer orows.Close()
	for orows.Next() {
		var zone string
		var waiting, active int
		if err := orows.Scan(&zone, &waiting, &active); err != nil {
			return nil, err
		}
		u := out[zone]
		u.WaitingOrders, u.ActiveOrders = waiting, active
		out[zone] = u
	}
	return out, orows.Err()
}

func (r *RidersRepo) SaveLocation(ctx context.Context, riderID string, orderID *string, lat, lng float64, at time.Time) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	tag, err := tx.Exec(ctx,
		`UPDATE riders SET last_lat = $2, last_lng = $3, last_seen_at = $4 WHERE user_id = $1`,
		riderID, lat, lng, at)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return rider.ErrNotFound
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO rider_locations (rider_id, order_id, lat, lng, recorded_at) VALUES ($1,$2,$3,$4,$5)`,
		riderID, orderID, lat, lng, at); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// SetRiderPhoto stores (or replaces) the rider's verification photo.
func (r *RidersRepo) SetRiderPhoto(ctx context.Context, riderID, contentType string, data []byte) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE riders SET photo = $2, photo_content_type = $3 WHERE user_id = $1`,
		riderID, data, contentType)
	if err != nil {
		return mapRiderUUID(err)
	}
	if tag.RowsAffected() == 0 {
		return rider.ErrNotFound
	}
	return nil
}

// RiderPhoto returns the photo bytes and content type. ErrNotFound when the
// rider does not exist or has no photo.
func (r *RidersRepo) RiderPhoto(ctx context.Context, riderID string) ([]byte, string, error) {
	var (
		data []byte
		ct   *string
	)
	err := r.pool.QueryRow(ctx,
		`SELECT photo, photo_content_type FROM riders WHERE user_id = $1`, riderID).Scan(&data, &ct)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, "", rider.ErrNotFound
	}
	if err != nil {
		return nil, "", mapRiderUUID(err)
	}
	if data == nil {
		return nil, "", rider.ErrNotFound
	}
	contentType := "application/octet-stream"
	if ct != nil {
		contentType = *ct
	}
	return data, contentType, nil
}

// TrackRider implements order.RiderLookup: the public facts about a rider
// (full name, vehicle, whether a photo exists). Never phone or email.
func (r *RidersRepo) TrackRider(ctx context.Context, riderID string) (order.TrackRider, error) {
	var t order.TrackRider
	err := r.pool.QueryRow(ctx,
		`SELECT u.name, r.vehicle, (r.photo IS NOT NULL)
		 FROM riders r JOIN users u ON u.id = r.user_id WHERE r.user_id = $1`, riderID).
		Scan(&t.Name, &t.Vehicle, &t.HasPhoto)
	if errors.Is(err, pgx.ErrNoRows) {
		return order.TrackRider{}, order.ErrNotFound
	}
	if err != nil {
		return order.TrackRider{}, mapBadUUID(err)
	}
	return t, nil
}

// mapRiderUUID turns a malformed-uuid error into rider.ErrNotFound.
func mapRiderUUID(err error) error {
	var pe *pgconn.PgError
	if errors.As(err, &pe) && pe.Code == "22P02" {
		return rider.ErrNotFound
	}
	return err
}

// DayStats counts delivered/failed status events of the rider's orders in
// [from, to), the COD value delivered in that window and the live load.
func (r *RidersRepo) DayStats(ctx context.Context, riderID string, from, to time.Time) (rider.DayStats, error) {
	var st rider.DayStats
	err := r.pool.QueryRow(ctx, `
		SELECT
		  count(DISTINCT o.id) FILTER (WHERE e.to_status = 'delivered'),
		  count(DISTINCT o.id) FILTER (WHERE e.to_status = 'failed'),
		  COALESCE(sum(o.price_pkr) FILTER (WHERE e.to_status = 'delivered' AND o.payment_type = 'cod'), 0)::int
		FROM orders o
		JOIN order_events e ON e.order_id = o.id
		 AND e.to_status IN ('delivered','failed')
		 AND e.created_at >= $2 AND e.created_at < $3
		WHERE o.rider_id::text = $1`, riderID, from, to).
		Scan(&st.DeliveredCount, &st.FailedCount, &st.CodCollectedPKR)
	if err != nil {
		return st, err
	}
	err = r.pool.QueryRow(ctx, `SELECT count(*) FROM orders WHERE rider_id::text = $1
		AND status IN ('assigned','picked_up','in_transit','out_for_delivery')`, riderID).Scan(&st.ActiveCount)
	return st, err
}
