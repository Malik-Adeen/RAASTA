// Package notify is an Observer subscriber (Observer pattern):
// NotificationService reacts to order.assigned and order.status_changed by
// writing an in-app notification for the order's customer and publishing
// notification.created so the WebSocket hub can push it. Order services never
// call it; they only Publish. FR13.
package notify

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"raasta/internal/events"
)

// ErrNotFound is returned by MarkRead when the notification does not exist or
// belongs to someone else.
var ErrNotFound = errors.New("notification not found")

const opTimeout = 5 * time.Second

// Notification is one in-app notification.
type Notification struct {
	ID         string    `json:"id"`
	UserID     string    `json:"-"`
	OrderID    string    `json:"orderId"`
	TrackingID string    `json:"trackingId"`
	Text       string    `json:"text"`
	Read       bool      `json:"read"`
	CreatedAt  time.Time `json:"createdAt"`
}

// Recipient is who gets told about an order.
type Recipient struct {
	UserID     string
	Email      string
	TrackingID string
}

// Repository persists notifications (implemented by store.NotificationsRepo).
type Repository interface {
	// Recipient returns the order's customer; ok is false when the order has
	// no customer-role user (for example a walk-in booked by a dispatcher).
	Recipient(ctx context.Context, orderID string) (r Recipient, ok bool, err error)
	Insert(ctx context.Context, userID, orderID, text string) (Notification, error)
	ListForUser(ctx context.Context, userID string, limit, offset int) ([]Notification, error)
	UnreadCount(ctx context.Context, userID string) (int, error)
	// MarkRead returns ErrNotFound unless the notification belongs to userID.
	MarkRead(ctx context.Context, userID, id string) error
	MarkAllRead(ctx context.Context, userID string) error
}

// Publisher is implemented by *events.Bus.
type Publisher interface {
	Publish(e events.Event)
}

// EmailSender sends an email. The only implementation is a log stub.
type EmailSender interface {
	Send(ctx context.Context, to, subject, body string) error
}

// LogEmailSender is the email stub: it logs instead of sending.
type LogEmailSender struct{}

// Send logs the email; it never touches the network.
func (LogEmailSender) Send(_ context.Context, to, subject, _ string) error {
	slog.Info("email (stub)", "to", to, "subject", subject)
	return nil
}

// NotificationService is the ConcreteObserver for order.assigned and
// order.status_changed.
type NotificationService struct {
	repo Repository
	bus  Publisher
	mail EmailSender
}

// NewNotificationService builds the service. mail may be nil (no emails).
func NewNotificationService(repo Repository, bus Publisher, mail EmailSender) *NotificationService {
	return &NotificationService{repo: repo, bus: bus, mail: mail}
}

// Handle implements events.Handler. It never panics or returns errors.
//
// Publishing notification.created from inside a handler is safe: the bus gives
// every subscriber its own goroutine, so this handler is not holding any
// delivery path of its own, and nothing that receives notification.created
// publishes back.
func (s *NotificationService) Handle(e events.Event) {
	defer func() {
		if r := recover(); r != nil {
			slog.Error("notify panic", "panic", r)
		}
	}()
	var orderID, status, reason string
	switch p := e.Payload.(type) {
	case events.AssignedPayload:
		if e.Type != events.OrderAssigned {
			return
		}
		orderID, status = firstNonEmpty(e.OrderID, p.OrderID), "assigned"
	case events.StatusChangedPayload:
		if e.Type != events.OrderStatusChanged {
			return
		}
		orderID, status, reason = firstNonEmpty(e.OrderID, p.OrderID), p.To, p.Reason
	default:
		return
	}
	if orderID == "" {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), opTimeout)
	defer cancel()
	s.notify(ctx, orderID, status, reason)
}

func (s *NotificationService) notify(ctx context.Context, orderID, status, reason string) {
	// Cheap check first: statuses that never notify skip the database.
	if _, ok := Text(status, "x", reason); !ok {
		return
	}
	rcpt, ok, err := s.repo.Recipient(ctx, orderID)
	if err != nil {
		slog.Error("notify: recipient lookup failed", "order_id", orderID, "err", err)
		return
	}
	if !ok {
		return
	}
	text, _ := Text(status, rcpt.TrackingID, reason)
	n, err := s.repo.Insert(ctx, rcpt.UserID, orderID, text)
	if err != nil {
		slog.Error("notify: insert failed", "order_id", orderID, "err", err)
		return
	}
	s.bus.Publish(events.Event{
		Type: events.NotificationCreated, OrderID: orderID, TS: n.CreatedAt,
		Payload: events.NotificationPayload{
			ID: n.ID, UserID: rcpt.UserID, OrderID: orderID, TrackingID: rcpt.TrackingID,
			Text: n.Text, CreatedAt: n.CreatedAt, Status: status,
		},
	})
	if s.mail != nil && rcpt.Email != "" && emailed(status) {
		subject := fmt.Sprintf("Raasta parcel %s", rcpt.TrackingID)
		if err := s.mail.Send(ctx, rcpt.Email, subject, text); err != nil {
			slog.Error("notify: email failed", "order_id", orderID, "err", err)
		}
	}
}

// List returns the caller's notifications, newest first, and the unread count.
func (s *NotificationService) List(ctx context.Context, userID string, limit, offset int) ([]Notification, int, error) {
	items, err := s.repo.ListForUser(ctx, userID, limit, offset)
	if err != nil {
		return nil, 0, err
	}
	unread, err := s.repo.UnreadCount(ctx, userID)
	if err != nil {
		return nil, 0, err
	}
	return items, unread, nil
}

// MarkRead marks one of the caller's notifications read (ErrNotFound if it is
// not theirs).
func (s *NotificationService) MarkRead(ctx context.Context, userID, id string) error {
	return s.repo.MarkRead(ctx, userID, id)
}

// MarkAllRead marks every notification of the caller read.
func (s *NotificationService) MarkAllRead(ctx context.Context, userID string) error {
	return s.repo.MarkAllRead(ctx, userID)
}

// Text is the single place that maps an order status to the customer-facing
// sentence. ok is false for statuses that do not notify.
func Text(status, trackingID, reason string) (string, bool) {
	switch status {
	case "assigned":
		return fmt.Sprintf("A rider has been assigned to %s.", trackingID), true
	case "picked_up":
		return fmt.Sprintf("Your parcel %s has been picked up.", trackingID), true
	case "in_transit":
		return fmt.Sprintf("%s is on its way.", trackingID), true
	case "out_for_delivery":
		return fmt.Sprintf("%s is out for delivery. Keep your delivery code ready.", trackingID), true
	case "delivered":
		return fmt.Sprintf("%s was delivered.", trackingID), true
	case "failed":
		if reason != "" {
			return fmt.Sprintf("We couldn't deliver %s: %s.", trackingID, trimDot(reason)), true
		}
		return fmt.Sprintf("We couldn't deliver %s.", trackingID), true
	case "rescheduled":
		return fmt.Sprintf("Delivery of %s has been rescheduled.", trackingID), true
	case "returned_to_sender":
		return fmt.Sprintf("%s is being returned to the sender.", trackingID), true
	case "cancelled":
		return fmt.Sprintf("%s was cancelled.", trackingID), true
	}
	return "", false
}

func emailed(status string) bool {
	return status == "delivered" || status == "failed" || status == "out_for_delivery"
}

func trimDot(s string) string {
	for len(s) > 0 && (s[len(s)-1] == '.' || s[len(s)-1] == ' ') {
		s = s[:len(s)-1]
	}
	return s
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
