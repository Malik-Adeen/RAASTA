package assignment

import (
	"raasta/internal/geo"
	"raasta/internal/order"
	"raasta/internal/rider"
)

// NearestStrategy picks the rider closest to the pickup point.
type NearestStrategy struct {
	geo geo.Provider
}

func NewNearestStrategy(g geo.Provider) *NearestStrategy { return &NearestStrategy{geo: g} }

func (s *NearestStrategy) Name() string { return "nearest" }

// Pick ignores riders without a known position. Ties go to the lower load,
// then the lower ID.
func (s *NearestStrategy) Pick(o *order.Order, riders []rider.Rider) (*rider.Rider, error) {
	pickup := geo.Point{Lat: o.Pickup.Lat, Lng: o.Pickup.Lng}
	var best *rider.Rider
	var bestD float64
	for _, r := range eligible(riders) {
		if !r.HasPosition() {
			continue
		}
		d := s.geo.Distance(geo.Point{Lat: *r.LastLat, Lng: *r.LastLng}, pickup)
		c := r
		switch {
		case best == nil, d < bestD,
			d == bestD && c.Load < best.Load,
			d == bestD && c.Load == best.Load && c.ID < best.ID:
			best, bestD = &c, d
		}
	}
	if best == nil {
		return nil, ErrNoRider
	}
	return best, nil
}
