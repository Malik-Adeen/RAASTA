package store

import (
	"bytes"
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"raasta/internal/order"
)

func TestPhotosRepoIntegration(t *testing.T) {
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
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}

	var custID, riderID string
	must(pool.QueryRow(ctx, `INSERT INTO users (name,email,password_hash,role)
		VALUES ('C','photos-c-'||gen_random_uuid()||'@x.pk','h','customer') RETURNING id`).Scan(&custID))
	must(pool.QueryRow(ctx, `INSERT INTO users (name,email,password_hash,role)
		VALUES ('R','photos-r-'||gen_random_uuid()||'@x.pk','h','rider') RETURNING id`).Scan(&riderID))
	_, err = pool.Exec(ctx, `INSERT INTO riders (user_id, vehicle) VALUES ($1,'bike')`, riderID)
	must(err)

	repo := NewOrdersRepo(pool)
	mk := func(tid string) *order.Order {
		o := order.NewOrder()
		o.TrackingID = tid
		o.CustomerID = custID
		o.Sender = order.Contact{Name: "S", Phone: "1"}
		o.Recipient = order.Contact{Name: "R", Phone: "2"}
		o.Pickup = order.Location{Address: "A", Lat: 33.69, Lng: 73.05}
		o.Drop = order.Location{Address: "B", Lat: 33.72, Lng: 73.08}
		o.Parcel = order.ParcelSpec{WeightKg: 1, LengthCm: 1, WidthCm: 1, HeightCm: 1}
		o.ServiceType, o.PaymentType = order.ServiceStandard, order.PaymentCOD
		o.PricePKR = 100
		o.SetDeliveryOTP("4821")
		return o
	}
	suffix := time.Now().Format("150405.000000")
	o1, o2 := mk("PK-PH1-"+suffix), mk("PK-PH2-"+suffix)
	must(repo.Create(ctx, o1, nil))
	must(repo.Create(ctx, o2, nil))

	// none yet
	ps, err := repo.Photos(ctx, o1.ID)
	must(err)
	if ps == nil || len(ps) != 0 {
		t.Fatalf("photos before = %#v", ps)
	}
	if _, _, err := repo.PhotoData(ctx, o1.ID, order.StagePickup); !errors.Is(err, order.ErrNotFound) {
		t.Fatalf("PhotoData none: %v", err)
	}

	// insert
	first := bytes.Repeat([]byte{0xFF, 0xD8, 0xFF}, 100)
	at1, err := repo.SavePhoto(ctx, o1.ID, order.StagePickup, "image/jpeg", first, riderID)
	must(err)
	ct, data, err := repo.PhotoData(ctx, o1.ID, order.StagePickup)
	must(err)
	if ct != "image/jpeg" || !bytes.Equal(data, first) {
		t.Fatalf("PhotoData: %s %d bytes", ct, len(data))
	}

	// upsert replaces, same row, new timestamp, taken_by cleared by dispatcher upload
	second := []byte("\x89PNG\r\n\x1a\nxyz")
	at2, err := repo.SavePhoto(ctx, o1.ID, order.StagePickup, "image/png", second, "")
	must(err)
	if !at2.After(at1) {
		t.Errorf("replace timestamp %v not after %v", at2, at1)
	}
	var rows int
	var takenBy *string
	must(pool.QueryRow(ctx, `SELECT count(*), max(taken_by::text) FROM proofs WHERE order_id=$1 AND kind='photo' AND stage='pickup'`, o1.ID).Scan(&rows, &takenBy))
	if rows != 1 || takenBy != nil {
		t.Fatalf("after upsert rows=%d takenBy=%v", rows, takenBy)
	}
	ct, data, err = repo.PhotoData(ctx, o1.ID, order.StagePickup)
	must(err)
	if ct != "image/png" || !bytes.Equal(data, second) {
		t.Fatalf("replaced PhotoData: %s %q", ct, data)
	}

	// second stage + listing
	if _, err := repo.SavePhoto(ctx, o1.ID, order.StageDelivery, "image/jpeg", first, riderID); err != nil {
		t.Fatal(err)
	}
	ps, err = repo.Photos(ctx, o1.ID)
	must(err)
	if len(ps) != 2 || ps[0].Stage != order.StagePickup || ps[1].Stage != order.StageDelivery || !ps[0].TakenAt.Equal(at2) {
		t.Fatalf("Photos = %+v", ps)
	}
	m, err := repo.PhotosFor(ctx, []string{o1.ID, o2.ID})
	must(err)
	if len(m[o1.ID]) != 2 || len(m[o2.ID]) != 0 {
		t.Fatalf("PhotosFor = %+v", m)
	}

	// the otp proof written on delivery is not a photo and is unaffected
	if _, err := pool.Exec(ctx, `INSERT INTO proofs (order_id, kind, verified_at) VALUES ($1,'otp',now())`, o1.ID); err != nil {
		t.Fatalf("otp proof insert: %v", err)
	}

	// constraints
	if _, err := repo.SavePhoto(ctx, o1.ID, "side", "image/jpeg", first, ""); err == nil {
		t.Error("bad stage accepted")
	}
	if _, err := pool.Exec(ctx, `INSERT INTO proofs (order_id, kind) VALUES ($1,'photo')`, o1.ID); err == nil {
		t.Error("photo row without stage/data accepted")
	}
	if _, err := repo.SavePhoto(ctx, "00000000-0000-0000-0000-000000000000", order.StagePickup, "image/jpeg", first, ""); !errors.Is(err, order.ErrNotFound) {
		t.Errorf("unknown order: %v", err)
	}
	if _, err := repo.SavePhoto(ctx, o2.ID, order.StagePickup, "image/jpeg", first, "00000000-0000-0000-0000-000000000000"); !errors.Is(err, order.ErrRiderNotFound) {
		t.Errorf("unknown rider: %v", err)
	}
}
