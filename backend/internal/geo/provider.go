// Package geo is the Adapter pattern. Provider is the Target interface the
// rest of the app uses; SimpleGridAdapter and OSRMAdapter adapt two very
// different sources (a local straight-line/haversine router and the OSRM HTTP
// API) to it. No Google Directions/Routes API is used (Maps Demo Key only).
package geo

import (
	"context"
	"errors"
)

// ErrNotFound is returned by Geocode when an address cannot be resolved.
var ErrNotFound = errors.New("location not found")

// Point is a WGS84 coordinate.
type Point struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

// Route is road geometry between two points.
type Route struct {
	Points      []Point `json:"points"`
	DistanceKm  float64 `json:"distanceKm"`
	DurationMin float64 `json:"durationMin"`
}

// Provider is the Adapter Target.
type Provider interface {
	// Geocode resolves a free-text address to a point.
	Geocode(ctx context.Context, address string) (Point, error)
	// Route returns road geometry from -> to.
	Route(ctx context.Context, from, to Point) (Route, error)
	// Distance is a fast, offline road-distance estimate in km.
	Distance(from, to Point) float64
}
