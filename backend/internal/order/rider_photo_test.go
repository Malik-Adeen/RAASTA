package order

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

type fakeRiderLookup struct {
	name     string
	hasPhoto bool
	photo    []byte
	err      error
}

func (l fakeRiderLookup) TrackRider(context.Context, string) (TrackRider, error) {
	return TrackRider{Name: l.name, Vehicle: "bike", HasPhoto: l.hasPhoto}, l.err
}

func (l fakeRiderLookup) RiderPhoto(context.Context, string) ([]byte, string, error) {
	if l.photo == nil {
		return nil, "", ErrNotFound
	}
	return l.photo, "image/jpeg", nil
}

// bookedWithRider books an order, gives it rider-1 and forces the status.
func bookedWithRider(t *testing.T, f *fixture, st Status) *Order {
	t.Helper()
	o := book(t, f)
	s, err := StateFor(st)
	if err != nil {
		t.Fatal(err)
	}
	stored := f.repo.byID[o.ID]
	rid := "rider-1"
	stored.RiderID = &rid
	stored.SetState(s)
	return stored
}

func TestTrackRiderOnlyWhileWithRider(t *testing.T) {
	cases := []struct {
		status  Status
		visible bool
	}{
		{StatusBooked, false},
		{StatusAtHub, false},
		{StatusAssigned, true},
		{StatusPickedUp, true},
		{StatusInTransit, true},
		{StatusOutForDelivery, true},
		{StatusDelivered, false},
		{StatusFailed, false},
		{StatusRescheduled, false},
		{StatusReturnedToSender, false},
		{StatusCancelled, false},
	}
	for _, c := range cases {
		t.Run(string(c.status), func(t *testing.T) {
			f := newFixture()
			f.svc.SetRiderLookup(fakeRiderLookup{name: "Hira Javed", hasPhoto: true, photo: []byte{0xFF, 0xD8, 0xFF}})
			o := bookedWithRider(t, f, c.status)

			v, err := f.svc.Track(context.Background(), o.TrackingID)
			if err != nil {
				t.Fatal(err)
			}
			raw, _ := json.Marshal(v)
			if !c.visible {
				if v.Rider != nil || strings.Contains(string(raw), `"rider"`) {
					t.Errorf("rider present in %s: %s", c.status, raw)
				}
			} else {
				if v.Rider == nil || v.Rider.Name != "Hira" || v.Rider.Vehicle != "bike" || !v.Rider.HasPhoto {
					t.Fatalf("rider = %+v", v.Rider)
				}
				if !strings.Contains(string(raw), `"rider":{"name":"Hira","vehicle":"bike","hasPhoto":true}`) {
					t.Errorf("json %s", raw)
				}
			}
			for _, banned := range []string{"Javed", "phone", "email"} {
				if strings.Contains(string(raw), banned) {
					t.Errorf("track json leaks %q: %s", banned, raw)
				}
			}

			_, ct, err := f.svc.RiderPhotoByTracking(context.Background(), o.TrackingID)
			if c.visible {
				if err != nil || ct != "image/jpeg" {
					t.Errorf("photo: %v %q", err, ct)
				}
			} else if !errors.Is(err, ErrNotFound) {
				t.Errorf("photo err = %v, want ErrNotFound", err)
			}
		})
	}
}

func TestTrackRiderMissingPieces(t *testing.T) {
	ctx := context.Background()

	// no lookup configured: no rider, photo is 404
	f := newFixture()
	o := bookedWithRider(t, f, StatusOutForDelivery)
	if v, err := f.svc.Track(ctx, o.TrackingID); err != nil || v.Rider != nil {
		t.Errorf("no lookup: %+v %v", v.Rider, err)
	}
	if _, _, err := f.svc.RiderPhotoByTracking(ctx, o.TrackingID); !errors.Is(err, ErrNotFound) {
		t.Errorf("no lookup photo: %v", err)
	}

	// rider without a photo: block present with hasPhoto=false, photo 404
	f = newFixture()
	f.svc.SetRiderLookup(fakeRiderLookup{name: "Ali Haider"})
	o = bookedWithRider(t, f, StatusOutForDelivery)
	v, err := f.svc.Track(ctx, o.TrackingID)
	if err != nil || v.Rider == nil || v.Rider.HasPhoto {
		t.Errorf("no photo: %+v %v", v.Rider, err)
	}
	if _, _, err := f.svc.RiderPhotoByTracking(ctx, o.TrackingID); !errors.Is(err, ErrNotFound) {
		t.Errorf("no photo bytes: %v", err)
	}

	// unassigned order and unknown tracking id
	f = newFixture()
	f.svc.SetRiderLookup(fakeRiderLookup{name: "Ali Haider", photo: []byte{1}})
	o = book(t, f)
	if _, _, err := f.svc.RiderPhotoByTracking(ctx, o.TrackingID); !errors.Is(err, ErrNotFound) {
		t.Errorf("unassigned: %v", err)
	}
	if _, _, err := f.svc.RiderPhotoByTracking(ctx, "PK-00-00000"); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown: %v", err)
	}

	// a failing lookup must not break tracking
	f = newFixture()
	f.svc.SetRiderLookup(fakeRiderLookup{err: errors.New("db down")})
	o = bookedWithRider(t, f, StatusOutForDelivery)
	if v, err := f.svc.Track(ctx, o.TrackingID); err != nil || v.Rider != nil {
		t.Errorf("lookup error: %+v %v", v.Rider, err)
	}
}
