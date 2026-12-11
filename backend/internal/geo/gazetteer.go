package geo

import (
	"sort"
	"strings"
)

// Area is a named locality with a centre point.
type Area struct {
	Name   string `json:"name"`
	Center Point  `json:"center"`
}

// zoneRadiusKm is how close a point must be to an area centre to belong to it.
const zoneRadiusKm = 5.0

var areas = []Area{
	{"Saddar", Point{33.5973, 73.0479}},
	{"F-6", Point{33.7294, 73.0745}},
	{"F-7", Point{33.7215, 73.0560}},
	{"F-8", Point{33.7090, 73.0360}},
	{"F-10", Point{33.6970, 73.0120}},
	{"G-9", Point{33.6925, 73.0350}},
	{"G-10", Point{33.6830, 73.0120}},
	{"G-11", Point{33.6680, 72.9930}},
	{"Blue Area", Point{33.7100, 73.0600}},
	{"I-8", Point{33.6680, 73.0750}},
	{"I-10", Point{33.6480, 73.0300}},
	{"E-11", Point{33.7010, 72.9760}},
	{"Bahria Town", Point{33.5200, 73.1200}},
	{"DHA II", Point{33.5330, 73.1530}},
	{"Satellite Town", Point{33.6380, 73.0690}},
	{"PWD", Point{33.5700, 73.1400}},
}

// Areas returns a copy of the gazetteer (for seeding and UI).
func Areas() []Area {
	out := make([]Area, len(areas))
	copy(out, areas)
	return out
}

// IsArea reports whether name is exactly a gazetteer area name.
func IsArea(name string) bool {
	for _, a := range areas {
		if a.Name == name {
			return true
		}
	}
	return false
}

// CanonicalArea resolves a case-insensitive, trimmed name to the gazetteer
// spelling ("f-7 " -> "F-7"). ok is false for unknown names.
func CanonicalArea(name string) (string, bool) {
	name = strings.TrimSpace(name)
	for _, a := range areas {
		if strings.EqualFold(a.Name, name) {
			return a.Name, true
		}
	}
	return "", false
}

// NearestAreas returns the n gazetteer areas closest to the named one
// (excluding itself), nearest first. Ties break by name so the result is
// deterministic. Unknown name -> nil.
func NearestAreas(name string, n int) []string {
	var from *Area
	for i := range areas {
		if areas[i].Name == name {
			from = &areas[i]
			break
		}
	}
	if from == nil || n <= 0 {
		return nil
	}
	var r gridRouter
	type cand struct {
		name string
		km   float64
	}
	cands := make([]cand, 0, len(areas)-1)
	for _, a := range areas {
		if a.Name != name {
			cands = append(cands, cand{a.Name, r.Haversine(from.Center, a.Center)})
		}
	}
	sort.Slice(cands, func(i, j int) bool {
		if cands[i].km != cands[j].km {
			return cands[i].km < cands[j].km
		}
		return cands[i].name < cands[j].name
	})
	if n > len(cands) {
		n = len(cands)
	}
	out := make([]string, n)
	for i := range out {
		out[i] = cands[i].name
	}
	return out
}

// geocodeGazetteer: case-insensitive substring match; longest name wins.
func geocodeGazetteer(address string) (Point, error) {
	addr := strings.ToLower(address)
	best := -1
	for i, a := range areas {
		if strings.Contains(addr, strings.ToLower(a.Name)) &&
			(best < 0 || len(a.Name) > len(areas[best].Name)) {
			best = i
		}
	}
	if best < 0 {
		return Point{}, ErrNotFound
	}
	return areas[best].Center, nil
}

// ZoneOf returns the name of the nearest area within 5 km, else "".
func ZoneOf(p Point) string {
	var r gridRouter
	name, bestKm := "", zoneRadiusKm
	for _, a := range areas {
		if d := r.Haversine(p, a.Center); d <= bestKm {
			name, bestKm = a.Name, d
		}
	}
	return name
}
