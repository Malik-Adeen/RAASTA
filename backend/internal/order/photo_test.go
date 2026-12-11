package order

import (
	"context"
	"errors"
	"testing"
	"time"

	"raasta/internal/events"
)

type savedPhoto struct {
	ct      string
	data    []byte
	riderID string
	at      time.Time
}

// photo storage for the shared fakeRepo (kept here so service_test.go stays untouched)
var fakePhotos = map[*fakeRepo]map[string]savedPhoto{}

func (r *fakeRepo) SavePhoto(_ context.Context, orderID string, st PhotoStage, ct string, data []byte, riderID string) (time.Time, error) {
	if fakePhotos[r] == nil {
		fakePhotos[r] = map[string]savedPhoto{}
	}
	at := time.Date(2026, 12, 2, 10, 0, len(fakePhotos[r]), 0, time.UTC)
	fakePhotos[r][orderID+"/"+string(st)] = savedPhoto{ct, data, riderID, at}
	return at, nil
}

func (r *fakeRepo) Photos(_ context.Context, orderID string) ([]PhotoMeta, error) {
	out := []PhotoMeta{}
	for _, st := range []PhotoStage{StagePickup, StageDelivery} {
		if p, ok := fakePhotos[r][orderID+"/"+string(st)]; ok {
			out = append(out, PhotoMeta{Stage: st, TakenAt: p.at})
		}
	}
	return out, nil
}

func (r *fakeRepo) PhotosFor(ctx context.Context, ids []string) (map[string][]PhotoMeta, error) {
	m := map[string][]PhotoMeta{}
	for _, id := range ids {
		m[id], _ = r.Photos(ctx, id)
	}
	return m, nil
}

func (r *fakeRepo) PhotoData(_ context.Context, orderID string, st PhotoStage) (string, []byte, error) {
	p, ok := fakePhotos[r][orderID+"/"+string(st)]
	if !ok {
		return "", nil, ErrNotFound
	}
	return p.ct, p.data, nil
}

