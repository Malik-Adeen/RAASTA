package rider

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strings"
	"time"

	"raasta/internal/events"
	"raasta/internal/geo"
)

// Publisher is the slice of events.Bus that RiderService needs.
type Publisher interface{ Publish(events.Event) }

// RiderService records locations and manages rider accounts.
type RiderService struct {
	repo Repository
	bus  Publisher
	now  func() time.Time
}

func NewRiderService(repo Repository, bus Publisher) *RiderService {
	return &RiderService{repo: repo, bus: bus, now: time.Now}
}

// UpdateLocation validates and saves a ping, then publishes rider.location.
// orderID may be empty (rider not on a task). Nothing is published if the
// save fails.
func (s *RiderService) UpdateLocation(ctx context.Context, riderID string, lat, lng float64, orderID string) error {
	if math.IsNaN(lat) || math.IsNaN(lng) || lat < -90 || lat > 90 || lng < -180 || lng > 180 {
		return fmt.Errorf("%w: coordinates out of range", ErrValidation)
	}
	if lat == 0 && lng == 0 {
		return fmt.Errorf("%w: coordinates 0,0 are not a real position", ErrValidation)
	}
	at := s.now()
	var oid *string
	if orderID != "" {
		oid = &orderID
	}
	if err := s.repo.SaveLocation(ctx, riderID, oid, lat, lng, at); err != nil {
		return err
	}
	s.bus.Publish(events.Event{
		Type:    events.RiderLocation,
		OrderID: orderID,
		Payload: events.LocationPayload{RiderID: riderID, OrderID: orderID, Lat: lat, Lng: lng},
		TS:      at,
	})
	return nil
}

// Create validates n and creates the rider. n.PasswordHash is already hashed
// by the caller.
func (s *RiderService) Create(ctx context.Context, n NewRider) (Rider, error) {
	n.Name = strings.TrimSpace(n.Name)
	n.Email = strings.TrimSpace(n.Email)
	switch {
	case n.Name == "":
		return Rider{}, fmt.Errorf("%w: name is required", ErrValidation)
	case n.Email == "":
		return Rider{}, fmt.Errorf("%w: email is required", ErrValidation)
	case n.PasswordHash == "":
		return Rider{}, fmt.Errorf("%w: password is required", ErrValidation)
	case n.Vehicle != "bike" && n.Vehicle != "van":
		return Rider{}, fmt.Errorf("%w: vehicle must be bike or van", ErrValidation)
	}
	// A rider created with no zone and no areas covers nothing until an admin
	// assigns areas; anything given must be valid.
	if len(n.Areas) > 0 || strings.TrimSpace(n.Zone) != "" {
		areas, err := normaliseAreas(n.Areas, n.Zone)
		if err != nil {
			return Rider{}, err
		}
		n.Areas = areas
	}
	return s.repo.Create(ctx, n)
}

