package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"
	"time"

	"raasta/internal/admin"
	"raasta/internal/alerts"
	"raasta/internal/assignment"
	"raasta/internal/audit"
	"raasta/internal/auth"
	"raasta/internal/eta"
	"raasta/internal/events"
	"raasta/internal/geo"
	rhttp "raasta/internal/http"
	"raasta/internal/notify"
	"raasta/internal/order"
	"raasta/internal/pricing"
	"raasta/internal/relay"
	"raasta/internal/rider"
	"raasta/internal/store"
	"raasta/internal/ws"
)

// version is stamped at build time (-ldflags "-X main.version=..."); see Dockerfile.
var version = "dev"

func main() {
	// `api -healthcheck` is the container's HEALTHCHECK: the distroless image has
	// no shell or curl, so the binary probes its own /healthz.
	if len(os.Args) > 1 && os.Args[1] == "-healthcheck" {
		os.Exit(healthcheck())
	}
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	slog.Info("starting", "version", version)
	if err := run(); err != nil {
		slog.Error("fatal", "err", err)
		os.Exit(1)
	}
}

type config struct {
	dbURL       string
	port        string
	jwtSecret   string
	jwtTTL      time.Duration
	geoProvider string
	osrmURL     string
	origins     []string
	trackPerMin int
	proxyHops   int
	loginPerMin int
	alertSweep  time.Duration
}

func loadConfig() (config, error) {
	c := config{
		dbURL:       os.Getenv("DATABASE_URL"),
		port:        envOr("PORT", "8080"),
		jwtSecret:   os.Getenv("JWT_SECRET"),
		geoProvider: envOr("GEO_PROVIDER", "simple"),
		osrmURL:     os.Getenv("OSRM_URL"),
	}
	if c.dbURL == "" {
		return c, errors.New("DATABASE_URL is required")
	}
	if len(c.jwtSecret) < 32 {
		return c, errors.New("JWT_SECRET is required and must be at least 32 bytes")
	}
	var err error
	if c.jwtTTL, err = time.ParseDuration(envOr("JWT_TTL", "24h")); err != nil || c.jwtTTL <= 0 {
		return c, fmt.Errorf("JWT_TTL: invalid duration %q", os.Getenv("JWT_TTL"))
	}
	if c.alertSweep, err = time.ParseDuration(envOr("ALERT_SWEEP", "60s")); err != nil || c.alertSweep <= 0 {
		return c, fmt.Errorf("ALERT_SWEEP: invalid duration %q", os.Getenv("ALERT_SWEEP"))
	}
	if c.trackPerMin, err = strconv.Atoi(envOr("TRACK_RATE_PER_MIN", "120")); err != nil || c.trackPerMin < 0 {
		return c, fmt.Errorf("TRACK_RATE_PER_MIN: invalid number %q", os.Getenv("TRACK_RATE_PER_MIN"))
	}
	if c.proxyHops, err = strconv.Atoi(envOr("TRUSTED_PROXY_HOPS", "0")); err != nil || c.proxyHops < 0 {
		return c, fmt.Errorf("TRUSTED_PROXY_HOPS: invalid number %q", os.Getenv("TRUSTED_PROXY_HOPS"))
	}
	if c.loginPerMin, err = strconv.Atoi(envOr("LOGIN_RATE_PER_MIN", "10")); err != nil || c.loginPerMin < 0 {
		return c, fmt.Errorf("LOGIN_RATE_PER_MIN: invalid number %q", os.Getenv("LOGIN_RATE_PER_MIN"))
	}
	for _, o := range strings.Split(os.Getenv("ALLOWED_ORIGINS"), ",") {
		if o = strings.TrimSpace(o); o != "" {
			c.origins = append(c.origins, o)
		}
	}
	return c, nil
}

