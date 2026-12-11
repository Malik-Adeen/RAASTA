package assignment

import (
	"strings"

	"raasta/internal/order"
	"raasta/internal/rider"
)

// ZoneStrategy picks the least loaded active rider whose covered areas
// (rider.Areas, home zone included) contain the order's zone.
type ZoneStrategy struct{}

func NewZoneStrategy() *ZoneStrategy { return &ZoneStrategy{} }

func (s *ZoneStrategy) Name() string { return "zone" }

func (s *ZoneStrategy) Pick(o *order.Order, riders []rider.Rider) (*rider.Rider, error) {
	zone := strings.TrimSpace(o.Zone)
	if zone == "" {
		return nil, ErrNoRider
	}
	var match []rider.Rider
	for _, r := range eligible(riders) {
		if covers(r, zone) {
			match = append(match, r)
		}
	}
	return leastLoaded(match)
}

// covers reports whether the rider's areas, or their home zone, include zone.
func covers(r rider.Rider, zone string) bool {
	if strings.EqualFold(strings.TrimSpace(r.Zone), zone) {
		return true
	}
	for _, a := range r.Areas {
		if strings.EqualFold(strings.TrimSpace(a), zone) {
			return true
		}
	}
	return false
}
