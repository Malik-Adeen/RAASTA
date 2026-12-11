package admin

import (
	"context"
	"errors"
	"time"
)

// Errors returned by ReportService.Daily for a bad date query.
var (
	ErrInvalidDate = errors.New("date must be YYYY-MM-DD")
	ErrFutureDate  = errors.New("date is in the future")
)

// DailyTotals are the counts for one Asia/Karachi day. Status counts are
// distinct orders that reached that status on the day (event time, not
// orders.updated_at). OnTimeRate is deliberately absent: an order has no
// promised time (eta_at is a live estimate that moves), so there is nothing
// to compare the delivery against.
type DailyTotals struct {
	Booked             int      `json:"booked"`
	Delivered          int      `json:"delivered"`
	Failed             int      `json:"failed"`
	Cancelled          int      `json:"cancelled"`
	Returned           int      `json:"returned"`
	CodCollectedPKR    int      `json:"codCollectedPkr"`
	AvgDeliveryMinutes *float64 `json:"avgDeliveryMinutes"` // picked_up -> delivered; null when no delivery
}

// RiderDay is one rider's row of the daily report.
type RiderDay struct {
	RiderID            string   `json:"riderId"`
	Name               string   `json:"name"`
	HasPhoto           bool     `json:"hasPhoto"`
	Delivered          int      `json:"delivered"`
	Failed             int      `json:"failed"`
	CodCollectedPKR    int      `json:"codCollectedPkr"`
	AvgDeliveryMinutes *float64 `json:"avgDeliveryMinutes"`
	ActiveNow          int      `json:"activeNow"`
}

// FailureReason counts failed deliveries sharing a reason.
type FailureReason struct {
	Reason string `json:"reason"`
	Count  int    `json:"count"`
}

// AreaDay is delivered/failed counts for one drop area.
type AreaDay struct {
	Area      string `json:"area"`
	Delivered int    `json:"delivered"`
	Failed    int    `json:"failed"`
}

// DailyReport is the response of GET /reports/daily.
type DailyReport struct {
	Date           string          `json:"date"` // YYYY-MM-DD, Asia/Karachi
	Totals         DailyTotals     `json:"totals"`
	PerRider       []RiderDay      `json:"perRider"`
	FailureReasons []FailureReason `json:"failureReasons"`
	ByHour         []int           `json:"byHour"` // 24 delivery counts, hour 0..23 local
	ByArea         []AreaDay       `json:"byArea"`
}

// Daily builds the report for date (YYYY-MM-DD, Asia/Karachi); empty means
// today. Future dates are rejected.
func (s *ReportService) Daily(ctx context.Context, date string) (DailyReport, error) {
	loc := location()
	n := s.now().In(loc)
	today := time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, loc)
	day := today
	if date != "" {
		d, err := time.ParseInLocation("2006-01-02", date, loc)
		if err != nil {
			return DailyReport{}, ErrInvalidDate
		}
		if d.After(today) {
			return DailyReport{}, ErrFutureDate
		}
		day = d
	}
	rep, err := s.repo.DailyReport(ctx, day, day.AddDate(0, 0, 1))
	if err != nil {
		return DailyReport{}, err
	}
	rep.Date = day.Format("2006-01-02")
	if rep.PerRider == nil {
		rep.PerRider = []RiderDay{}
	}
	if rep.FailureReasons == nil {
		rep.FailureReasons = []FailureReason{}
	}
	if rep.ByArea == nil {
		rep.ByArea = []AreaDay{}
	}
	if len(rep.ByHour) != 24 {
		h := make([]int, 24)
		copy(h, rep.ByHour)
		rep.ByHour = h
	}
	return rep, nil
}
