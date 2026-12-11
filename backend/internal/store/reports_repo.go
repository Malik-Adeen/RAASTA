package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"raasta/internal/admin"
)

var _ admin.Repository = (*ReportsRepo)(nil)

// ReportsRepo serves dashboard KPI counts and hubs.
type ReportsRepo struct{ pool *pgxpool.Pool }

func NewReportsRepo(p *pgxpool.Pool) *ReportsRepo { return &ReportsRepo{pool: p} }

func (r *ReportsRepo) CountByStatusBetween(ctx context.Context, from, to time.Time) (map[string]int, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT status, count(*)::int FROM orders WHERE created_at >= $1 AND created_at < $2 GROUP BY status`, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var st string
		var n int
		if err := rows.Scan(&st, &n); err != nil {
			return nil, err
		}
		out[st] = n
	}
	return out, rows.Err()
}

func (r *ReportsRepo) ListHubs(ctx context.Context) ([]admin.Hub, error) {
	rows, err := r.pool.Query(ctx, `SELECT id::text, name, lat::float8, lng::float8 FROM hubs ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []admin.Hub{}
	for rows.Next() {
		var h admin.Hub
		if err := rows.Scan(&h.ID, &h.Name, &h.Lat, &h.Lng); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

// dailyEvents is the shared CTE of the daily report: one row per (order,
// terminal status) reached inside [$1, $2), taken from order_events so past
// days stay correct. If an order reached the same status twice that day the
// latest event wins, so each order counts once per status.
const dailyEvents = `WITH ev AS (
	SELECT DISTINCT ON (e.order_id, e.to_status)
	       e.order_id, e.to_status, e.created_at,
	       COALESCE(e.payload->>'reason', '') AS reason
	FROM order_events e
	WHERE e.to_status IN ('delivered','failed','cancelled','returned_to_sender')
	  AND e.created_at >= $1 AND e.created_at < $2
	ORDER BY e.order_id, e.to_status, e.created_at DESC
), evx AS (
	SELECT ev.*, o.rider_id, o.price_pkr, o.payment_type,
	       COALESCE(NULLIF(btrim(o.zone), ''), 'Unknown area') AS area,
	       EXTRACT(EPOCH FROM ev.created_at - (
	         SELECT max(p.created_at) FROM order_events p
	         WHERE p.order_id = ev.order_id AND p.to_status = 'picked_up' AND p.created_at <= ev.created_at
	       )) / 60 AS minutes
	FROM ev JOIN orders o ON o.id = ev.order_id
)`

// DailyReport aggregates one local day, [from, to), in SQL.
func (r *ReportsRepo) DailyReport(ctx context.Context, from, to time.Time) (admin.DailyReport, error) {
	var rep admin.DailyReport
	t := &rep.Totals

	if err := r.pool.QueryRow(ctx, dailyEvents+`
		SELECT (SELECT count(*) FROM orders WHERE created_at >= $1 AND created_at < $2)::int,
		  count(*) FILTER (WHERE to_status = 'delivered')::int,
		  count(*) FILTER (WHERE to_status = 'failed')::int,
		  count(*) FILTER (WHERE to_status = 'cancelled')::int,
		  count(*) FILTER (WHERE to_status = 'returned_to_sender')::int,
		  COALESCE(sum(price_pkr) FILTER (WHERE to_status = 'delivered' AND payment_type = 'cod'), 0)::int,
		  avg(minutes) FILTER (WHERE to_status = 'delivered')
		FROM evx`, from, to).
		Scan(&t.Booked, &t.Delivered, &t.Failed, &t.Cancelled, &t.Returned, &t.CodCollectedPKR, &t.AvgDeliveryMinutes); err != nil {
		return rep, err
	}

	rows, err := r.pool.Query(ctx, dailyEvents+`
		SELECT r.user_id::text, u.name, (r.photo IS NOT NULL),
		  COALESCE(d.delivered, 0), COALESCE(d.failed, 0), COALESCE(d.cod, 0), d.avg_min,
		  (SELECT count(*) FROM orders o WHERE o.rider_id = r.user_id
		     AND o.status IN ('assigned','picked_up','in_transit','out_for_delivery'))::int
		FROM riders r
		JOIN users u ON u.id = r.user_id
		LEFT JOIN (
		  SELECT rider_id,
		    count(*) FILTER (WHERE to_status = 'delivered')::int AS delivered,
		    count(*) FILTER (WHERE to_status = 'failed')::int AS failed,
		    COALESCE(sum(price_pkr) FILTER (WHERE to_status = 'delivered' AND payment_type = 'cod'), 0)::int AS cod,
		    avg(minutes) FILTER (WHERE to_status = 'delivered') AS avg_min
		  FROM evx WHERE rider_id IS NOT NULL GROUP BY rider_id
		) d ON d.rider_id = r.user_id
		WHERE r.active OR d.rider_id IS NOT NULL
		ORDER BY COALESCE(d.delivered, 0) DESC, u.name, r.user_id`, from, to)
	if err != nil {
		return rep, err
	}
	defer rows.Close()
	for rows.Next() {
		var x admin.RiderDay
		if err := rows.Scan(&x.RiderID, &x.Name, &x.HasPhoto, &x.Delivered, &x.Failed,
			&x.CodCollectedPKR, &x.AvgDeliveryMinutes, &x.ActiveNow); err != nil {
			return rep, err
		}
		rep.PerRider = append(rep.PerRider, x)
	}
	if err := rows.Err(); err != nil {
		return rep, err
	}

	rrows, err := r.pool.Query(ctx, dailyEvents+`
		SELECT COALESCE(NULLIF(btrim(reason), ''), 'No reason given') AS why, count(*)::int
		FROM evx WHERE to_status = 'failed' GROUP BY 1 ORDER BY 2 DESC, 1`, from, to)
	if err != nil {
		return rep, err
	}
	defer rrows.Close()
	for rrows.Next() {
		var x admin.FailureReason
		if err := rrows.Scan(&x.Reason, &x.Count); err != nil {
			return rep, err
		}
		rep.FailureReasons = append(rep.FailureReasons, x)
	}
	if err := rrows.Err(); err != nil {
		return rep, err
	}

	// Hour buckets count from the window start, so they are local hours
	// without needing tz data in Postgres.
	rep.ByHour = make([]int, 24)
	hrows, err := r.pool.Query(ctx, dailyEvents+`
		SELECT LEAST(23, GREATEST(0, FLOOR(EXTRACT(EPOCH FROM created_at - $1::timestamptz) / 3600)))::int, count(*)::int
		FROM evx WHERE to_status = 'delivered' GROUP BY 1`, from, to)
	if err != nil {
		return rep, err
	}
	defer hrows.Close()
	for hrows.Next() {
		var h, n int
		if err := hrows.Scan(&h, &n); err != nil {
			return rep, err
		}
		rep.ByHour[h] = n
	}
	if err := hrows.Err(); err != nil {
		return rep, err
	}

	arows, err := r.pool.Query(ctx, dailyEvents+`
		SELECT area,
		  count(*) FILTER (WHERE to_status = 'delivered')::int AS delivered,
		  count(*) FILTER (WHERE to_status = 'failed')::int AS failed
		FROM evx WHERE to_status IN ('delivered','failed')
		GROUP BY area ORDER BY 2 + 3 DESC, area`, from, to)
	if err != nil {
		return rep, err
	}
	defer arows.Close()
	for arows.Next() {
		var x admin.AreaDay
		if err := arows.Scan(&x.Area, &x.Delivered, &x.Failed); err != nil {
			return rep, err
		}
		rep.ByArea = append(rep.ByArea, x)
	}
	return rep, arows.Err()
}