func healthcheck() int {
	c := http.Client{Timeout: 3 * time.Second}
	res, err := c.Get("http://127.0.0.1:" + envOr("PORT", "8080") + "/healthz")
	if err != nil {
		fmt.Fprintln(os.Stderr, "healthcheck:", err)
		return 1
	}
	_ = res.Body.Close()
	if res.StatusCode != http.StatusOK {
		fmt.Fprintln(os.Stderr, "healthcheck: status", res.StatusCode)
		return 1
	}
	return 0
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func run() error {
	cfg, err := loadConfig()
	if err != nil {
		return err
	}
	g, err := geo.New(cfg.geoProvider, cfg.osrmURL)
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := store.Open(ctx, cfg.dbURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := store.Migrate(ctx, pool); err != nil {
		return err
	}

	// Repositories.
	ordersRepo := store.NewOrdersRepo(pool)
	ridersRepo := store.NewRidersRepo(pool)
	alertsRepo := store.NewAlertsRepo(pool)

	// Services. Publishers get the bus; none of them knows its subscribers.
	bus := events.NewBus(256)
	authSvc := auth.NewAuthService(store.NewUsersRepo(pool), []byte(cfg.jwtSecret), cfg.jwtTTL)
	pricingSvc := pricing.NewPricingService(pricing.DefaultConfig(), g)
	orderSvc := order.NewOrderService(ordersRepo, pricingSvc, g, bus, geo.ZoneOf)
	orderSvc.SetRiderLookup(ridersRepo) // public track view: first name, vehicle, photo
	riderSvc := rider.NewRiderService(ridersRepo, bus)
	assignSvc := assignment.NewAssignmentService(ridersRepo, orderSvc,
		assignment.NewNearestStrategy(g), assignment.NewLeastLoadedStrategy(), assignment.NewZoneStrategy())
	alertSvc := alerts.NewAlertService(alertsRepo, bus)
	etaSvc := eta.NewETAService(store.NewETARepo(pool), g, bus)
	reportSvc := admin.NewReportService(store.NewReportsRepo(pool))
	notifySvc := notify.NewNotificationService(store.NewNotificationsRepo(pool), bus, notify.LogEmailSender{})
	hub := ws.NewHub(authSvc, orderSvc, cfg.origins)
	// Relay: carries events to the hubs on the other replicas (Postgres
	// LISTEN/NOTIFY) and hands theirs to this hub only.
	eventRelay := relay.New(pool, hub)

	// This is the ONLY place event subscribers are wired.
	auditLog := audit.New(store.NewEventsRepo(pool))
	for _, t := range []events.EventType{
		events.OrderCreated, events.OrderAssigned, events.OrderStatusChanged,
		events.RiderLocation, events.OrderETAChanged, events.AlertRaised, events.AlertResolved,
		events.OrderPhotoAdded, events.RiderPhotoUpdated, events.RiderAreasChanged,
	} {
		bus.Subscribe(t, auditLog)
		bus.Subscribe(t, hub)
		bus.Subscribe(t, eventRelay)
	}
	bus.Subscribe(events.OrderStatusChanged, alertSvc)
	bus.Subscribe(events.OrderAssigned, alertSvc)
	bus.Subscribe(events.OrderETAChanged, alertSvc)
	bus.Subscribe(events.RiderLocation, etaSvc)
	// FR13: customer notifications. notification.created goes to the hub only;
	// it is deliberately NOT audited, because the audit log is the order
	// timeline (order_events) and notifications are per-user, already stored in
	// their own table, and would add a duplicate entry per status change.
	bus.Subscribe(events.OrderAssigned, notifySvc)
	bus.Subscribe(events.OrderStatusChanged, notifySvc)
	bus.Subscribe(events.NotificationCreated, hub)
	bus.Subscribe(events.NotificationCreated, eventRelay)

	sweepCtx, stopSweep := context.WithCancel(context.Background())
	sweepDone := make(chan struct{})
	go func() {
		defer close(sweepDone)
		alertSvc.Run(sweepCtx, cfg.alertSweep)
	}()
	relayDone := make(chan struct{})
	go func() {
		defer close(relayDone)
		eventRelay.Run(sweepCtx)
	}()

	srv := &http.Server{
		Addr: ":" + cfg.port,
		Handler: rhttp.NewRouter(rhttp.Deps{
			DB: pool, Auth: authSvc, Verifier: authSvc, Orders: orderSvc, Quotes: pricingSvc,
			Assign: assignSvc, Riders: riderSvc, Alerts: alertSvc, Reports: reportSvc, Notifications: notifySvc,
			Version: version, WS: hub, AllowedOrigins: cfg.origins, TrackRatePerMin: cfg.trackPerMin, TrustedProxyHops: cfg.proxyHops, LoginRatePerMin: cfg.loginPerMin, Geo: g,
		}),
		ReadHeaderTimeout: 10 * time.Second,
		// No Read/WriteTimeout: they set deadlines on the connection that would
		// also cut off hijacked WebSockets. Idle keep-alive connections are closed.
		IdleTimeout: 120 * time.Second,
	}
	errCh := make(chan error, 1)
	go func() {
		slog.Info("listening", "addr", srv.Addr)
		errCh <- srv.ListenAndServe()
	}()

	var runErr error
	select {
	case <-ctx.Done():
		slog.Info("shutting down")
	case runErr = <-errCh:
	}
	shutCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutCtx); err != nil {
		slog.Error("shutdown", "err", err)
	}
	hub.Close() // Shutdown does not close hijacked WebSockets
	stopSweep()
	<-sweepDone
	<-relayDone
	bus.Close()
	// pool.Close runs via defer.
	if errors.Is(runErr, http.ErrServerClosed) {
		runErr = nil
	}
	return runErr
}
