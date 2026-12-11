package store

import (
	"context"
	"errors"
	"os"
	"testing"

	"raasta/internal/notify"
)

func TestNotificationsRepoIntegration(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err := Migrate(ctx, pool); err != nil {
		t.Fatal(err)
	}
	repo := NewNotificationsRepo(pool)

	mkUser := func(role string) string {
		var id string
		if err := pool.QueryRow(ctx,
			`INSERT INTO users (name, email, password_hash, role)
			 VALUES ('N', 'notif-' || gen_random_uuid() || '@x.pk', 'h', $1) RETURNING id::text`, role).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	mkOrder := func(customer string) (id, tracking string) {
		if err := pool.QueryRow(ctx,
			`INSERT INTO orders (tracking_id, customer_id, sender_name, sender_phone,
			   recipient_name, recipient_phone, pickup_address, drop_address,
			   weight_kg, length_cm, width_cm, height_cm, service_type, payment_type, price_pkr)
			 VALUES ('PK-NT-' || gen_random_uuid(), $1, 's', '1', 'r', '2', 'a', 'b', 1, 1, 1, 1, 'standard', 'cod', 100)
			 RETURNING id::text, tracking_id`, customer).Scan(&id, &tracking); err != nil {
			t.Fatal(err)
		}
		return
	}
	cust, other, disp := mkUser("customer"), mkUser("customer"), mkUser("dispatcher")
	orderID, tracking := mkOrder(cust)

	rc, ok, err := repo.Recipient(ctx, orderID)
	if err != nil || !ok || rc.UserID != cust || rc.TrackingID != tracking || rc.Email == "" {
		t.Fatalf("recipient = %+v ok=%v err=%v", rc, ok, err)
	}
	walkInOrder, _ := mkOrder(disp) // booked by a dispatcher: no customer to notify
	if _, ok, err := repo.Recipient(ctx, walkInOrder); err != nil || ok {
		t.Fatalf("dispatcher-booked order: ok=%v err=%v", ok, err)
	}

	n1, err := repo.Insert(ctx, cust, orderID, "first")
	if err != nil || n1.ID == "" || n1.TrackingID != tracking || n1.Read || n1.UserID != cust {
		t.Fatalf("insert = %+v err=%v", n1, err)
	}
	n2, err := repo.Insert(ctx, cust, orderID, "second")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := repo.Insert(ctx, other, orderID, "not yours"); err != nil {
		t.Fatal(err)
	}

	items, err := repo.ListForUser(ctx, cust, 10, 0)
	if err != nil || len(items) != 2 || items[0].ID != n2.ID || items[1].ID != n1.ID {
		t.Fatalf("list = %+v err=%v", items, err)
	}
	if page, _ := repo.ListForUser(ctx, cust, 1, 1); len(page) != 1 || page[0].ID != n1.ID {
		t.Fatalf("offset page = %+v", page)
	}
	if n, err := repo.UnreadCount(ctx, cust); err != nil || n != 2 {
		t.Fatalf("unread = %d err=%v", n, err)
	}

	// Scoping: another user cannot mark my notification; bad ids are not found.
	if err := repo.MarkRead(ctx, other, n1.ID); !errors.Is(err, notify.ErrNotFound) {
		t.Fatalf("foreign MarkRead err = %v", err)
	}
	if err := repo.MarkRead(ctx, cust, "not-a-uuid"); !errors.Is(err, notify.ErrNotFound) {
		t.Fatalf("bad id err = %v", err)
	}
	if n, _ := repo.UnreadCount(ctx, cust); n != 2 {
		t.Fatalf("unread after foreign mark = %d", n)
	}
	if err := repo.MarkRead(ctx, cust, n1.ID); err != nil {
		t.Fatal(err)
	}
	if err := repo.MarkRead(ctx, cust, n1.ID); err != nil { // idempotent
		t.Fatal(err)
	}
	if n, _ := repo.UnreadCount(ctx, cust); n != 1 {
		t.Fatalf("unread = %d, want 1", n)
	}
	if err := repo.MarkAllRead(ctx, cust); err != nil {
		t.Fatal(err)
	}
	if n, _ := repo.UnreadCount(ctx, cust); n != 0 {
		t.Fatalf("unread = %d, want 0", n)
	}
	if n, _ := repo.UnreadCount(ctx, other); n != 1 {
		t.Fatalf("other's unread = %d, want 1 (read-all must be scoped)", n)
	}
}
