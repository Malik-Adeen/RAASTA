package admin

import (
	"context"
	"testing"
	"time"
)

type fakeRepo struct {
	today, yday map[string]int
	from        []time.Time
	to          time.Time
}

func (f *fakeRepo) CountByStatusBetween(_ context.Context, from, to time.Time) (map[string]int, error) {
	f.from = append(f.from, from)
	if len(f.from) == 1 {
		return f.today, nil
	}
	return f.yday, nil
}
func (f *fakeRepo) ListHubs(context.Context) ([]Hub, error) {
	return []Hub{{ID: "h", Name: "Lahore"}}, nil
}

func (f *fakeRepo) DailyReport(_ context.Context, from, to time.Time) (DailyReport, error) {
	f.from = append(f.from, from)
	f.to = to
	return DailyReport{Totals: DailyTotals{Delivered: 2}}, nil
}

func TestDailyDates(t *testing.T) {
	f := &fakeRepo{}
	s := NewReportService(f)
	s.now = func() time.Time { return time.Date(2026, 12, 1, 20, 30, 0, 0, time.UTC) } // Dec 2 01:30 PKT
	rep, err := s.Daily(context.Background(), "")
	if err != nil || rep.Date != "2026-12-02" {
		t.Fatalf("default day = %q err %v", rep.Date, err)
	}
	if len(rep.ByHour) != 24 || rep.PerRider == nil || rep.FailureReasons == nil || rep.ByArea == nil {
		t.Fatalf("slices not normalised: %+v", rep)
	}
	if want := time.Date(2026, 12, 1, 19, 0, 0, 0, time.UTC); !f.from[0].Equal(want) || !f.to.Equal(want.Add(24*time.Hour)) {
		t.Fatalf("window %v - %v", f.from[0], f.to)
	}
	if rep, err = s.Daily(context.Background(), "2026-11-30"); err != nil || rep.Date != "2026-11-30" {
		t.Fatalf("past day %v %v", rep.Date, err)
	}
	if _, err = s.Daily(context.Background(), "2026-12-03"); err != ErrFutureDate {
		t.Fatalf("future err = %v", err)
	}
	for _, bad := range []string{"12/02/2026", "2026-13-01", "abc", "2026-12-2x"} {
		if _, err = s.Daily(context.Background(), bad); err != ErrInvalidDate {
			t.Fatalf("%q err = %v", bad, err)
		}
	}
}

func TestKPIs(t *testing.T) {
	f := &fakeRepo{
		today: map[string]int{"booked": 2, "at_hub": 1, "assigned": 1, "rescheduled": 1,
			"picked_up": 1, "in_transit": 2, "out_for_delivery": 1, "delivered": 4,
			"failed": 1, "returned_to_sender": 1, "cancelled": 1},
		yday: map[string]int{"booked": 1, "delivered": 6, "failed": 1},
	}
	s := NewReportService(f)
	s.now = func() time.Time { return time.Date(2026, 12, 1, 20, 30, 0, 0, time.UTC) } // 01:30 PKT Dec 2
	k, err := s.KPIs(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if k.Total != 16 || k.Pending != 5 || k.InTransit != 4 || k.Delivered != 4 || k.Failed != 2 {
		t.Fatalf("kpis = %+v", k)
	}
	if k.Delta.Total != 8 || k.Delta.Pending != 4 || k.Delta.InTransit != 4 || k.Delta.Delivered != -2 || k.Delta.Failed != 1 {
		t.Fatalf("delta = %+v", k.Delta)
	}
	want := time.Date(2026, 12, 1, 19, 0, 0, 0, time.UTC) // Dec 2 00:00 PKT
	if !f.from[0].Equal(want) || !f.from[1].Equal(want.Add(-24*time.Hour)) {
		t.Fatalf("windows = %v", f.from)
	}
}

func TestHubs(t *testing.T) {
	h, err := NewReportService(&fakeRepo{}).Hubs(context.Background())
	if err != nil || len(h) != 1 {
		t.Fatalf("%v %v", h, err)
	}
}
