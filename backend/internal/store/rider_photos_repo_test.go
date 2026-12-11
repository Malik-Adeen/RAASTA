package store

import (
	"bytes"
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"raasta/internal/order"
	"raasta/internal/rider"
)

func TestRiderPhotoRepoIntegration(t *testing.T) {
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

	email := "rider-photo-" + time.Now().Format("150405.000000000") + "@raasta.pk"
	r, err := repo.Create(ctx, rider.NewRider{Name: "Hira Javed", Email: email, Phone: "0300", PasswordHash: "h", Vehicle: "bike", Zone: "F-7"})
	if err != nil {
		t.Fatal(err)
	}
	if r.HasPhoto {
		t.Fatal("new rider must not have a photo")
	}

	// none yet
	if _, _, err := repo.RiderPhoto(ctx, r.ID); !errors.Is(err, rider.ErrNotFound) {
		t.Fatalf("RiderPhoto none: %v", err)
	}

	// set, read back, flag flips in Get and List without loading bytes
	first := bytes.Repeat([]byte{0xFF, 0xD8, 0xFF}, 100)
	if err := repo.SetRiderPhoto(ctx, r.ID, "image/jpeg", first); err != nil {
		t.Fatal(err)
	}
	data, ct, err := repo.RiderPhoto(ctx, r.ID)
	if err != nil || ct != "image/jpeg" || !bytes.Equal(data, first) {
		t.Fatalf("RiderPhoto: %v %s %d bytes", err, ct, len(data))
	}
	got, err := repo.Get(ctx, r.ID)
	if err != nil || !got.HasPhoto {
		t.Fatalf("Get after set: %+v %v", got, err)
	}
	list, err := repo.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, x := range list {
		if x.ID == r.ID {
			found = true
			if !x.HasPhoto {
				t.Error("List: hasPhoto false")
			}
		}
	}
	if !found {
		t.Error("rider missing from List")
	}

	// replace
	second := []byte("\x89PNG\r\n\x1a\nxyz")
	if err := repo.SetRiderPhoto(ctx, r.ID, "image/png", second); err != nil {
		t.Fatal(err)
	}
	data, ct, err = repo.RiderPhoto(ctx, r.ID)
	if err != nil || ct != "image/png" || !bytes.Equal(data, second) {
		t.Fatalf("replaced: %v %s %q", err, ct, data)
	}

	// public view: name, vehicle, flag
	tr, err := repo.TrackRider(ctx, r.ID)
	if err != nil || tr.Name != "Hira Javed" || tr.Vehicle != "bike" || !tr.HasPhoto {
		t.Fatalf("TrackRider: %+v %v", tr, err)
	}

	// unknown or malformed ids
	const ghost = "00000000-0000-0000-0000-000000000000"
	if err := repo.SetRiderPhoto(ctx, ghost, "image/jpeg", first); !errors.Is(err, rider.ErrNotFound) {
		t.Errorf("SetRiderPhoto unknown: %v", err)
	}
	if err := repo.SetRiderPhoto(ctx, "not-a-uuid", "image/jpeg", first); !errors.Is(err, rider.ErrNotFound) {
		t.Errorf("SetRiderPhoto malformed: %v", err)
	}
	if _, _, err := repo.RiderPhoto(ctx, ghost); !errors.Is(err, rider.ErrNotFound) {
		t.Errorf("RiderPhoto unknown: %v", err)
	}
	if _, err := repo.TrackRider(ctx, ghost); !errors.Is(err, order.ErrNotFound) {
		t.Errorf("TrackRider unknown: %v", err)
	}
}
