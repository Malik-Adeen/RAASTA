package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"raasta/internal/notify"
)

var _ notify.Repository = (*NotificationsRepo)(nil)

// NotificationsRepo persists in-app notifications.
type NotificationsRepo struct{ pool *pgxpool.Pool }

func NewNotificationsRepo(p *pgxpool.Pool) *NotificationsRepo { return &NotificationsRepo{pool: p} }

const notifCols = `n.id::text, n.user_id::text, COALESCE(n.order_id::text, ''),
	COALESCE(o.tracking_id, ''), n.text, n.read, n.created_at`

func scanNotification(row pgx.Row) (notify.Notification, error) {
	var n notify.Notification
	err := row.Scan(&n.ID, &n.UserID, &n.OrderID, &n.TrackingID, &n.Text, &n.Read, &n.CreatedAt)
	return n, err
}

// Recipient returns the order's customer when that user has the customer role.
func (r *NotificationsRepo) Recipient(ctx context.Context, orderID string) (notify.Recipient, bool, error) {
	var rc notify.Recipient
	err := r.pool.QueryRow(ctx,
		`SELECT u.id::text, u.email, o.tracking_id
		 FROM orders o JOIN users u ON u.id = o.customer_id
		 WHERE o.id = $1 AND u.role = 'customer'`, orderID).Scan(&rc.UserID, &rc.Email, &rc.TrackingID)
	if errors.Is(err, pgx.ErrNoRows) {
		return notify.Recipient{}, false, nil
	}
	if err != nil {
		return notify.Recipient{}, false, mapBadUUID(err)
	}
	return rc, true, nil
}

func (r *NotificationsRepo) Insert(ctx context.Context, userID, orderID, text string) (notify.Notification, error) {
	return scanNotification(r.pool.QueryRow(ctx,
		`WITH n AS (
		   INSERT INTO notifications (user_id, order_id, text) VALUES ($1, $2, $3)
		   RETURNING id, user_id, order_id, text, read, created_at)
		 SELECT `+notifCols+` FROM n LEFT JOIN orders o ON o.id = n.order_id`,
		userID, orderID, text))
}

func (r *NotificationsRepo) ListForUser(ctx context.Context, userID string, limit, offset int) ([]notify.Notification, error) {
	if limit <= 0 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	rows, err := r.pool.Query(ctx,
		`SELECT `+notifCols+` FROM notifications n LEFT JOIN orders o ON o.id = n.order_id
		 WHERE n.user_id = $1 ORDER BY n.created_at DESC, n.id LIMIT $2 OFFSET $3`,
		userID, limit, offset)
	if err != nil {
		return nil, mapBadUUID(err)
	}
	defer rows.Close()
	out := []notify.Notification{}
	for rows.Next() {
		n, err := scanNotification(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, n)
	}
	return out, rows.Err()
}

func (r *NotificationsRepo) UnreadCount(ctx context.Context, userID string) (int, error) {
	var n int
	err := r.pool.QueryRow(ctx,
		`SELECT count(*) FROM notifications WHERE user_id = $1 AND NOT read`, userID).Scan(&n)
	return n, mapBadUUID(err)
}

// MarkRead is idempotent; it returns notify.ErrNotFound when id is not userID's.
func (r *NotificationsRepo) MarkRead(ctx context.Context, userID, id string) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE notifications SET read = true WHERE id = $1 AND user_id = $2`, id, userID)
	if err != nil {
		var pe *pgconn.PgError
		if errors.As(err, &pe) && pe.Code == "22P02" { // malformed uuid
			return notify.ErrNotFound
		}
		return err
	}
	if tag.RowsAffected() == 0 {
		return notify.ErrNotFound
	}
	return nil
}

func (r *NotificationsRepo) MarkAllRead(ctx context.Context, userID string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE notifications SET read = true WHERE user_id = $1 AND NOT read`, userID)
	return err
}
