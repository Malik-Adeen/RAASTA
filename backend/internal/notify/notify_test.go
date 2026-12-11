package notify

import (
	"context"
	"sync"
	"testing"
	"time"

	"raasta/internal/events"
)

type fakeRepo struct {
	mu        sync.Mutex
	rcpt      map[string]Recipient // orderID -> customer
	inserted  []Notification
	insertErr error
}

func (f *fakeRepo) Recipient(_ context.Context, orderID string) (Recipient, bool, error) {
	r, ok := f.rcpt[orderID]
	return r, ok, nil
}
func (f *fakeRepo) Insert(_ context.Context, userID, orderID, text string) (Notification, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.insertErr != nil {
		return Notification{}, f.insertErr
	}
	n := Notification{ID: "n1", UserID: userID, OrderID: orderID, Text: text, CreatedAt: time.Now().UTC()}
	f.inserted = append(f.inserted, n)
	return n, nil
}
func (f *fakeRepo) ListForUser(context.Context, string, int, int) ([]Notification, error) {
	return nil, nil
}
func (f *fakeRepo) UnreadCount(context.Context, string) (int, error) { return 0, nil }
func (f *fakeRepo) MarkRead(context.Context, string, string) error   { return nil }
func (f *fakeRepo) MarkAllRead(context.Context, string) error        { return nil }

type fakeBus struct{ got []events.Event }

func (b *fakeBus) Publish(e events.Event) { b.got = append(b.got, e) }

type fakeMail struct{ subjects []string }

func (m *fakeMail) Send(_ context.Context, to, subject, _ string) error {
	m.subjects = append(m.subjects, to+"|"+subject)
	return nil
}

func newSvc() (*NotificationService, *fakeRepo, *fakeBus, *fakeMail) {
	repo := &fakeRepo{rcpt: map[string]Recipient{
		"o1": {UserID: "c1", Email: "c1@x.pk", TrackingID: "PK-26-0001"},
	}}
	bus, mail := &fakeBus{}, &fakeMail{}
	return NewNotificationService(repo, bus, mail), repo, bus, mail
}

func status(orderID, to, reason string) events.Event {
	return events.Event{Type: events.OrderStatusChanged, OrderID: orderID,
		Payload: events.StatusChangedPayload{OrderID: orderID, To: to, Reason: reason}}
}

func TestStatusChangedWritesRowAndPublishes(t *testing.T) {
	svc, repo, bus, mail := newSvc()
	svc.Handle(status("o1", "delivered", ""))
	if len(repo.inserted) != 1 || repo.inserted[0].UserID != "c1" || repo.inserted[0].Text != "PK-26-0001 was delivered." {
		t.Fatalf("inserted = %+v", repo.inserted)
	}
	if len(bus.got) != 1 || bus.got[0].Type != events.NotificationCreated {
		t.Fatalf("published = %+v", bus.got)
	}
	p := bus.got[0].Payload.(events.NotificationPayload)
	if p.UserID != "c1" || p.TrackingID != "PK-26-0001" || p.Status != "delivered" || p.ID != "n1" || p.OrderID != "o1" {
		t.Fatalf("payload = %+v", p)
	}
	if len(mail.subjects) != 1 {
		t.Fatalf("emails = %v", mail.subjects)
	}
}

func TestAssignedNotifies(t *testing.T) {
	svc, repo, bus, mail := newSvc()
	svc.Handle(events.Event{Type: events.OrderAssigned, OrderID: "o1",
		Payload: events.AssignedPayload{OrderID: "o1", RiderID: "r1", Strategy: "nearest"}})
	if len(repo.inserted) != 1 || repo.inserted[0].Text != "A rider has been assigned to PK-26-0001." || len(bus.got) != 1 {
		t.Fatalf("inserted=%+v published=%d", repo.inserted, len(bus.got))
	}
	if len(mail.subjects) != 0 {
		t.Fatalf("assigned must not email: %v", mail.subjects)
	}
}

func TestNoCustomerNothingHappens(t *testing.T) {
	svc, repo, bus, mail := newSvc()
	svc.Handle(status("walk-in", "delivered", ""))
	if len(repo.inserted)+len(bus.got)+len(mail.subjects) != 0 {
		t.Fatalf("expected nothing, got %+v %+v %v", repo.inserted, bus.got, mail.subjects)
	}
}

