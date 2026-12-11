package http

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"raasta/internal/notify"
)

// fakeNotifs holds notifications per owner; every method is scoped by user id
// just like the real service.
type fakeNotifs struct {
	items map[string]*notify.Notification // id -> n (UserID = owner)
}

func (f *fakeNotifs) List(_ context.Context, userID string, limit, offset int) ([]notify.Notification, int, error) {
	var out []notify.Notification
	unread := 0
	for _, id := range []string{"n1", "n2", "n3"} {
		if n := f.items[id]; n.UserID == userID {
			out = append(out, *n)
			if !n.Read {
				unread++
			}
		}
	}
	return out, unread, nil
}
func (f *fakeNotifs) MarkRead(_ context.Context, userID, id string) error {
	n, ok := f.items[id]
	if !ok || n.UserID != userID {
		return notify.ErrNotFound
	}
	n.Read = true
	return nil
}
func (f *fakeNotifs) MarkAllRead(_ context.Context, userID string) error {
	for _, n := range f.items {
		if n.UserID == userID {
			n.Read = true
		}
	}
	return nil
}

func notifEnv(t *testing.T) (*env, *fakeNotifs) {
	f := &fakeNotifs{items: map[string]*notify.Notification{
		"n1": {ID: "n1", UserID: "c1", OrderID: "o1", TrackingID: "PK-1", Text: "one", CreatedAt: time.Now()},
		"n2": {ID: "n2", UserID: "c1", OrderID: "o1", TrackingID: "PK-1", Text: "two", Read: true, CreatedAt: time.Now()},
		"n3": {ID: "n3", UserID: "c2", OrderID: "o2", TrackingID: "PK-2", Text: "other", CreatedAt: time.Now()},
	}}
	return newEnv(t, func(d *Deps) { d.Notifications = f }), f
}

func TestNotificationsListScopedToCaller(t *testing.T) {
	e, _ := notifEnv(t)
	wantCode(t, e.do("GET", "/api/v1/notifications", "", ""), http.StatusUnauthorized)
	rec := e.do("GET", "/api/v1/notifications?limit=10&offset=0", "customer", "")
	wantCode(t, rec, http.StatusOK)
	var body struct {
		Items  []map[string]any `json:"items"`
		Unread int              `json:"unread"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if len(body.Items) != 2 || body.Unread != 1 || body.Items[0]["trackingId"] != "PK-1" || body.Items[0]["text"] != "one" {
		t.Fatalf("body = %s", rec.Body)
	}
	wantCode(t, e.do("GET", "/api/v1/notifications?limit=0", "customer", ""), http.StatusBadRequest)
	wantCode(t, e.do("GET", "/api/v1/notifications?offset=-1", "customer", ""), http.StatusBadRequest)
	// A user with nothing gets an empty array, not null.
	rec = e.do("GET", "/api/v1/notifications", "dispatcher", "")
	wantCode(t, rec, http.StatusOK)
	if got := rec.Body.String(); got != `{"items":[],"unread":0}`+"\n" && got != `{"items":[],"unread":0}` {
		t.Fatalf("empty body = %q", got)
	}
}

func TestMarkReadScoping(t *testing.T) {
	e, f := notifEnv(t)
	wantCode(t, e.do("POST", "/api/v1/notifications/n3/read", "customer", ""), http.StatusNotFound)
	if f.items["n3"].Read {
		t.Fatal("another user's notification was marked read")
	}
	wantCode(t, e.do("POST", "/api/v1/notifications/nope/read", "customer", ""), http.StatusNotFound)
	wantCode(t, e.do("POST", "/api/v1/notifications/n1/read", "customer", ""), http.StatusNoContent)
	if !f.items["n1"].Read {
		t.Fatal("n1 not marked read")
	}
	wantCode(t, e.do("POST", "/api/v1/notifications/n1/read", "", ""), http.StatusUnauthorized)
}

func TestMarkAllReadScoping(t *testing.T) {
	e, f := notifEnv(t)
	wantCode(t, e.do("POST", "/api/v1/notifications/read-all", "customer", ""), http.StatusNoContent)
	if !f.items["n1"].Read || f.items["n3"].Read {
		t.Fatalf("read-all leaked: n1=%v n3=%v", f.items["n1"].Read, f.items["n3"].Read)
	}
}
