package store

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"raasta/internal/rider"
)

func TestRidersRepoIntegration(t *testing.T) {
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
	repo := NewRidersRepo(pool)

	email := "Rider-" + time.Now().Format("150405.000000000") + "@Raasta.pk"
	r, err := repo.Create(ctx, rider.NewRider{Name: "Test Rider", Email: email, Phone: "0300", PasswordHash: "h", Vehicle: "bike", Zone: "North"})
	if err != nil {
		t.Fatal(err)
	}
	if r.ID == "" || r.Name != "Test Rider" || r.Zone != "North" || !r.Active || r.Load != 0 || r.HasPosition() {
		t.Fatalf("unexpected rider %+v", r)
	}
	var stored string
	if err := pool.QueryRow(ctx, `SELECT email FROM users WHERE id=$1`, r.ID).Scan(&stored); err != nil || stored != strings.ToLower(email) {
		t.Fatalf("email stored %q err %v", stored, err)
	}

	// duplicate email (different case)
	_, err = repo.Create(ctx, rider.NewRider{Name: "Dup", Email: strings.ToUpper(email), PasswordHash: "h", Vehicle: "van"})
	if !errors.Is(err, rider.ErrEmailTaken) {
		t.Fatalf("dup err = %v", err)
	}

	// SaveLocation
	at := time.Now().UTC().Truncate(time.Millisecond)
	if err := repo.SaveLocation(ctx, r.ID, nil, 24.86, 67.01, at); err != nil {
		t.Fatal(err)
	}
	got, err := repo.Get(ctx, r.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !got.HasPosition() || *got.LastLat != 24.86 || *got.LastLng != 67.01 || got.LastSeenAt == nil {
		t.Fatalf("last_* not updated: %+v", got)
	}
	var n int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM rider_locations WHERE rider_id=$1`, r.ID).Scan(&n)
	if n != 1 {
		t.Fatalf("rider_locations rows = %d", n)
	}
	if err := repo.SaveLocation(ctx, "00000000-0000-0000-0000-000000000000", nil, 1, 1, at); !errors.Is(err, rider.ErrNotFound) {
		t.Fatalf("unknown rider err = %v", err)
	}

	// Load counts only active statuses
	var cust string
	if err := pool.QueryRow(ctx, `INSERT INTO users (name,email,password_hash,role)
		VALUES ('C', 'c-' || gen_random_uuid() || '@x.pk','h','customer') RETURNING id`).Scan(&cust); err != nil {
		t.Fatal(err)
	}
	for _, st := range []string{"assigned", "picked_up", "in_transit", "out_for_delivery", "delivered", "failed", "cancelled"} {
		if _, err := pool.Exec(ctx, `INSERT INTO orders (tracking_id, customer_id, sender_name, sender_phone,
			recipient_name, recipient_phone, pickup_address, drop_address, weight_kg, length_cm, width_cm, height_cm,
			service_type, payment_type, price_pkr, status, rider_id)
			VALUES ('PK-RT-' || gen_random_uuid(), $1,'s','1','r','2','a','b',1,1,1,1,'standard','cod',100,$2,$3)`,
			cust, st, r.ID); err != nil {
			t.Fatal(err)
		}
	}
	got, _ = repo.Get(ctx, r.ID)
	if got.Load != 4 {
		t.Fatalf("load = %d, want 4", got.Load)
	}

	// SetActive + ListAvailable
	if err := repo.SetActive(ctx, r.ID, false); err != nil {
		t.Fatal(err)
	}
	avail, err := repo.ListAvailable(ctx)
	if err != nil {
		t.Fatal(err)
	}
	for _, a := range avail {
		if a.ID == r.ID {
			t.Fatal("inactive rider listed as available")
		}
	}
	if err := repo.SetActive(ctx, "00000000-0000-0000-0000-000000000000", true); !errors.Is(err, rider.ErrNotFound) {
		t.Fatalf("setactive unknown err = %v", err)
	}
	if _, err := repo.Get(ctx, "00000000-0000-0000-0000-000000000000"); !errors.Is(err, rider.ErrNotFound) {
		t.Fatalf("get unknown err = %v", err)
	}
}

func TestRiderDayStatsIntegration(t *testing.T) {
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
	repo := NewRidersRepo(pool)
	r, err := repo.Create(ctx, rider.NewRider{Name: "Stats Rider", Email: "stats-" + time.Now().Format("150405.000000000") + "@raasta.pk",
		PasswordHash: "h", Vehicle: "bike", Zone: "G-11"})
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	st, err := repo.DayStats(ctx, r.ID, now.Add(-24*time.Hour), now.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if st != (rider.DayStats{}) {
		t.Fatalf("new rider stats = %+v, want zero", st)
	}
}