func TestSilentStatusesAndOtherEvents(t *testing.T) {
	svc, repo, bus, _ := newSvc()
	svc.Handle(status("o1", "booked", ""))
	svc.Handle(status("o1", "at_hub", ""))
	svc.Handle(events.Event{Type: events.OrderETAChanged, OrderID: "o1", Payload: events.ETAPayload{OrderID: "o1"}})
	svc.Handle(events.Event{Type: events.OrderStatusChanged, OrderID: "o1", Payload: "garbage"})
	if len(repo.inserted)+len(bus.got) != 0 {
		t.Fatalf("expected nothing, got %+v %+v", repo.inserted, bus.got)
	}
}

func TestInsertFailureDoesNotPublishOrPanic(t *testing.T) {
	svc, repo, bus, mail := newSvc()
	repo.insertErr = context.DeadlineExceeded
	svc.Handle(status("o1", "delivered", ""))
	if len(bus.got) != 0 || len(mail.subjects) != 0 {
		t.Fatal("must not publish or email when the insert failed")
	}
}

func TestEmailOnlyForKeyStatuses(t *testing.T) {
	for st, want := range map[string]int{"out_for_delivery": 1, "delivered": 1, "failed": 1, "picked_up": 0, "in_transit": 0, "cancelled": 0} {
		svc, _, _, mail := newSvc()
		svc.Handle(status("o1", st, ""))
		if len(mail.subjects) != want {
			t.Errorf("%s: emails = %d, want %d", st, len(mail.subjects), want)
		}
	}
}

func TestText(t *testing.T) {
	const id = "PK-26-0001"
	cases := []struct {
		status, reason, want string
		ok                   bool
	}{
		{"assigned", "", "A rider has been assigned to PK-26-0001.", true},
		{"picked_up", "", "Your parcel PK-26-0001 has been picked up.", true},
		{"in_transit", "", "PK-26-0001 is on its way.", true},
		{"out_for_delivery", "", "PK-26-0001 is out for delivery. Keep your delivery code ready.", true},
		{"delivered", "", "PK-26-0001 was delivered.", true},
		{"failed", "Recipient unavailable", "We couldn't deliver PK-26-0001: Recipient unavailable.", true},
		{"failed", "No one home.", "We couldn't deliver PK-26-0001: No one home.", true},
		{"failed", "", "We couldn't deliver PK-26-0001.", true},
		{"rescheduled", "", "Delivery of PK-26-0001 has been rescheduled.", true},
		{"returned_to_sender", "", "PK-26-0001 is being returned to the sender.", true},
		{"cancelled", "", "PK-26-0001 was cancelled.", true},
		{"booked", "", "", false},
		{"at_hub", "", "", false},
		{"nonsense", "", "", false},
	}
	for _, c := range cases {
		got, ok := Text(c.status, id, c.reason)
		if got != c.want || ok != c.ok {
			t.Errorf("Text(%q,%q) = %q,%v; want %q,%v", c.status, c.reason, got, ok, c.want, c.ok)
		}
	}
}

// With the real bus: a handler may publish a new event type to another
// subscriber without deadlocking, and every notification arrives.
func TestPublishFromHandlerOnRealBus(t *testing.T) {
	bus := events.NewBus(1) // tiny buffer exercises back-pressure
	repo := &fakeRepo{rcpt: map[string]Recipient{"o1": {UserID: "c1", TrackingID: "PK-1"}}}
	svc := NewNotificationService(repo, bus, nil)
	var mu sync.Mutex
	var created int
	bus.Subscribe(events.OrderStatusChanged, svc)
	bus.Subscribe(events.NotificationCreated, events.HandlerFunc(func(events.Event) {
		mu.Lock()
		created++
		mu.Unlock()
	}))
	for i := 0; i < 50; i++ {
		bus.Publish(status("o1", "in_transit", ""))
	}
	// Wait for the chain to finish before Close: events a handler publishes
	// after Close are dropped by design (the rows are already saved).
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		mu.Lock()
		n := created
		mu.Unlock()
		if n == 50 {
			break
		}
		time.Sleep(5 * time.Millisecond)
	}
	bus.Close()
	mu.Lock()
	defer mu.Unlock()
	if created != 50 {
		t.Fatalf("created = %d, want 50", created)
	}
}
