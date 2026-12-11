package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"raasta/internal/geo"
	"raasta/internal/order"
)

// OrdersRepo is the PostgreSQL implementation of order.Repository.
type OrdersRepo struct {
	pool *pgxpool.Pool
}

var _ order.Repository = (*OrdersRepo)(nil)

func NewOrdersRepo(p *pgxpool.Pool) *OrdersRepo { return &OrdersRepo{pool: p} }

const (
	pgUniqueViolation = "23505"
	pgFKViolation     = "23503"
)

// orderCols lists the columns scanned by scanOrder, in order.
const orderCols = `id, tracking_id, customer_id, sender_name, sender_phone,
	recipient_name, recipient_phone, pickup_address, pickup_lat, pickup_lng,
	drop_address, drop_lat, drop_lng,
	weight_kg::float8, length_cm::float8, width_cm::float8, height_cm::float8,
	service_type, payment_type, price_pkr, COALESCE(zone, ''), hub_id, status,
	rider_id, eta_at, COALESCE(delivery_otp, ''), created_at, updated_at`

func scanOrder(row pgx.Row) (*order.Order, error) {
	var (
		o                             = order.NewOrder()
		pLat, pLng, dLat, dLng        *float64
		service, payment, status, otp string
		hubID, riderID                *string
	)
	err := row.Scan(&o.ID, &o.TrackingID, &o.CustomerID, &o.Sender.Name, &o.Sender.Phone,
		&o.Recipient.Name, &o.Recipient.Phone, &o.Pickup.Address, &pLat, &pLng,
		&o.Drop.Address, &dLat, &dLng,
		&o.Parcel.WeightKg, &o.Parcel.LengthCm, &o.Parcel.WidthCm, &o.Parcel.HeightCm,
		&service, &payment, &o.PricePKR, &o.Zone, &hubID, &status,
		&riderID, &o.EtaAt, &otp, &o.CreatedAt, &o.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, order.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	o.Pickup.Lat, o.Pickup.Lng = deref(pLat), deref(pLng)
	o.Drop.Lat, o.Drop.Lng = deref(dLat), deref(dLng)
	o.ServiceType, o.PaymentType = order.ServiceType(service), order.PaymentType(payment)
	o.HubID, o.RiderID = hubID, riderID
	st, err := order.StateFor(order.Status(status))
	if err != nil {
		return nil, err
	}
	o.SetState(st)
	o.SetDeliveryOTP(otp)
	return o, nil
}

func deref(f *float64) float64 {
	if f == nil {
		return 0
	}
	return *f
}

// Create inserts the order and its route points in one transaction.
func (r *OrdersRepo) Create(ctx context.Context, o *order.Order, route []geo.Point) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	err = tx.QueryRow(ctx, `INSERT INTO orders (
		tracking_id, customer_id, sender_name, sender_phone, recipient_name, recipient_phone,
		pickup_address, pickup_lat, pickup_lng, drop_address, drop_lat, drop_lng,
		weight_kg, length_cm, width_cm, height_cm, service_type, payment_type,
		price_pkr, zone, hub_id, status, rider_id, eta_at, delivery_otp)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24,$25)
		RETURNING id, created_at, updated_at`,
		o.TrackingID, o.CustomerID, o.Sender.Name, o.Sender.Phone, o.Recipient.Name, o.Recipient.Phone,
		o.Pickup.Address, o.Pickup.Lat, o.Pickup.Lng, o.Drop.Address, o.Drop.Lat, o.Drop.Lng,
		o.Parcel.WeightKg, o.Parcel.LengthCm, o.Parcel.WidthCm, o.Parcel.HeightCm,
		string(o.ServiceType), string(o.PaymentType), o.PricePKR, o.Zone, o.HubID,
		string(o.Status()), o.RiderID, o.EtaAt, o.DeliveryOTP(),
	).Scan(&o.ID, &o.CreatedAt, &o.UpdatedAt)
	if err != nil {
		var pe *pgconn.PgError
		if errors.As(err, &pe) && pe.Code == pgUniqueViolation && strings.Contains(pe.ConstraintName, "tracking_id") {
			return order.ErrDuplicate
		}
		return err
	}

	if len(route) > 0 {
		b := &pgx.Batch{}
		for i, p := range route {
			b.Queue(`INSERT INTO route_points (order_id, seq, lat, lng) VALUES ($1,$2,$3,$4)`,
				o.ID, i, p.Lat, p.Lng)
		}
		br := tx.SendBatch(ctx, b)
		for range route {
			if _, err := br.Exec(); err != nil {
				br.Close()
				return err
			}
		}
		if err := br.Close(); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

func (r *OrdersRepo) Get(ctx context.Context, id string) (*order.Order, error) {
	o, err := scanOrder(r.pool.QueryRow(ctx, `SELECT `+orderCols+` FROM orders WHERE id = $1`, id))
	return o, mapBadUUID(err)
}

func (r *OrdersRepo) GetByTrackingID(ctx context.Context, trackingID string) (*order.Order, error) {
	return scanOrder(r.pool.QueryRow(ctx, `SELECT `+orderCols+` FROM orders WHERE tracking_id = $1`, trackingID))
}

// mapBadUUID treats a malformed uuid (22P02) as "not found".
func mapBadUUID(err error) error {
	var pe *pgconn.PgError
	if errors.As(err, &pe) && pe.Code == "22P02" {
		return order.ErrNotFound
	}
	return err
}

// UpdateState persists the state change with optimistic concurrency.
func (r *OrdersRepo) UpdateState(ctx context.Context, o *order.Order, from order.Status) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var updated time.Time
	err = tx.QueryRow(ctx,
		`UPDATE orders SET status=$1, rider_id=$2, hub_id=$3, updated_at=now()
		 WHERE id=$4 AND status=$5 RETURNING updated_at`,
		string(o.Status()), o.RiderID, o.HubID, o.ID, string(from)).Scan(&updated)
	if errors.Is(err, pgx.ErrNoRows) {
		return order.ErrConflict
	}
	if err != nil {
		var pe *pgconn.PgError
		if errors.As(err, &pe) && pe.Code == pgFKViolation {
			switch {
			case strings.Contains(pe.ConstraintName, "rider"):
				return order.ErrRiderNotFound
			case strings.Contains(pe.ConstraintName, "hub"):
				return order.ErrHubNotFound
			}
		}
		return mapBadUUID(err)
	}
	if o.Status() == order.StatusDelivered {
		if _, err := tx.Exec(ctx,
			`INSERT INTO proofs (order_id, kind, verified_at) VALUES ($1, 'otp', now())`, o.ID); err != nil {
			return err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	o.UpdatedAt = updated
	return nil
}

// List returns one page and the total number of matching orders. All values
// are bound as positional arguments; only fixed SQL fragments are concatenated.
func (r *OrdersRepo) List(ctx context.Context, f order.ListFilter) ([]*order.Order, int, error) {
	var (
		conds []string
		args  []any
	)
	arg := func(v any) string {
		args = append(args, v)
		return fmt.Sprintf("$%d", len(args))
	}
	if len(f.Statuses) > 0 {
		ss := make([]string, len(f.Statuses))
		for i, s := range f.Statuses {
			ss[i] = string(s)
		}
		conds = append(conds, "status = ANY("+arg(ss)+")")
	}
	if f.RiderID != "" {
		conds = append(conds, "rider_id::text = "+arg(f.RiderID))
	}
	if f.CustomerID != "" {
		conds = append(conds, "customer_id::text = "+arg(f.CustomerID))
	}
	if f.Zone != "" {
		conds = append(conds, "zone = "+arg(f.Zone))
	}
	if f.Search != "" {
		p := arg("%" + escapeLike(f.Search) + "%")
		conds = append(conds, "(tracking_id ILIKE "+p+" OR recipient_name ILIKE "+p+" OR sender_name ILIKE "+p+")")
	}
	if f.From != nil {
		conds = append(conds, "created_at >= "+arg(*f.From))
	}
	if f.To != nil {
		conds = append(conds, "created_at <= "+arg(*f.To))
	}
	where := ""
	if len(conds) > 0 {
		where = " WHERE " + strings.Join(conds, " AND ")
	}

	var total int
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM orders`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	limit, offset := f.Limit, f.Offset
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	sort := "created_at"
	if f.ByUpdated {
		sort = "updated_at"
	}
	q := `SELECT ` + orderCols + ` FROM orders` + where +
		` ORDER BY ` + sort + ` DESC, id LIMIT ` + arg(limit) + ` OFFSET ` + arg(offset)
	rows, err := r.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out := []*order.Order{}
	for rows.Next() {
		o, err := scanOrder(rows)
		if err != nil {
			return nil, 0, err
		}
		out = append(out, o)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return out, total, nil
}

func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}

func (r *OrdersRepo) Route(ctx context.Context, orderID string) ([]geo.Point, error) {
	rows, err := r.pool.Query(ctx, `SELECT lat, lng FROM route_points WHERE order_id = $1 ORDER BY seq`, orderID)
	if err != nil {
		return nil, mapBadUUID(err)
	}
	defer rows.Close()
	pts := []geo.Point{}
	for rows.Next() {
		var p geo.Point
		if err := rows.Scan(&p.Lat, &p.Lng); err != nil {
			return nil, err
		}
		pts = append(pts, p)
	}
	return pts, rows.Err()
}

func (r *OrdersRepo) Timeline(ctx context.Context, orderID string) ([]order.TimelineEntry, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT type, COALESCE(from_status, ''), COALESCE(to_status, ''), payload, created_at
		 FROM order_events WHERE order_id = $1 ORDER BY created_at, id`, orderID)
	if err != nil {
		return nil, mapBadUUID(err)
	}
	defer rows.Close()
	out := []order.TimelineEntry{}
	for rows.Next() {
		var (
			e   order.TimelineEntry
			raw []byte
		)
		if err := rows.Scan(&e.Type, &e.FromStatus, &e.ToStatus, &raw, &e.At); err != nil {
			return nil, err
		}
		if len(raw) > 0 {
			var m map[string]any
			if err := json.Unmarshal(raw, &m); err != nil {
				return nil, fmt.Errorf("timeline payload: %w", err)
			}
			e.Payload = m
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

// SavePhoto upserts the photo of (order, stage). A re-upload replaces bytes,
// type, rider and timestamp.
func (r *OrdersRepo) SavePhoto(ctx context.Context, orderID string, stage order.PhotoStage, contentType string, data []byte, riderID string) (time.Time, error) {
	var rid *string
	if riderID != "" {
		rid = &riderID
	}
	var at time.Time
	err := r.pool.QueryRow(ctx,
		`INSERT INTO proofs (order_id, kind, stage, content_type, data, taken_by, created_at)
		 VALUES ($1, 'photo', $2, $3, $4, $5, now())
		 ON CONFLICT (order_id, stage) WHERE kind = 'photo'
		 DO UPDATE SET content_type = EXCLUDED.content_type, data = EXCLUDED.data,
		               taken_by = EXCLUDED.taken_by, created_at = EXCLUDED.created_at
		 RETURNING created_at`,
		orderID, string(stage), contentType, data, rid).Scan(&at)
	if err != nil {
		var pe *pgconn.PgError
		if errors.As(err, &pe) && pe.Code == pgFKViolation {
			if strings.Contains(pe.ConstraintName, "taken_by") {
				return time.Time{}, order.ErrRiderNotFound
			}
			return time.Time{}, order.ErrNotFound
		}
		return time.Time{}, mapBadUUID(err)
	}
	return at, nil
}

// Photos lists photo metadata (no bytes) of one order, oldest first.
func (r *OrdersRepo) Photos(ctx context.Context, orderID string) ([]order.PhotoMeta, error) {
	m, err := r.PhotosFor(ctx, []string{orderID})
	if err != nil {
		return nil, err
	}
	out := m[orderID]
	if out == nil {
		out = []order.PhotoMeta{}
	}
	return out, nil
}

// PhotosFor lists photo metadata for several orders in one query.
func (r *OrdersRepo) PhotosFor(ctx context.Context, orderIDs []string) (map[string][]order.PhotoMeta, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT order_id::text, stage, created_at FROM proofs
		 WHERE kind = 'photo' AND order_id::text = ANY($1) ORDER BY created_at, stage`, orderIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make(map[string][]order.PhotoMeta, len(orderIDs))
	for rows.Next() {
		var (
			id, stage string
			at        time.Time
		)
		if err := rows.Scan(&id, &stage, &at); err != nil {
			return nil, err
		}
		out[id] = append(out[id], order.PhotoMeta{Stage: order.PhotoStage(stage), TakenAt: at})
	}
	return out, rows.Err()
}

// PhotoData returns the stored bytes and content type of one photo.
func (r *OrdersRepo) PhotoData(ctx context.Context, orderID string, stage order.PhotoStage) (string, []byte, error) {
	var (
		ct   string
		data []byte
	)
	err := r.pool.QueryRow(ctx,
		`SELECT COALESCE(content_type, 'application/octet-stream'), data FROM proofs
		 WHERE order_id = $1 AND kind = 'photo' AND stage = $2`, orderID, string(stage)).Scan(&ct, &data)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", nil, order.ErrNotFound
	}
	if err != nil {
		return "", nil, mapBadUUID(err)
	}
	return ct, data, nil
}
