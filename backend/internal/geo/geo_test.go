package geo

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

var (
	saddar   = Point{33.5973, 73.0479}
	blueArea = Point{33.7100, 73.0600}
)

func TestHaversineSanity(t *testing.T) {
	d := gridRouter{}.Haversine(saddar, blueArea)
	if d < 11 || d > 14 {
		t.Fatalf("haversine = %.2f km, want 11..14", d)
	}
}

func TestStraightLine(t *testing.T) {
	pts := gridRouter{}.StraightLine(saddar, blueArea, 24)
	if len(pts) != 24 || pts[0] != saddar || pts[23] != blueArea {
		t.Fatalf("bad line: len=%d first=%v last=%v", len(pts), pts[0], pts[len(pts)-1])
	}
}

func TestSimpleAdapter(t *testing.T) {
	a := NewSimpleGridAdapter()
	rt, err := a.Route(context.Background(), saddar, blueArea)
	if err != nil || len(rt.Points) != 24 {
		t.Fatalf("route: %v %d", err, len(rt.Points))
	}
	want := gridRouter{}.Haversine(saddar, blueArea) * RoadFactor
	if rt.DistanceKm != want || a.Distance(saddar, blueArea) != want {
		t.Fatalf("distance mismatch")
	}
	if got, w := rt.DurationMin, want/25*60; got != w {
		t.Fatalf("duration %v want %v", got, w)
	}
}

func TestGeocode(t *testing.T) {
	a := NewSimpleGridAdapter()
	ctx := context.Background()
	tests := []struct {
		addr string
		want string
		err  error
	}{
		{"House 12, Street 4, F-7/2", "F-7", nil},
		{"shop 3, f-10 markaz", "F-10", nil}, // longest match beats F-1x ambiguity
		{"Plot 5, blue area", "Blue Area", nil},
		{"Lahore Gulberg", "", ErrNotFound},
	}
	for _, tc := range tests {
		p, err := a.Geocode(ctx, tc.addr)
		if !errors.Is(err, tc.err) {
			t.Fatalf("%q: err %v want %v", tc.addr, err, tc.err)
		}
		if tc.err == nil && ZoneOf(p) != tc.want {
			t.Fatalf("%q: zone %q want %q", tc.addr, ZoneOf(p), tc.want)
		}
	}
}

func TestZoneOf(t *testing.T) {
	if z := ZoneOf(Point{33.7216, 73.0561}); z != "F-7" {
		t.Fatalf("zone %q", z)
	}
	if z := ZoneOf(Point{31.5, 74.3}); z != "" {
		t.Fatalf("far point zone %q", z)
	}
	if len(Areas()) != 16 {
		t.Fatalf("areas = %d", len(Areas()))
	}
}

func TestOSRMAdapter(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/route/v1/driving/73.047900,33.597300;73.060000,33.710000" {
			t.Errorf("path %s", r.URL.Path)
		}
		w.Write([]byte(`{"code":"Ok","routes":[{"distance":15000,"duration":1200,
			"geometry":{"coordinates":[[73.0479,33.5973],[73.06,33.71]]}}]}`))
	}))
	defer srv.Close()
	a := NewOSRMAdapter(srv.URL, srv.Client())
	rt, err := a.Route(context.Background(), saddar, blueArea)
	if err != nil {
		t.Fatal(err)
	}
	if rt.DistanceKm != 15 || rt.DurationMin != 20 || len(rt.Points) != 2 ||
		rt.Points[0] != (Point{33.5973, 73.0479}) {
		t.Fatalf("bad route %+v", rt)
	}
	if a.Distance(saddar, blueArea) <= 0 {
		t.Fatal("distance")
	}
}

func TestOSRMErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"code":"NoRoute","routes":[]}`))
	}))
	defer srv.Close()
	if _, err := NewOSRMAdapter(srv.URL, nil).Route(context.Background(), saddar, blueArea); err == nil {
		t.Fatal("want error for NoRoute")
	}
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "boom", 500)
	}))
	defer bad.Close()
	if _, err := NewOSRMAdapter(bad.URL, nil).Route(context.Background(), saddar, blueArea); err == nil {
		t.Fatal("want error for 500")
	}
}

func TestNew(t *testing.T) {
	if p, err := New("", ""); err != nil || p == nil {
		t.Fatal("default")
	}
	if p, err := New("osrm", "http://x"); err != nil {
		t.Fatal(err)
	} else if _, ok := p.(*OSRMAdapter); !ok {
		t.Fatalf("type %T", p)
	}
	if _, err := New("osrm", ""); err == nil {
		t.Fatal("osrm needs url")
	}
	if _, err := New("google", ""); err == nil {
		t.Fatal("unknown kind")
	}
}

func TestAreaHelpers(t *testing.T) {
	if !IsArea("F-7") || IsArea("f-7") || IsArea("Nowhere") {
		t.Fatal("IsArea must be exact")
	}
	if c, ok := CanonicalArea("  blue area "); !ok || c != "Blue Area" {
		t.Fatalf("CanonicalArea = %q %v", c, ok)
	}
	if _, ok := CanonicalArea("Karachi"); ok {
		t.Fatal("unknown area accepted")
	}
	n := NearestAreas("F-7", 2)
	if len(n) != 2 || n[0] == "F-7" || n[1] == "F-7" {
		t.Fatalf("NearestAreas = %v", n)
	}
	if again := NearestAreas("F-7", 2); again[0] != n[0] || again[1] != n[1] {
		t.Fatal("NearestAreas not deterministic")
	}
	if NearestAreas("Nowhere", 2) != nil || NearestAreas("F-7", 0) != nil {
		t.Fatal("want nil for unknown area or n=0")
	}
	if len(NearestAreas("F-7", 99)) != len(Areas())-1 {
		t.Fatal("n larger than the gazetteer must be capped")
	}
}
