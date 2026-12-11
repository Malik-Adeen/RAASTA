package store

import (
	"context"
	"errors"
	"os"
	"reflect"
	"testing"
	"time"

	"raasta/internal/rider"
)

func TestRiderAreasIntegration(t *testing.T) {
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

	email := "areas-" + time.Now().Format("150405.000000000") + "@raasta.pk"
	// Home area G-11 is rarely used by other tests, so counts are predictable.
	r, err := repo.Create(ctx, rider.NewRider{Name: "Areas Rider", Email: email, PasswordHash: "h",
		Vehicle: "bike", Zone: "G-11", Areas: []string{"E-11"}})
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"E-11", "G-11"}; !reflect.DeepEqual(r.Areas, want) {
		t.Fatalf("created areas = %v, want %v (home added)", r.Areas, want)
	}

	if err := repo.SetRiderAreas(ctx, r.ID, []string{"G-11", "G-10", "PWD"}); err != nil {
		t.Fatal(err)
	}
	got, err := repo.Get(ctx, r.ID)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"G-10", "G-11", "PWD"}; !reflect.DeepEqual(got.Areas, want) {
		t.Fatalf("areas after replace = %v, want %v", got.Areas, want)
	}
	list, err := repo.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, x := range list {
		if x.ID == r.ID {
			found = true
			if len(x.Areas) != 3 {
				t.Fatalf("list areas = %v", x.Areas)
			}
		}
	}
	if !found {
		t.Fatal("rider missing from list")
	}

	// Coverage: active rider counted, inactive rider not.
	usage, err := repo.AreaUsage(ctx)
	if err != nil {
		t.Fatal(err)
	}
	has := func(area string) bool {
		for _, ar := range usage[area].Riders {
			if ar.ID == r.ID {
				return true
			}
		}
		return false
	}
	if !has("PWD") || !has("G-10") || has("E-11") {
		t.Fatalf("coverage wrong: PWD=%v G-10=%v E-11=%v", has("PWD"), has("G-10"), has("E-11"))
	}
	if err := repo.SetActive(ctx, r.ID, false); err != nil {
		t.Fatal(err)
	}
	if usage, err = repo.AreaUsage(ctx); err != nil {
		t.Fatal(err)
	}
	if has("PWD") {
		t.Fatal("inactive rider must not count as coverage")
	}

	if _, err := repo.ActiveTasks(ctx); err != nil {
		t.Fatalf("ActiveTasks: %v", err)
	}

	if err := repo.SetRiderAreas(ctx, "00000000-0000-0000-0000-000000000000", []string{"F-7"}); !errors.Is(err, rider.ErrNotFound) {
		t.Fatalf("unknown rider err = %v", err)
	}
	if err := repo.SetRiderAreas(ctx, "not-a-uuid", []string{"F-7"}); !errors.Is(err, rider.ErrNotFound) {
		t.Fatalf("malformed id err = %v", err)
	}

	// Cascade: deleting the rider row removes its areas.
	if _, err := pool.Exec(ctx, `DELETE FROM riders WHERE user_id = $1`, r.ID); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM rider_areas WHERE rider_id = $1`, r.ID).Scan(&n); err != nil || n != 0 {
		t.Fatalf("rider_areas rows left = %d err %v", n, err)
	}
}