// normaliseAreas resolves names to gazetteer spelling, drops duplicates and
// adds the home area back when it is missing (policy: add, never reject).
// An empty input means "just the home area". With no areas and no home it is
// an error: a rider must cover something.
func normaliseAreas(in []string, home string) ([]string, error) {
	seen := map[string]bool{}
	out := make([]string, 0, len(in)+1)
	add := func(a string) {
		if !seen[a] {
			seen[a] = true
			out = append(out, a)
		}
	}
	for _, a := range in {
		c, ok := geo.CanonicalArea(a)
		if !ok {
			return nil, fmt.Errorf("%w: unknown area %q", ErrInvalidAreas, a)
		}
		add(c)
	}
	if h := strings.TrimSpace(home); h != "" {
		if c, ok := geo.CanonicalArea(h); ok {
			add(c)
		} else {
			add(h) // legacy free-text zone: keep it so the invariant holds
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("%w: at least one area is required", ErrInvalidAreas)
	}
	sort.Strings(out)
	return out, nil
}

// SetAreas replaces the rider's covered areas. Names must be gazetteer areas
// and the list must not be empty (ErrInvalidAreas). The rider's home area
// (zone) is always kept: if it is missing from the list it is added back.
// Publishes rider.areas_changed with the final set.
func (s *RiderService) SetAreas(ctx context.Context, riderID string, areas []string) (Rider, error) {
	if len(areas) == 0 {
		return Rider{}, fmt.Errorf("%w: at least one area is required", ErrInvalidAreas)
	}
	r, err := s.repo.Get(ctx, riderID)
	if err != nil {
		return Rider{}, err
	}
	final, err := normaliseAreas(areas, r.Zone)
	if err != nil {
		return Rider{}, err
	}
	if err := s.repo.SetRiderAreas(ctx, riderID, final); err != nil {
		return Rider{}, err
	}
	s.bus.Publish(events.Event{
		Type: events.RiderAreasChanged, TS: s.now(),
		Payload: events.RiderAreasPayload{RiderID: riderID, Areas: final},
	})
	return s.repo.Get(ctx, riderID)
}

// Live returns every active rider with position, status and tasks. Two
// queries in total (riders, tasks), no per-rider lookups. Status: offline when
// there is no ping in the last 10 minutes, else busy with in-progress orders,
// else free.
func (s *RiderService) Live(ctx context.Context) ([]LiveRider, error) {
	riders, err := s.repo.ListAvailable(ctx)
	if err != nil {
		return nil, err
	}
	tasks, err := s.repo.ActiveTasks(ctx)
	if err != nil {
		return nil, err
	}
	byRider := map[string][]RiderTask{}
	for _, t := range tasks {
		byRider[t.RiderID] = append(byRider[t.RiderID], t)
	}
	now := s.now()
	out := make([]LiveRider, 0, len(riders))
	for _, r := range riders {
		l := LiveRider{
			ID: r.ID, Name: r.Name, Vehicle: r.Vehicle, Zone: r.Zone, Areas: r.Areas,
			HasPhoto: r.HasPhoto, LastLat: r.LastLat, LastLng: r.LastLng, LastSeenAt: r.LastSeenAt,
			AssignedTasks: []RiderTask{},
		}
		if l.Areas == nil {
			l.Areas = []string{}
		}
		for _, t := range byRider[r.ID] {
			if t.Status == "assigned" {
				l.AssignedTasks = append(l.AssignedTasks, t)
			} else if l.CurrentTask == nil {
				t := t
				l.CurrentTask = &t
			}
		}
		switch {
		case r.LastSeenAt == nil || now.Sub(*r.LastSeenAt) > OfflineAfter:
			l.Status = LiveOffline
		case len(byRider[r.ID]) > 0:
			l.Status = LiveBusy
		default:
			l.Status = LiveFree
		}
		out = append(out, l)
	}
	return out, nil
}

// Areas returns every gazetteer area with the active riders covering it and
// its order counts, in gazetteer order.
func (s *RiderService) Areas(ctx context.Context) ([]AreaCoverage, error) {
	usage, err := s.repo.AreaUsage(ctx)
	if err != nil {
		return nil, err
	}
	all := geo.Areas()
	out := make([]AreaCoverage, 0, len(all))
	for _, a := range all {
		u := usage[a.Name]
		riders := u.Riders
		if riders == nil {
			riders = []AreaRider{}
		}
		out = append(out, AreaCoverage{
			Name: a.Name, Center: a.Center, Riders: riders,
			WaitingOrders: u.WaitingOrders, ActiveOrders: u.ActiveOrders,
		})
	}
	return out, nil
}

// pkt is Asia/Karachi (UTC+5, no DST). A fixed zone avoids depending on the
// host's tzdata, which Windows builds often lack.
var pkt = time.FixedZone("PKT", 5*3600)

// Me returns the rider's own profile with today's stats (Asia/Karachi day).
func (s *RiderService) Me(ctx context.Context, id string) (Profile, error) {
	r, err := s.repo.Get(ctx, id)
	if err != nil {
		return Profile{}, err
	}
	n := s.now().In(pkt)
	from := time.Date(n.Year(), n.Month(), n.Day(), 0, 0, 0, 0, pkt)
	st, err := s.repo.DayStats(ctx, id, from, from.AddDate(0, 0, 1))
	if err != nil {
		return Profile{}, err
	}
	if r.Areas == nil {
		r.Areas = []string{}
	}
	return Profile{Rider: r, Today: st}, nil
}

func (s *RiderService) List(ctx context.Context) ([]Rider, error) { return s.repo.List(ctx) }

func (s *RiderService) Get(ctx context.Context, id string) (Rider, error) {
	return s.repo.Get(ctx, id)
}

func (s *RiderService) SetActive(ctx context.Context, id string, active bool) error {
	return s.repo.SetActive(ctx, id, active)
}

func photoTypeOK(ct string) bool {
	switch ct {
	case "image/jpeg", "image/png", "image/webp":
		return true
	}
	return false
}

// SetPhoto stores (or replaces) the rider's verification photo and publishes
// rider.photo_updated (no image bytes in the event).
func (s *RiderService) SetPhoto(ctx context.Context, riderID, contentType string, data []byte) error {
	if !photoTypeOK(contentType) {
		return ErrPhotoType
	}
	if len(data) == 0 {
		return fmt.Errorf("%w: empty photo", ErrValidation)
	}
	if len(data) > MaxPhotoBytes {
		return ErrPhotoTooLarge
	}
	if err := s.repo.SetRiderPhoto(ctx, riderID, contentType, data); err != nil {
		return err
	}
	s.bus.Publish(events.Event{
		Type: events.RiderPhotoUpdated, TS: s.now(),
		Payload: events.RiderPhotoPayload{RiderID: riderID},
	})
	return nil
}

// Photo returns the rider's photo bytes and content type; ErrNotFound if none.
func (s *RiderService) Photo(ctx context.Context, riderID string) ([]byte, string, error) {
	return s.repo.RiderPhoto(ctx, riderID)
}
