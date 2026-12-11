package http

import (
	"net/http"
	"strconv"

	"raasta/internal/notify"
)

type notificationDTO struct {
	ID         string `json:"id"`
	OrderID    string `json:"orderId"`
	TrackingID string `json:"trackingId"`
	Text       string `json:"text"`
	Read       bool   `json:"read"`
	CreatedAt  string `json:"createdAt"`
}

// listNotifications returns the caller's own notifications, newest first.
func (a *api) listNotifications(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, offset := 20, 0
	if s := q.Get("limit"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n <= 0 || n > 100 {
			writeError(w, http.StatusBadRequest, "invalid limit")
			return
		}
		limit = n
	}
	if s := q.Get("offset"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n < 0 {
			writeError(w, http.StatusBadRequest, "invalid offset")
			return
		}
		offset = n
	}
	items, unread, err := a.Notifications.List(r.Context(), claimsOf(r).UserID, limit, offset)
	if err != nil {
		writeErr(w, err)
		return
	}
	out := make([]notificationDTO, 0, len(items))
	for _, n := range items {
		out = append(out, notificationDTO{
			ID: n.ID, OrderID: n.OrderID, TrackingID: n.TrackingID, Text: n.Text, Read: n.Read,
			CreatedAt: n.CreatedAt.UTC().Format("2006-01-02T15:04:05.000Z07:00"),
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out, "unread": unread})
}

func (a *api) markNotificationRead(w http.ResponseWriter, r *http.Request) {
	if err := a.Notifications.MarkRead(r.Context(), claimsOf(r).UserID, r.PathValue("id")); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *api) markAllNotificationsRead(w http.ResponseWriter, r *http.Request) {
	if err := a.Notifications.MarkAllRead(r.Context(), claimsOf(r).UserID); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

var _ NotificationAPI = (*notify.NotificationService)(nil)
