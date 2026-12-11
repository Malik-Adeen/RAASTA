package store

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"raasta/internal/alerts"
)

func TestOpsReposIntegration(t *testing.T) {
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

	var userID, orderID string
	if err := pool.QueryRow(ctx,
		`INSERT INTO users (name, email, password_hash, role)
		 VALUES ('T', 'ops-test-' || gen_random_uuid() || '@x.pk', 'h', 'customer') RETURNING id::text`).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx,
		`INSERT INTO orders (tracking_id, customer_id, sender_name, sender_phone, recipient_name, recipient_phone,
		   pickup_address, drop_address, drop_lat, drop_lng, weight_kg, length_cm, width_cm, height_cm,
		   service_type, payment_type, price_pkr, status, updated_at, eta_at)
		 VALUES ('PK-OPS-' || gen_random_uuid(), $1, 's', '1', 'r', '2', 'a', 'b', 31.5, 74.3, 1, 1, 1, 1,
		   'standard', 'cod', 100, 'booked', now() - interval '1 hour', now() - interval '5 minutes') RETURNING id::text`,
		userID).Scan(&orderID); err != nil {
		t.Fatal(err)
	}
	defer pool.Exec(ctx, `DELETE FROM orders WHERE id = $1::uuid`, orderID)

	ar := NewAlertsRepo(pool)
	a, created, err := ar.Raise(ctx, orderID, "failed", "boom")
	if err != nil || !created || a.OrderID != orderID {
		t.Fatalf("raise: %+v %v %v", a, created, err)
	}
	if _, created, _ = ar.Raise(ctx, orderID, "failed", "again"); created {
		t.Fatal("duplicate alert was created")
	}
	open, err := ar.List(ctx, true, 500)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, x := range open {
		found = found || x.ID == a.ID
	}
	if !found {
		t.Fatal("alert not listed")
	}
	un, err := ar.UnassignedOlderThan(ctx, 15*time.Minute)
	if err != nil || !contains(un, orderID) {
		t.Fatalf("unassigned: %v %v", un, err)
	}
	od, err := ar.OverdueETA(ctx)
	if err != nil || !contains(od, orderID) {
		t.Fatalf("overdue: %v %v", od, err)
	}
	if _, err := ar.Resolve(ctx, a.ID); err != nil {
		t.Fatal(err)
	}
	// "failed" is event-driven, so a dismissal does not snooze it.
	if _, created, _ = ar.Raise(ctx, orderID, "failed", "after resolve"); !created {
		t.Fatal("expected new alert after resolve")
	}
	// Dismissed sweep kinds are snoozed for 30 minutes.
	u, created, _ := ar.Raise(ctx, orderID, "unassigned", "u")
	if !created {
		t.Fatal("unassigned not raised")
	}
	if _, err := ar.Resolve(ctx, u.ID); err != nil {
		t.Fatal(err)
	}
	if _, created, _ = ar.Raise(ctx, orderID, "unassigned", "u2"); created {
		t.Fatal("dismissed unassigned alert re-raised inside the snooze window")
	}
	if _, err := pool.Exec(ctx, `UPDATE alerts SET resolved_at = now() - interval '31 minutes' WHERE id = $1::uuid`, u.ID); err != nil {
		t.Fatal(err)
	}
	if _, created, _ = ar.Raise(ctx, orderID, "unassigned", "u3"); !created {
		t.Fatal("unassigned not re-raised after the snooze window")
	}
	// ResolveForOrder closes only the requested open kinds, with no snooze.
	closed, err := ar.ResolveForOrder(ctx, orderID, "unassigned", "delayed")
	if err != nil || len(closed) != 1 || closed[0].Kind != "unassigned" || !closed[0].Resolved {
		t.Fatalf("ResolveForOrder: %+v %v", closed, err)
	}
	if again, _ := ar.ResolveForOrder(ctx, orderID, "unassigned"); len(again) != 0 {
		t.Fatalf("second ResolveForOrder returned %+v", again)
	}
	var nOpen int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM alerts WHERE order_id = $1::uuid AND kind = 'failed' AND NOT resolved`, orderID).Scan(&nOpen); err != nil || nOpen != 1 {
		t.Fatalf("failed alert should stay open: %d %v", nOpen, err)
	}
	var res string
	if err := pool.QueryRow(ctx, `SELECT resolution FROM alerts WHERE id = $1::uuid`, closed[0].ID).Scan(&res); err != nil || res != "auto" {
		t.Fatalf("resolution = %q %v", res, err)
	}
	if _, created, _ = ar.Raise(ctx, orderID, "unassigned", "u4"); !created {
		t.Fatal("auto-resolved alert must not snooze the sweep")
	}
	if _, err := ar.Resolve(ctx, "00000000-0000-0000-0000-000000000000"); !errors.Is(err, alerts.ErrNotFound) {
		t.Fatalf("resolve missing: %v", err)
	}

	er := NewETARepo(pool)
	drop, status, eta, err := er.Destination(ctx, orderID)
	if err != nil || status != "booked" || drop.Lat != 31.5 || eta == nil {
		t.Fatalf("destination: %+v %s %v %v", drop, status, eta, err)
	}
	want := time.Now().Add(10 * time.Minute).UTC().Truncate(time.Second)
	if err := er.SaveETA(ctx, orderID, want); err != nil {
		t.Fatal(err)
	}
	if _, _, eta, _ = er.Destination(ctx, orderID); eta == nil || !eta.Equal(want) {
		t.Fatalf("eta = %v, want %v", eta, want)
	}

	rr := NewReportsRepo(pool)
	m, err := rr.CountByStatusBetween(ctx, time.Now().Add(-time.Minute), time.Now().Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	_ = m
	if _, err := rr.ListHubs(ctx); err != nil {
		t.Fatal(err)
	}
}

func contains(s []string, v string) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}