func TestAddPhotoStageRules(t *testing.T) {
	img := []byte{0xFF, 0xD8, 0xFF, 1, 2, 3}
	cases := []struct {
		status Status
		stage  PhotoStage
		ok     bool
	}{
		{StatusBooked, StagePickup, false},
		{StatusAssigned, StagePickup, true},
		{StatusAtHub, StagePickup, true},
		{StatusPickedUp, StagePickup, true},
		{StatusInTransit, StagePickup, true},
		{StatusOutForDelivery, StagePickup, false},
		{StatusDelivered, StagePickup, false},
		{StatusAssigned, StageDelivery, false},
		{StatusPickedUp, StageDelivery, false},
		{StatusInTransit, StageDelivery, false},
		{StatusOutForDelivery, StageDelivery, true},
		{StatusDelivered, StageDelivery, true},
		{StatusFailed, StageDelivery, false},
		{StatusCancelled, StagePickup, false},
	}
	for _, c := range cases {
		t.Run(string(c.status)+"/"+string(c.stage), func(t *testing.T) {
			f := newFixture()
			o := book(t, f)
			st, err := StateFor(c.status)
			if err != nil {
				t.Fatal(err)
			}
			stored := f.repo.byID[o.ID]
			stored.SetState(st)
			f.bus.evs = nil

			meta, err := f.svc.AddPhoto(context.Background(), o.ID, c.stage, "image/jpeg", img, "rider-1")
			if !c.ok {
				if !errors.Is(err, ErrPhotoNotAllowed) {
					t.Fatalf("err = %v, want ErrPhotoNotAllowed", err)
				}
				if len(f.bus.evs) != 0 || len(fakePhotos[f.repo]) != 0 {
					t.Error("rejected photo was saved or published")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if meta.Stage != c.stage || meta.TakenAt.IsZero() {
				t.Errorf("meta %+v", meta)
			}
			if len(f.bus.evs) != 1 || f.bus.evs[0].Type != events.OrderPhotoAdded || f.bus.evs[0].OrderID != o.ID {
				t.Fatalf("events %+v", f.bus.evs)
			}
			p := f.bus.evs[0].Payload.(events.PhotoAddedPayload)
			if p.OrderID != o.ID || p.Stage != string(c.stage) || !p.TakenAt.Equal(meta.TakenAt) {
				t.Errorf("payload %+v", p)
			}
			if got := fakePhotos[f.repo][o.ID+"/"+string(c.stage)]; got.riderID != "rider-1" || got.ct != "image/jpeg" {
				t.Errorf("saved %+v", got)
			}
		})
	}
}

func TestAddPhotoValidation(t *testing.T) {
	f := newFixture()
	ctx := context.Background()
	o := book(t, f)
	if _, err := f.svc.Assign(ctx, o.ID, "rider-1", ""); err != nil {
		t.Fatal(err)
	}
	f.bus.evs = nil
	img := []byte{0xFF, 0xD8, 0xFF, 1}
	if _, err := f.svc.AddPhoto(ctx, o.ID, "side", "image/jpeg", img, ""); !errors.Is(err, ErrValidation) {
		t.Errorf("stage: %v", err)
	}
	if _, err := f.svc.AddPhoto(ctx, o.ID, StagePickup, "text/plain", img, ""); !errors.Is(err, ErrPhotoType) {
		t.Errorf("type: %v", err)
	}
	if _, err := f.svc.AddPhoto(ctx, o.ID, StagePickup, "image/jpeg", nil, ""); !errors.Is(err, ErrValidation) {
		t.Errorf("empty: %v", err)
	}
	if _, err := f.svc.AddPhoto(ctx, o.ID, StagePickup, "image/jpeg", make([]byte, MaxPhotoBytes+1), ""); !errors.Is(err, ErrPhotoTooLarge) {
		t.Errorf("size: %v", err)
	}
	if _, err := f.svc.AddPhoto(ctx, "missing", StagePickup, "image/jpeg", img, ""); !errors.Is(err, ErrNotFound) {
		t.Errorf("missing order: %v", err)
	}
	if len(f.bus.evs) != 0 {
		t.Errorf("events published on failure: %d", len(f.bus.evs))
	}
}

func TestTrackIncludesPhotos(t *testing.T) {
	f := newFixture()
	ctx := context.Background()
	o := book(t, f)
	if _, err := f.svc.Assign(ctx, o.ID, "rider-1", ""); err != nil {
		t.Fatal(err)
	}
	v, err := f.svc.Track(ctx, o.TrackingID)
	if err != nil || v.Photos == nil || len(v.Photos) != 0 {
		t.Fatalf("empty photos must be a non-nil empty slice: %+v %v", v.Photos, err)
	}
	meta, err := f.svc.AddPhoto(ctx, o.ID, StagePickup, "image/png", []byte("\x89PNG\r\n\x1a\n"), "")
	if err != nil {
		t.Fatal(err)
	}
	v, _ = f.svc.Track(ctx, o.TrackingID)
	want := PhotoURL(o.TrackingID, meta)
	if len(v.Photos) != 1 || v.Photos[0].URL != want || v.Photos[0].Stage != StagePickup {
		t.Fatalf("photos %+v want url %s", v.Photos, want)
	}
	ct, data, err := f.svc.PhotoByTracking(ctx, o.TrackingID, StagePickup)
	if err != nil || ct != "image/png" || len(data) != 8 {
		t.Errorf("PhotoByTracking: %s %d %v", ct, len(data), err)
	}
	if _, _, err := f.svc.PhotoByTracking(ctx, o.TrackingID, StageDelivery); !errors.Is(err, ErrNotFound) {
		t.Errorf("no delivery photo: %v", err)
	}
	if _, _, err := f.svc.PhotoByTracking(ctx, o.TrackingID, "x"); !errors.Is(err, ErrNotFound) {
		t.Errorf("bad stage: %v", err)
	}
}
