package rider

import (
	"context"
	"errors"
	"testing"
	"time"

	"raasta/internal/events"
	"raasta/internal/geo"
)

type fakeRepo struct {
	saveErr            error
	saved              int
	gotOrder           *string
	created            NewRider
	photo              []byte
	photoCT            string
	photoErr           error
	areas              []string
	areaErr            error
	home               string
	usage              map[string]AreaUsage
	tasks              []RiderTask
	avail              []Rider
	statsFrom, statsTo time.Time
}

func (f *fakeRepo) Create(_ context.Context, n NewRider) (Rider, error) {
	f.created = n
	return Rider{ID: "r1", Name: n.Name}, nil
}
func (f *fakeRepo) Get(context.Context, string) (Rider, error) {
	return Rider{ID: "r1", Zone: f.home, Areas: f.areas}, nil
}
func (f *fakeRepo) SetRiderAreas(_ context.Context, _ string, a []string) error {
	if f.areaErr != nil {
		return f.areaErr
	}
	f.areas = a
	return nil
}
func (f *fakeRepo) ActiveTasks(context.Context) ([]RiderTask, error)        { return f.tasks, nil }
func (f *fakeRepo) AreaUsage(context.Context) (map[string]AreaUsage, error) { return f.usage, nil }
func (f *fakeRepo) List(context.Context) ([]Rider, error)                   { return []Rider{{ID: "r1"}}, nil }
func (f *fakeRepo) ListAvailable(context.Context) ([]Rider, error)          { return nil, nil }
func (f *fakeRepo) SetActive(context.Context, string, bool) error           { return nil }
func (f *fakeRepo) SetRiderPhoto(_ context.Context, _, ct string, data []byte) error {
	f.photoCT, f.photo = ct, data
	return f.photoErr
}
func (f *fakeRepo) RiderPhoto(context.Context, string) ([]byte, string, error) {
	if f.photo == nil {
		return nil, "", ErrNotFound
	}
	return f.photo, f.photoCT, nil
}
func (f *fakeRepo) DayStats(_ context.Context, _ string, from, to time.Time) (DayStats, error) {
	f.statsFrom, f.statsTo = from, to
	return DayStats{DeliveredCount: 2, CodCollectedPKR: 900}, nil
}
func (f *fakeRepo) SaveLocation(_ context.Context, _ string, o *string, _, _ float64, _ time.Time) error {
	if f.saveErr != nil {
		return f.saveErr
	}
	f.saved++
	f.gotOrder = o
	return nil
}

type fakeBus struct{ got []events.Event }

func (b *fakeBus) Publish(e events.Event) { b.got = append(b.got, e) }

func TestMeUsesKarachiDay(t *testing.T) {
	repo := &fakeRepo{}
	s := NewRiderService(repo, &fakeBus{})
	// 20:00 UTC on 1 Dec = 01:00 on 2 Dec in Karachi.
	s.now = func() time.Time { return time.Date(2026, 12, 1, 20, 0, 0, 0, time.UTC) }
	p, err := s.Me(context.Background(), "r1")
	if err != nil {
		t.Fatal(err)
	}
	wantFrom := time.Date(2026, 12, 1, 19, 0, 0, 0, time.UTC)
	if !repo.statsFrom.Equal(wantFrom) || !repo.statsTo.Equal(wantFrom.Add(24*time.Hour)) {
		t.Fatalf("window = %v .. %v", repo.statsFrom, repo.statsTo)
	}
	if p.Today.DeliveredCount != 2 || p.Today.CodCollectedPKR != 900 || p.Areas == nil {
		t.Fatalf("profile = %+v", p)
	}
}

func TestUpdateLocationValidation(t *testing.T) {
	tests := []struct {
		name     string
		lat, lng float64
	}{
		{"lat high", 91, 10}, {"lat low", -91, 10},
		{"lng high", 10, 181}, {"lng low", 10, -181},
		{"both zero", 0, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			repo, bus := &fakeRepo{}, &fakeBus{}
			err := NewRiderService(repo, bus).UpdateLocation(context.Background(), "r1", tc.lat, tc.lng, "")
			if !errors.Is(err, ErrValidation) {
				t.Fatalf("err = %v, want ErrValidation", err)
			}
			if repo.saved != 0 || len(bus.got) != 0 {
				t.Fatal("must not save or publish on invalid input")
			}
		})
	}
}

func TestUpdateLocationPublishesAfterSave(t *testing.T) {
	repo, bus := &fakeRepo{}, &fakeBus{}
	s := NewRiderService(repo, bus)
	if err := s.UpdateLocation(context.Background(), "r1", 24.86, 67.0, "o1"); err != nil {
		t.Fatal(err)
	}
	if repo.saved != 1 || repo.gotOrder == nil || *repo.gotOrder != "o1" {
		t.Fatalf("save not called correctly: %+v", repo)
	}
	if len(bus.got) != 1 {
		t.Fatalf("events = %d, want 1", len(bus.got))
	}
	e := bus.got[0]
	p, ok := e.Payload.(events.LocationPayload)
	if e.Type != events.RiderLocation || e.OrderID != "o1" || !ok || p.RiderID != "r1" || p.Lat != 24.86 {
		t.Fatalf("bad event %+v", e)
	}
}

