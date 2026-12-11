package store

import (
	"context"
	"os"
	"testing"
	"time"

	"raasta/internal/events"
)

func TestStoreIntegration(t *testing.T) {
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

	for i := 0; i < 2; i++ {
		if err := Migrate(ctx, pool); err != nil {
			t.Fatalf("migrate #%d: %v", i+1, err)
		}
	}

	var userID string
	if err := pool.QueryRow(ctx,
		`INSERT INTO users (name, email, password_hash, role)
		 VALUES ('T', 'store-test-' || gen_random_uuid() || '@x.pk', 'h', 'customer') RETURNING id`).Scan(&userID); err != nil {
		t.Fatal(err)
	}

	const ins = `INSERT INTO orders (tracking_id, customer_id, sender_name, sender_phone,
		recipient_name, recipient_phone, pickup_address, drop_address,
		weight_kg, length_cm, width_cm, height_cm, service_type, payment_type, price_pkr %s)
		VALUES ('PK-TEST-' || gen_random_uuid(), $1, 's', '1', 'r', '2', 'a', 'b', 1, 1, 1, 1,
		'standard', 'cod', 100 %s) RETURNING id`
	var orderID, status string
	if err := pool.QueryRow(ctx, sqlf(ins, "", ""), userID).Scan(&orderID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT status FROM orders WHERE id=$1`, orderID).Scan(&status); err != nil || status != "booked" {
		t.Fatalf("status = %q, err = %v", status, err)
	}
	if _, err := pool.Exec(ctx, sqlf(ins, ", status", ", 'teleported'"), userID); err == nil {
		t.Fatal("status 'teleported' was accepted")
	}

	repo := NewEventsRepo(pool)
	now := time.Now().UTC()
	if err := repo.InsertEvent(ctx, events.Event{Type: events.OrderCreated, OrderID: orderID, Payload: map[string]any{"a": 1}, TS: now}); err != nil {
		t.Fatal(err)
	}
	if err := repo.InsertEvent(ctx, events.Event{Type: events.RiderLocation, Payload: map[string]any{"lat": 33.7}, TS: now}); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM order_events WHERE order_id=$1 AND type='order.created'`, orderID).Scan(&n); err != nil || n != 1 {
		t.Fatalf("with order id: n=%d err=%v", n, err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM order_events WHERE order_id IS NULL AND type='rider.location'`).Scan(&n); err != nil || n < 1 {
		t.Fatalf("without order id: n=%d err=%v", n, err)
	}
}

func sqlf(tmpl, a, b string) string {
	out := tmpl
	out = replaceFirst(out, "%s", a)
	out = replaceFirst(out, "%s", b)
	return out
}

func replaceFirst(s, old, nw string) string {
	for i := 0; i+len(old) <= len(s); i++ {
		if s[i:i+len(old)] == old {
			return s[:i] + nw + s[i+len(old):]
		}
	}
	return s
}
