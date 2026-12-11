package geo

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type osrmResponse struct {
	Code   string `json:"code"`
	Routes []struct {
		Distance float64 `json:"distance"` // metres
		Duration float64 `json:"duration"` // seconds
		Geometry struct {
			Coordinates [][]float64 `json:"coordinates"` // [lng, lat]
		} `json:"geometry"`
	} `json:"routes"`
}

// osrmClient is the Adaptee: speaks the OSRM HTTP API.
type osrmClient struct {
	baseURL string
	hc      *http.Client
}

// GetRoute calls /route/v1/driving/{coords}; coords is "lng,lat;lng,lat".
func (c *osrmClient) GetRoute(ctx context.Context, coords string) (osrmResponse, error) {
	var out osrmResponse
	url := fmt.Sprintf("%s/route/v1/driving/%s?overview=full&geometries=geojson", c.baseURL, coords)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return out, err
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		return out, err
	}
	defer resp.Body.Close()
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return out, fmt.Errorf("decode osrm response (http %d): %w", resp.StatusCode, err)
	}
	if resp.StatusCode != http.StatusOK {
		return out, fmt.Errorf("osrm http %d (code %q)", resp.StatusCode, out.Code)
	}
	return out, nil
}

// OSRMAdapter adapts osrmClient to Provider.
type OSRMAdapter struct {
	client *osrmClient
	router gridRouter
}

var _ Provider = (*OSRMAdapter)(nil)

// NewOSRMAdapter uses hc, or a client with a 5s timeout when hc is nil.
func NewOSRMAdapter(baseURL string, hc *http.Client) *OSRMAdapter {
	if hc == nil {
		hc = &http.Client{Timeout: 5 * time.Second}
	}
	return &OSRMAdapter{client: &osrmClient{baseURL: strings.TrimRight(baseURL, "/"), hc: hc}}
}

func (o *OSRMAdapter) Geocode(_ context.Context, address string) (Point, error) {
	return geocodeGazetteer(address)
}

func (o *OSRMAdapter) Route(ctx context.Context, from, to Point) (Route, error) {
	coords := fmt.Sprintf("%f,%f;%f,%f", from.Lng, from.Lat, to.Lng, to.Lat)
	resp, err := o.client.GetRoute(ctx, coords)
	if err != nil {
		return Route{}, fmt.Errorf("osrm route: %w", err)
	}
	if resp.Code != "Ok" || len(resp.Routes) == 0 {
		return Route{}, fmt.Errorf("osrm route: code %q, %d routes", resp.Code, len(resp.Routes))
	}
	r := resp.Routes[0]
	pts := make([]Point, 0, len(r.Geometry.Coordinates))
	for _, c := range r.Geometry.Coordinates {
		if len(c) < 2 {
			continue
		}
		pts = append(pts, Point{Lat: c[1], Lng: c[0]})
	}
	return Route{Points: pts, DistanceKm: r.Distance / 1000, DurationMin: r.Duration / 60}, nil
}

func (o *OSRMAdapter) Distance(from, to Point) float64 {
	return o.router.Haversine(from, to) * RoadFactor
}
