// Package admin holds dashboard reporting: KPI counts, the daily report and hub listing.
package admin

import (
	"context"
	"time"
	_ "time/tzdata" // zone data for Asia/Karachi even on bare images
)

// Counts is a set of KPI values.
type Counts struct {
	Total     int `json:"total"`
	Pending   int `json:"pending"`
	InTransit int `json:"inTransit"`
	Delivered int `json:"delivered"`
	Failed    int `json:"failed"`
}

// KPIs are today's counts plus the change versus yesterday.
type KPIs struct {
	Total     int `json:"total"`
	Pending   int `json:"pending"`
	InTransit int `json:"inTransit"`
	Delivered int `json:"delivered"`
	Failed    int `json:"failed"`
	Delta     struct {
		Total     int `json:"total"`
		Pending   int `json:"pending"`
		InTransit int `json:"inTransit"`
		Delivered int `json:"delivered"`
		Failed    int `json:"failed"`
	} `json:"delta"`
}

// Hub is a dispatch hub.
type Hub struct {
	ID   string  `json:"id"`
	Name string  `json:"name"`
	Lat  float64 `json:"lat"`
	Lng  float64 `json:"lng"`
}

// Repository counts orders created in [from, to) grouped by status.
type Repository interface {
	CountByStatusBetween(ctx context.Context, from, to time.Time) (map[string]int, error)
	ListHubs(ctx context.Context) ([]Hub, error)
	// DailyReport aggregates events and orders in [from, to) (one local day).
	DailyReport(ctx context.Context, from, to time.Time) (DailyReport, error)
}

type ReportService struct {
	repo Repository
	now  func() time.Time
}

func NewReportService(repo Repository) *ReportService {
	return &ReportService{repo: repo, now: time.Now}
}

func location() *time.Location {
	if l, err := time.LoadLocation("Asia/Karachi"); err == nil {
		return l
	}
	return time.FixedZone("PKT", 5*3600)
}

func group(m map[string]int) Counts {
	var c Counts
	for st, n := range m {
		c.Total += n
		switch st {
		case "booked", "at_hub", "assigned", "rescheduled":
			c.Pending += n
		case "picked_up", "in_transit", "out_for_delivery":
			c.InTransit += n
		case "delivered":
			c.Delivered += n
		case "failed", "returned_to_sender":
			c.Failed += n
		}
	}
	return c
}

// KPIs returns today's counts (since local midnight) and delta vs yesterday.
func (s *ReportService) KPIs(ctx context.Context) (KPIs, error) {
	loc := location()
	n := s.now().In(loc)
	today := time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, loc)
	yesterday := today.AddDate(0, 0, -1)
	tm, err := s.repo.CountByStatusBetween(ctx, today, today.AddDate(0, 0, 1))
	if err != nil {
		return KPIs{}, err
	}
	ym, err := s.repo.CountByStatusBetween(ctx, yesterday, today)
	if err != nil {
		return KPIs{}, err
	}
	t, y := group(tm), group(ym)
	var k KPIs
	k.Total, k.Pending, k.InTransit, k.Delivered, k.Failed = t.Total, t.Pending, t.InTransit, t.Delivered, t.Failed
	k.Delta.Total = t.Total - y.Total
	k.Delta.Pending = t.Pending - y.Pending
	k.Delta.InTransit = t.InTransit - y.InTransit
	k.Delta.Delivered = t.Delivered - y.Delivered
	k.Delta.Failed = t.Failed - y.Failed
	return k, nil
}

func (s *ReportService) Hubs(ctx context.Context) ([]Hub, error) {
	return s.repo.ListHubs(ctx)
}