func TestUpdateLocationNoOrder(t *testing.T) {
	repo, bus := &fakeRepo{}, &fakeBus{}
	if err := NewRiderService(repo, bus).UpdateLocation(context.Background(), "r1", 1, 1, ""); err != nil {
		t.Fatal(err)
	}
	if repo.gotOrder != nil || bus.got[0].OrderID != "" {
		t.Fatal("empty order id must stay empty")
	}
}

func TestUpdateLocationSaveFailureNoPublish(t *testing.T) {
	repo, bus := &fakeRepo{saveErr: ErrNotFound}, &fakeBus{}
	err := NewRiderService(repo, bus).UpdateLocation(context.Background(), "r1", 1, 1, "o1")
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v", err)
	}
	if len(bus.got) != 0 {
		t.Fatal("published despite save failure")
	}
}

func TestCreateValidation(t *testing.T) {
	ok := NewRider{Name: "Ali", Email: "a@x.pk", PasswordHash: "h", Vehicle: "bike"}
	tests := []struct {
		name   string
		mutate func(*NewRider)
		valid  bool
	}{
		{"ok bike", func(*NewRider) {}, true},
		{"ok van", func(n *NewRider) { n.Vehicle = "van" }, true},
		{"bad vehicle", func(n *NewRider) { n.Vehicle = "car" }, false},
		{"no name", func(n *NewRider) { n.Name = " " }, false},
		{"no email", func(n *NewRider) { n.Email = "" }, false},
		{"no hash", func(n *NewRider) { n.PasswordHash = "" }, false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			n := ok
			tc.mutate(&n)
			_, err := NewRiderService(&fakeRepo{}, &fakeBus{}).Create(context.Background(), n)
			if tc.valid && err != nil {
				t.Fatalf("unexpected %v", err)
			}
			if !tc.valid && !errors.Is(err, ErrValidation) {
				t.Fatalf("err = %v, want ErrValidation", err)
			}
		})
	}
}

func TestPassThrough(t *testing.T) {
	s := NewRiderService(&fakeRepo{}, &fakeBus{})
	ctx := context.Background()
	if l, err := s.List(ctx); err != nil || len(l) != 1 {
		t.Fatal("list")
	}
	if r, err := s.Get(ctx, "r1"); err != nil || r.ID != "r1" {
		t.Fatal("get")
	}
	if err := s.SetActive(ctx, "r1", false); err != nil {
		t.Fatal("setactive")
	}
}

func TestSetPhoto(t *testing.T) {
	img := []byte{0xFF, 0xD8, 0xFF, 1, 2}
	repo, bus := &fakeRepo{}, &fakeBus{}
	s := NewRiderService(repo, bus)
	ctx := context.Background()

	if err := s.SetPhoto(ctx, "r1", "image/jpeg", img); err != nil {
		t.Fatal(err)
	}
	if repo.photoCT != "image/jpeg" || len(repo.photo) != len(img) {
		t.Errorf("stored %q %v", repo.photoCT, repo.photo)
	}
	if len(bus.got) != 1 || bus.got[0].Type != events.RiderPhotoUpdated {
		t.Fatalf("events %+v", bus.got)
	}
	if p, ok := bus.got[0].Payload.(events.RiderPhotoPayload); !ok || p.RiderID != "r1" {
		t.Errorf("payload %+v", bus.got[0].Payload)
	}
	data, ct, err := s.Photo(ctx, "r1")
	if err != nil || ct != "image/jpeg" || len(data) != len(img) {
		t.Errorf("Photo: %v %q %d", err, ct, len(data))
	}

	// rejections neither save nor publish
	bad := func(ct string, d []byte, want error) {
		t.Helper()
		r2, b2 := &fakeRepo{}, &fakeBus{}
		if err := NewRiderService(r2, b2).SetPhoto(ctx, "r1", ct, d); !errors.Is(err, want) {
			t.Errorf("%s/%d: err = %v, want %v", ct, len(d), err, want)
		}
		if r2.photo != nil || len(b2.got) != 0 {
			t.Errorf("%s/%d: saved or published", ct, len(d))
		}
	}
	bad("text/plain", img, ErrPhotoType)
	bad("image/jpeg", nil, ErrValidation)
	bad("image/jpeg", make([]byte, MaxPhotoBytes+1), ErrPhotoTooLarge)

	// a failed save publishes nothing
	r3, b3 := &fakeRepo{photoErr: ErrNotFound}, &fakeBus{}
	if err := NewRiderService(r3, b3).SetPhoto(ctx, "ghost", "image/png", img); !errors.Is(err, ErrNotFound) || len(b3.got) != 0 {
		t.Errorf("failed save: %v, %d events", err, len(b3.got))
	}
}

