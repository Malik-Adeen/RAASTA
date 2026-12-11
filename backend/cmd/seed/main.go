// Command seed fills an empty database with demo data. It goes through the
// real services, so events (and therefore audit rows) are created exactly as
// in normal operation. It refuses to run on a database that already has users;
// pass -reset to wipe all application tables first.
//
// Photos: parcel photos (pickup and delivery) are embedded in the binary from
// photos/pickup and photos/delivery. Rider portraits are read from disk at run
// time (-photos, default cmd/seed/photos/riders, relative to backend/), named
// r-01.jpg .. r-09.jpg; a missing folder or file is skipped with a note.
package main

import (
	"context"
	"embed"
	"errors"
	"flag"
	"fmt"
	"log/slog"
	"math"
	"math/rand"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"strings"
	"syscall"

	"github.com/jackc/pgx/v5/pgxpool"

	"raasta/internal/alerts"
	"raasta/internal/assignment"
	"raasta/internal/audit"
	"raasta/internal/auth"
	"raasta/internal/events"
	"raasta/internal/geo"
	"raasta/internal/order"
	"raasta/internal/pricing"
	"raasta/internal/rider"
	"raasta/internal/store"
)

// Parcel photos are embedded; rider portraits are not (see the package doc),
// so a missing riders folder can never break the build.
//
//go:embed photos/pickup photos/delivery
var parcelPhotos embed.FS

const (
	adminEmail  = "admin@raasta.pk"
	defaultPass = "raasta-demo-123"
	orderCount  = 40
)

func main() {
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, nil)))
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "seed failed:", err)
		os.Exit(1)
	}
}

