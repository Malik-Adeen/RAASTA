package geo

import (
	"context"
	"math"
)

// RoadFactor: city roads are ~30% longer than the straight line.
const RoadFactor = 1.3

// avgSpeedKmh is the assumed average urban speed for duration estimates.
const avgSpeedKmh = 25.0

const routePoints = 24

// gridRouter is the Adaptee: a local router with its own API (not Provider).
type gridRouter struct{}

// StraightLine returns n evenly spaced points from a to b, both ends included.
func (gridRouter) StraightLine(a, b Point, n int) []Point {
	if n < 2 {
		n = 2
	}
	pts := make([]Point, n)
	for i := 0; i < n; i++ {
		t := float64(i) / float64(n-1)
		pts[i] = Point{Lat: a.Lat + (b.Lat-a.Lat)*t, Lng: a.Lng + (b.Lng-a.Lng)*t}
	}
	return pts
}

// Haversine returns the great-circle distance in km.
func (gridRouter) Haversine(a, b Point) float64 {
	const earthKm = 6371.0
	rad := math.Pi / 180
	dLat := (b.Lat - a.Lat) * rad
	dLng := (b.Lng - a.Lng) * rad
	h := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(a.Lat*rad)*math.Cos(b.Lat*rad)*math.Sin(dLng/2)*math.Sin(dLng/2)
	return 2 * earthKm * math.Asin(math.Sqrt(h))
}

// SimpleGridAdapter adapts gridRouter to Provider (offline, no network).
type SimpleGridAdapter struct {
	router *gridRouter
}

var _ Provider = (*SimpleGridAdapter)(nil)

func NewSimpleGridAdapter() *SimpleGridAdapter {
	return &SimpleGridAdapter{router: &gridRouter{}}
}

func (s *SimpleGridAdapter) Geocode(_ context.Context, address string) (Point, error) {
	return geocodeGazetteer(address)
}

func (s *SimpleGridAdapter) Route(_ context.Context, from, to Point) (Route, error) {
	km := s.Distance(from, to)
	return Route{
		Points:      s.router.StraightLine(from, to, routePoints),
		DistanceKm:  km,
		DurationMin: km / avgSpeedKmh * 60,
	}, nil
}

func (s *SimpleGridAdapter) Distance(from, to Point) float64 {
	return s.router.Haversine(from, to) * RoadFactor
}