func TestSetAreasKeepsHomeAndPublishes(t *testing.T) {
	repo, bus := &fakeRepo{home: "F-7"}, &fakeBus{}
	got, err := NewRiderService(repo, bus).SetAreas(context.Background(), "r1", []string{"g-9", "Blue Area", "G-9"})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"Blue Area", "F-7", "G-9"} // home added back, duplicate dropped, names canonical
	if len(got.Areas) != 3 || got.Areas[0] != want[0] || got.Areas[1] != want[1] || got.Areas[2] != want[2] {
		t.Fatalf("areas = %v, want %v", got.Areas, want)
	}
	if len(bus.got) != 1 || bus.got[0].Type != events.RiderAreasChanged {
		t.Fatalf("events = %+v", bus.got)
	}
	p := bus.got[0].Payload.(events.RiderAreasPayload)
	if p.RiderID != "r1" || len(p.Areas) != 3 {
		t.Fatalf("payload = %+v", p)
	}
}

func TestSetAreasValidation(t *testing.T) {
	for name, in := range map[string][]string{"empty": nil, "unknown": {"F-7", "Atlantis"}} {
		t.Run(name, func(t *testing.T) {
			repo, bus := &fakeRepo{home: "F-7"}, &fakeBus{}
			_, err := NewRiderService(repo, bus).SetAreas(context.Background(), "r1", in)
			if !errors.Is(err, ErrInvalidAreas) {
				t.Fatalf("err = %v, want ErrInvalidAreas", err)
			}
			if repo.areas != nil || len(bus.got) != 0 {
				t.Fatal("must not save or publish on invalid input")
			}
		})
	}
}

func TestCreateDefaultsAreasToHome(t *testing.T) {
	repo := &fakeRepo{}
	n := NewRider{Name: "A", Email: "a@x.pk", PasswordHash: "h", Vehicle: "bike", Zone: "F-7"}
	if _, err := NewRiderService(repo, &fakeBus{}).Create(context.Background(), n); err != nil {
		t.Fatal(err)
	}
	if len(repo.created.Areas) != 1 || repo.created.Areas[0] != "F-7" {
		t.Fatalf("areas = %v", repo.created.Areas)
	}
	n.Areas = []string{"G-9", "Nowhere"}
	if _, err := NewRiderService(repo, &fakeBus{}).Create(context.Background(), n); !errors.Is(err, ErrInvalidAreas) {
		t.Fatalf("err = %v", err)
	}
}

func TestAreasListsWholeGazetteer(t *testing.T) {
	repo := &fakeRepo{usage: map[string]AreaUsage{
		"F-7": {Riders: []AreaRider{{ID: "r1", Name: "A"}}, WaitingOrders: 2, ActiveOrders: 1},
	}}
	got, err := NewRiderService(repo, &fakeBus{}).Areas(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != len(geo.Areas()) {
		t.Fatalf("len = %d", len(got))
	}
	for _, a := range got {
		if a.Riders == nil {
			t.Fatalf("%s: riders must be [] not null", a.Name)
		}
		if a.Name == "F-7" && (len(a.Riders) != 1 || a.WaitingOrders != 2 || a.ActiveOrders != 1) {
			t.Fatalf("F-7 = %+v", a)
		}
	}
}

func TestLiveStatus(t *testing.T) {
	now := time.Now()
	fresh, stale := now.Add(-time.Minute), now.Add(-30*time.Minute)
	repo := &fakeRepo{
		avail: []Rider{
			{ID: "free", LastSeenAt: &fresh},
			{ID: "busy", LastSeenAt: &fresh},
			{ID: "off", LastSeenAt: &stale},
			{ID: "never"},
		},
		tasks: []RiderTask{
			{RiderID: "busy", OrderID: "o1", Status: "assigned"},
			{RiderID: "busy", OrderID: "o2", Status: "in_transit"},
			{RiderID: "off", OrderID: "o3", Status: "assigned"},
		},
	}
	got, err := NewRiderService(repo, &fakeBus{}).Live(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"free": LiveFree, "busy": LiveBusy, "off": LiveOffline, "never": LiveOffline}
	for _, l := range got {
		if l.Status != want[l.ID] {
			t.Errorf("%s status = %s, want %s", l.ID, l.Status, want[l.ID])
		}
		if l.ID == "busy" && (l.CurrentTask == nil || l.CurrentTask.OrderID != "o2" || len(l.AssignedTasks) != 1) {
			t.Errorf("busy tasks = %+v %+v", l.CurrentTask, l.AssignedTasks)
		}
		if l.AssignedTasks == nil || l.Areas == nil {
			t.Errorf("%s: slices must be non-nil", l.ID)
		}
	}
}