func run() error {
	reset := flag.Bool("reset", false, "wipe all application tables (keeps schema_migrations) before seeding")
	photosDir := flag.String("photos", filepath.Join("cmd", "seed", "photos", "riders"), "folder with rider portraits r-01.jpg .. r-09.jpg")
	flag.Parse()

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return errors.New("DATABASE_URL is required")
	}
	password := os.Getenv("SEED_PASSWORD")
	if password == "" {
		password = defaultPass
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := store.Open(ctx, dbURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := store.Migrate(ctx, pool); err != nil {
		return err
	}

	var hasUsers bool
	if err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM users)`).Scan(&hasUsers); err != nil {
		return err
	}
	if hasUsers && !*reset {
		return errors.New("database is not empty; run with -reset to wipe it and seed again")
	}
	if *reset {
		n, err := truncateAll(ctx, pool)
		if err != nil {
			return fmt.Errorf("reset: %w", err)
		}
		fmt.Printf("seed: reset, truncated %d tables\n", n)
	}
	pickupPics, err := loadEmbedded("photos/pickup")
	if err != nil {
		return err
	}
	deliveryPics, err := loadEmbedded("photos/delivery")
	if err != nil {
		return err
	}

	// Real services, wired like cmd/api (minus the WebSocket hub and ETA).
	bus := events.NewBus(256)
	defer bus.Close() // drains queued events so every audit row is written
	auditLog := audit.New(store.NewEventsRepo(pool))
	alertSvc := alerts.NewAlertService(store.NewAlertsRepo(pool), bus)
	for _, t := range []events.EventType{
		events.OrderCreated, events.OrderAssigned, events.OrderStatusChanged,
		events.RiderLocation, events.OrderETAChanged, events.AlertRaised,
		events.RiderPhotoUpdated,
	} {
		bus.Subscribe(t, auditLog)
	}
	bus.Subscribe(events.OrderStatusChanged, alertSvc)

	g := geo.NewSimpleGridAdapter()
	ridersRepo := store.NewRidersRepo(pool)
	ordersRepo := store.NewOrdersRepo(pool)
	// The seed never issues tokens; the secret only satisfies the constructor.
	authSvc := auth.NewAuthService(store.NewUsersRepo(pool), []byte(strings.Repeat("s", 32)), 0)
	orderSvc := order.NewOrderService(ordersRepo, pricing.NewPricingService(pricing.DefaultConfig(), g), g, bus, geo.ZoneOf)
	riderSvc := rider.NewRiderService(ridersRepo, bus)
	assignSvc := assignment.NewAssignmentService(ridersRepo, orderSvc,
		assignment.NewNearestStrategy(g), assignment.NewLeastLoadedStrategy(), assignment.NewZoneStrategy())

	s := &seeder{
		ctx: ctx, rng: rand.New(rand.NewSource(42)), orders: orderSvc, assign: assignSvc, repo: ordersRepo,
		pickupPics: pickupPics, deliveryPics: deliveryPics,
	}
	s.areas = geo.Areas()

	// Staff and customers.
	for _, u := range []struct {
		name, email string
		role        auth.Role
	}{
		{"Raasta Admin", adminEmail, auth.RoleAdmin},
		{"Hamza Dispatcher", "dispatch@raasta.pk", auth.RoleDispatcher},
	} {
		if _, err := authSvc.CreateUser(ctx, u.name, u.email, "0300-0000000", password, u.role); err != nil {
			return fmt.Errorf("create %s: %w", u.email, err)
		}
	}
	// One demo customer owns every booked order.
	custNames := []string{"Ayesha Khan"}
	for i, name := range custNames {
		email := demoEmail(name)
		u, err := authSvc.CreateUser(ctx, name, email, fmt.Sprintf("0301-000000%d", i+1), password, auth.RoleCustomer)
		if err != nil {
			return fmt.Errorf("create %s: %w", email, err)
		}
		s.customers = append(s.customers, u.ID)
	}

	// Riders, each with a first position near their zone.
	hash, err := auth.HashPassword(password)
	if err != nil {
		return err
	}
	riderNames := []string{"Imran Qureshi", "Usman Tariq", "Hira Javed", "Faisal Mehmood", "Kamran Akhtar",
		"Ali Haider", "Zainab Raza", "Saad Iqbal", "Hamza Yousaf"} // order matches the portraits r-01..r-09
	// The first five zones are the original ones; the last four are more gazetteer areas.
	zones := []string{"F-7", "G-9", "Blue Area", "I-8", "Saddar", "F-10", "Bahria Town", "I-10", "Satellite Town"}
	vehicles := []string{"bike", "bike", "van", "bike", "van", "bike", "van", "bike", "bike"}
	portraits, portraitNote := 0, ""
	// Each rider covers their home zone plus the 1-2 nearest gazetteer areas
	// (alternating, deterministic). That leaves F-6, E-11 and PWD uncovered on
	// purpose, so the Areas page shows its warning state.
	for i, zone := range zones {
		areas := append([]string{zone}, geo.NearestAreas(zone, 1+i%2)...)
		r, err := riderSvc.Create(ctx, rider.NewRider{
			Name: riderNames[i], Email: demoEmail(riderNames[i]),
			Phone: fmt.Sprintf("0302-00000%02d", i+1), PasswordHash: hash,
			Vehicle: vehicles[i], Zone: zone, Areas: areas,
		})
		if err != nil {
			return fmt.Errorf("create rider %d: %w", i+1, err)
		}
		c := s.areaCenter(zone)
		if err := riderSvc.UpdateLocation(ctx, r.ID, c.Lat+s.offset(), c.Lng+s.offset(), ""); err != nil {
			return fmt.Errorf("rider %d location: %w", i+1, err)
		}
		switch data, name, err := readPortrait(*photosDir, i+1); {
		case err != nil:
			portraitNote = err.Error()
		case data != nil:
			ct := http.DetectContentType(data)
			if err := riderSvc.SetPhoto(ctx, r.ID, ct, data); err != nil {
				fmt.Printf("seed: rider portrait %s skipped: %v\n", name, err)
			} else {
				portraits++
				r.HasPhoto = true
			}
		}
		s.riders = append(s.riders, r)
	}
	if portraits == 0 {
		if portraitNote == "" {
			portraitNote = "no r-01..r-09 images found"
		}
		fmt.Printf("seed: rider portraits skipped (%s in %s)\n", portraitNote, *photosDir)
	}

	// Hubs.
	for _, h := range []struct {
		name     string
		lat, lng float64
	}{
		{"Islamabad Central Hub", 33.7100, 73.0600},
		{"Rawalpindi Saddar Hub", 33.5973, 73.0479},
		{"Bahria Town Hub", 33.5200, 73.1200},
	} {
		var id string
		if err := pool.QueryRow(ctx, `INSERT INTO hubs (name, lat, lng) VALUES ($1,$2,$3) RETURNING id`,
			h.name, h.lat, h.lng).Scan(&id); err != nil {
			return fmt.Errorf("create hub: %w", err)
		}
		s.hubs = append(s.hubs, id)
	}

	// Orders, advanced through the state machine to a deterministic mix.
	counts := map[order.Status]int{}
	for i := 0; i < orderCount; i++ {
		st, err := s.makeOrder(i)
		if err != nil {
			return fmt.Errorf("order %d: %w", i, err)
		}
		counts[st]++
	}

	fmt.Printf("seed: created 2 staff, %d customers, %d riders, %d hubs, %d orders\n",
		len(s.customers), len(s.riders), len(s.hubs), orderCount)
	for _, st := range []order.Status{
		order.StatusBooked, order.StatusAtHub, order.StatusAssigned, order.StatusPickedUp,
		order.StatusInTransit, order.StatusOutForDelivery, order.StatusDelivered, order.StatusFailed,
		order.StatusRescheduled, order.StatusReturnedToSender, order.StatusCancelled,
	} {
		fmt.Printf("  %-20s %d\n", st, counts[st])
	}
	fmt.Printf("photos: %d pickup, %d delivery, %d rider portraits\n", s.pickupN, s.deliveryN, portraits)
	fmt.Println("\nDemo logins (local demo credentials, password from SEED_PASSWORD):")
	fmt.Printf("  admin       %s / %s\n", adminEmail, password)
	fmt.Printf("  dispatcher  dispatch@raasta.pk / %s\n", password)
	fmt.Printf("  customer    %s / %s\n", demoEmail(custNames[0]), password)
	for _, r := range s.riders {
		fmt.Printf("  rider       %s / %s\n", demoEmail(r.Name), password)
	}
	return nil
}

// demoEmail turns "Imran Qureshi" into "imran.qureshi@raasta.pk".
func demoEmail(name string) string {
	return strings.ToLower(strings.Join(strings.Fields(name), ".")) + "@raasta.pk"
}

type seeder struct {
	ctx       context.Context
	rng       *rand.Rand
	orders    *order.OrderService
	assign    *assignment.AssignmentService
	repo      *store.OrdersRepo // photos are saved through the store, not the service
	areas     []geo.Area
	customers []string
	riders    []rider.Rider
	hubs      []string

	pickupPics, deliveryPics [][]byte
	pickupN, deliveryN       int // photos saved so far; also the cycle position
}

// truncateAll empties every application table (everything in schema public
// except schema_migrations) and restarts identities.
func truncateAll(ctx context.Context, pool *pgxpool.Pool) (int, error) {
	rows, err := pool.Query(ctx,
		`SELECT quote_ident(tablename) FROM pg_tables WHERE schemaname = 'public' AND tablename <> 'schema_migrations' ORDER BY tablename`)
	if err != nil {
		return 0, err
	}
	var tables []string
	for rows.Next() {
		var t string
		if err := rows.Scan(&t); err != nil {
			rows.Close()
			return 0, err
		}
		tables = append(tables, t)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	if len(tables) == 0 {
		return 0, nil
	}
	_, err = pool.Exec(ctx, `TRUNCATE `+strings.Join(tables, ", ")+` RESTART IDENTITY CASCADE`)
	return len(tables), err
}

// loadEmbedded returns the files of an embedded folder in name order.
func loadEmbedded(dir string) ([][]byte, error) {
	entries, err := parcelPhotos.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		if !e.IsDir() {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names)
	out := make([][]byte, 0, len(names))
	for _, n := range names {
		b, err := parcelPhotos.ReadFile(dir + "/" + n)
		if err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no embedded photos in %s", dir)
	}
	return out, nil
}

// readPortrait reads r-0N.(jpg|jpeg|png|webp) from dir. It returns nil data
// (and no error) when the folder exists but has no file for N, and an error
// when the folder itself is missing.
func readPortrait(dir string, n int) (data []byte, name string, err error) {
	if _, statErr := os.Stat(dir); statErr != nil {
		return nil, "", errors.New("folder not found")
	}
	for _, ext := range []string{".jpg", ".jpeg", ".png", ".webp"} {
		name = fmt.Sprintf("r-%02d%s", n, ext)
		b, readErr := os.ReadFile(filepath.Join(dir, name))
		if readErr == nil {
			return b, name, nil
		}
	}
	return nil, "", nil
}

// pickedUp reports whether a parcel in status st has been collected by its
// rider. The seed drives failed, rescheduled and returned orders through
// pickup, depart and out_for_delivery first, so they count.
func pickedUp(st order.Status) bool {
	switch st {
	case order.StatusPickedUp, order.StatusInTransit, order.StatusOutForDelivery,
		order.StatusDelivered, order.StatusFailed, order.StatusRescheduled, order.StatusReturnedToSender:
		return true
	}
	return false
}

// addPhotos stores a pickup photo for every collected parcel and a delivery
// photo for delivered ones, cycling through the embedded pictures, taken by
// the assigned rider.
func (s *seeder) addPhotos(orderID string, st order.Status) error {
	if !pickedUp(st) {
		return nil
	}
	o, err := s.orders.Get(s.ctx, orderID)
	if err != nil {
		return err
	}
	riderID := ""
	if o.RiderID != nil {
		riderID = *o.RiderID
	}
	if _, err := s.repo.SavePhoto(s.ctx, o.ID, order.StagePickup, "image/jpeg",
		s.pickupPics[s.pickupN%len(s.pickupPics)], riderID); err != nil {
		return fmt.Errorf("pickup photo: %w", err)
	}
	s.pickupN++
	if st == order.StatusDelivered {
		if _, err := s.repo.SavePhoto(s.ctx, o.ID, order.StageDelivery, "image/jpeg",
			s.deliveryPics[s.deliveryN%len(s.deliveryPics)], riderID); err != nil {
			return fmt.Errorf("delivery photo: %w", err)
		}
		s.deliveryN++
	}
	return nil
}

func (s *seeder) offset() float64 { return (s.rng.Float64() - 0.5) * 0.008 }

func (s *seeder) areaCenter(name string) geo.Point {
	for _, a := range s.areas {
		if a.Name == name {
			return a.Center
		}
	}
	return geo.Point{Lat: 33.69, Lng: 73.05}
}

func (s *seeder) location(a geo.Area) order.Location {
	return order.Location{
		Address: fmt.Sprintf("House %d, Street %d, %s, Islamabad", 1+s.rng.Intn(80), 1+s.rng.Intn(30), a.Name),
		Lat:     round5(a.Center.Lat + s.offset()),
		Lng:     round5(a.Center.Lng + s.offset()),
	}
}

func round5(v float64) float64 { return math.Round(v*1e5) / 1e5 }

var (
	people = []string{"Usman Tariq", "Hina Rauf", "Faisal Iqbal", "Mariam Shah", "Omar Farooq",
		"Zainab Ali", "Kamran Butt", "Nida Hassan", "Talha Mehmood", "Rabia Siddiqui"}
	services = []order.ServiceType{order.ServiceStandard, order.ServiceSameDay, order.ServiceFragile}
	failWhy  = []string{"Recipient not available", "Address could not be found", "Recipient refused parcel"}
)

func (s *seeder) person() order.Contact {
	return order.Contact{Name: people[s.rng.Intn(len(people))], Phone: fmt.Sprintf("03%02d-%07d", 10+s.rng.Intn(40), s.rng.Intn(10_000_000))}
}

// target statuses by order index: every status in the state machine appears.
func target(i int) order.Status {
	switch {
	case i < 6:
		return order.StatusBooked
	case i < 8:
		return order.StatusAtHub
	case i < 12:
		return order.StatusAssigned
	case i < 16:
		return order.StatusPickedUp
	case i < 20:
		return order.StatusInTransit
	case i < 24:
		return order.StatusOutForDelivery
	case i < 32:
		return order.StatusDelivered
	case i < 35:
		return order.StatusFailed
	case i < 37:
		return order.StatusRescheduled
	case i < 38:
		return order.StatusReturnedToSender
	}
	return order.StatusCancelled
}

func (s *seeder) makeOrder(i int) (order.Status, error) {
	a := s.rng.Intn(len(s.areas))
	b := (a + 1 + s.rng.Intn(len(s.areas)-1)) % len(s.areas)
	req := order.BookRequest{
		CustomerID: s.customers[i%len(s.customers)],
		Sender:     s.person(), Recipient: s.person(),
		Pickup: s.location(s.areas[a]), Drop: s.location(s.areas[b]),
		Parcel: order.ParcelSpec{
			WeightKg: math.Round((0.5+s.rng.Float64()*7.5)*10) / 10,
			LengthCm: float64(10 + s.rng.Intn(50)), WidthCm: float64(10 + s.rng.Intn(40)), HeightCm: float64(5 + s.rng.Intn(30)),
		},
		ServiceType: services[i%len(services)],
		PaymentType: []order.PaymentType{order.PaymentCOD, order.PaymentPrepaid}[s.rng.Intn(2)],
	}
	o, err := s.orders.Book(s.ctx, req)
	if err != nil {
		return "", err
	}
	otp, want := o.DeliveryOTP(), target(i)
	do := func(a order.TransitionRequest) error {
		_, err := s.orders.Transition(s.ctx, o.ID, a)
		return err
	}

	switch want {
	case order.StatusBooked:
		return want, nil
	case order.StatusCancelled:
		return want, do(order.TransitionRequest{Action: order.ActionCancel})
	case order.StatusAtHub:
		return want, do(order.TransitionRequest{Action: order.ActionReceiveAtHub, HubID: s.hubs[i%len(s.hubs)]})
	}

	if err := s.assignRider(i, o); err != nil {
		return "", err
	}
	path := []order.TransitionRequest{
		{Action: order.ActionPickUp}, {Action: order.ActionDepart}, {Action: order.ActionOutForDelivery},
	}
	var steps []order.TransitionRequest
	switch want {
	case order.StatusAssigned:
	case order.StatusPickedUp:
		steps = path[:1]
	case order.StatusInTransit:
		steps = path[:2]
	case order.StatusOutForDelivery:
		steps = path
	case order.StatusDelivered:
		steps = append(append(steps, path...), order.TransitionRequest{Action: order.ActionDeliver, OTP: otp})
	default: // failed, rescheduled, returned_to_sender
		steps = append(append(steps, path...), order.TransitionRequest{Action: order.ActionFail, Reason: failWhy[i%len(failWhy)]})
		switch want {
		case order.StatusRescheduled:
			steps = append(steps, order.TransitionRequest{Action: order.ActionReschedule})
		case order.StatusReturnedToSender:
			steps = append(steps, order.TransitionRequest{Action: order.ActionReturn})
		}
	}
	for _, st := range steps {
		if err := do(st); err != nil {
			return "", fmt.Errorf("%s: %w", st.Action, err)
		}
	}
	if err := s.addPhotos(o.ID, want); err != nil {
		return "", err
	}
	return want, nil
}

// assignRider alternates between the Strategy implementations and a manual
// pick of the rider whose zone matches, so assignment events differ.
func (s *seeder) assignRider(i int, o *order.Order) error {
	switch i % 3 {
	case 0:
		if _, err := s.assign.AutoAssign(s.ctx, o.ID, "nearest"); err == nil {
			return nil
		}
	case 1:
		if _, err := s.assign.AutoAssign(s.ctx, o.ID, "least_loaded"); err == nil {
			return nil
		}
	}
	r := s.riders[i%len(s.riders)]
	for _, c := range s.riders {
		if c.Zone == o.Zone {
			r = c
			break
		}
	}
	_, err := s.orders.Assign(s.ctx, o.ID, r.ID, "manual")
	return err
}
