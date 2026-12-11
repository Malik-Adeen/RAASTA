// Package http wires the REST routes under /api/v1, the WebSocket endpoint
// and the middleware chain. Handlers depend on the small interfaces below so
// tests can use fakes.
package http

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"raasta/internal/admin"
	"raasta/internal/alerts"
	"raasta/internal/auth"
	"raasta/internal/geo"
	"raasta/internal/notify"
	"raasta/internal/order"
	"raasta/internal/rider"
)

// Pinger reports database health.
type Pinger interface {
	Ping(ctx context.Context) error
}

// AuthAPI is satisfied by *auth.AuthService.
type AuthAPI interface {
	Register(ctx context.Context, name, email, phone, password string) (auth.User, string, error)
	Login(ctx context.Context, email, password string) (auth.User, string, error)
	Me(ctx context.Context, id string) (auth.User, error)
}

// OrderAPI is satisfied by *order.OrderService.
type OrderAPI interface {
	Book(ctx context.Context, r order.BookRequest) (*order.Order, error)
	Get(ctx context.Context, id string) (*order.Order, error)
	Detail(ctx context.Context, id string) (*order.Order, []order.TimelineEntry, []geo.Point, error)
	List(ctx context.Context, f order.ListFilter) ([]*order.Order, int, error)
	Assign(ctx context.Context, orderID, riderID, strategy string) (*order.Order, error)
	Transition(ctx context.Context, orderID string, t order.TransitionRequest) (*order.Order, error)
	Track(ctx context.Context, trackingID string) (order.TrackView, error)
	AddPhoto(ctx context.Context, orderID string, stage order.PhotoStage, contentType string, data []byte, riderID string) (order.PhotoMeta, error)
	Photos(ctx context.Context, orderID string) ([]order.PhotoMeta, error)
	PhotosFor(ctx context.Context, orderIDs []string) (map[string][]order.PhotoMeta, error)
	PhotoByTracking(ctx context.Context, trackingID string, stage order.PhotoStage) (contentType string, data []byte, err error)
	RiderPhotoByTracking(ctx context.Context, trackingID string) (data []byte, contentType string, err error)
}

// QuoteAPI is satisfied by *pricing.PricingService.
type QuoteAPI interface {
	Quote(ctx context.Context, r order.QuoteRequest) (order.Quote, error)
}

// AssignAPI is satisfied by *assignment.AssignmentService.
type AssignAPI interface {
	AutoAssign(ctx context.Context, orderID, strategy string) (string, error)
	Strategies() []string
}

// RiderAPI is satisfied by *rider.RiderService.
type RiderAPI interface {
	Create(ctx context.Context, n rider.NewRider) (rider.Rider, error)
	List(ctx context.Context) ([]rider.Rider, error)
	Get(ctx context.Context, id string) (rider.Rider, error)
	Me(ctx context.Context, id string) (rider.Profile, error)
	SetActive(ctx context.Context, id string, active bool) error
	SetAreas(ctx context.Context, id string, areas []string) (rider.Rider, error)
	Areas(ctx context.Context) ([]rider.AreaCoverage, error)
	Live(ctx context.Context) ([]rider.LiveRider, error)
	UpdateLocation(ctx context.Context, riderID string, lat, lng float64, orderID string) error
	SetPhoto(ctx context.Context, riderID, contentType string, data []byte) error
	Photo(ctx context.Context, riderID string) (data []byte, contentType string, err error)
}

// AlertAPI is satisfied by *alerts.AlertService.
type AlertAPI interface {
	List(ctx context.Context, onlyOpen bool, limit int) ([]alerts.Alert, error)
	Resolve(ctx context.Context, id string) error
}

// ReportAPI is satisfied by *admin.ReportService.
type ReportAPI interface {
	KPIs(ctx context.Context) (admin.KPIs, error)
	Hubs(ctx context.Context) ([]admin.Hub, error)
	Daily(ctx context.Context, date string) (admin.DailyReport, error)
}

// NotificationAPI is satisfied by *notify.NotificationService. Every call is
// scoped to the caller's user id.
type NotificationAPI interface {
	List(ctx context.Context, userID string, limit, offset int) ([]notify.Notification, int, error)
	MarkRead(ctx context.Context, userID, id string) error
	MarkAllRead(ctx context.Context, userID string) error
}

// Deps is everything the router needs.
type Deps struct {
	DB              Pinger
	Auth            AuthAPI
	Verifier        TokenVerifier
	Orders          OrderAPI
	Quotes          QuoteAPI
	Assign          AssignAPI
	Riders          RiderAPI
	Alerts          AlertAPI
	Reports         ReportAPI
	Notifications   NotificationAPI
	WS              http.Handler
	AllowedOrigins  []string
	TrackRatePerMin int // 0 = unlimited
	// TrustedProxyHops is how many reverse proxies sit in front of the API and
	// append to X-Forwarded-For (1 on Azure Container Apps ingress, 0 locally).
	// With 0 the client IP is the TCP peer and the header is ignored.
	TrustedProxyHops int
	// LoginRatePerMin limits POST /auth/login and /auth/register per client IP,
	// and login per email address (0 = unlimited).
	LoginRatePerMin int
	// Version is the build version, reported by /healthz.
	Version string
	// Geo is optional; when set, POST /quotes geocodes addresses that have no
	// coordinates. Without it coordinates are required.
	Geo geo.Provider
}

type api struct {
	Deps
	trackLimit *ipLimiter
	loginIP    *ipLimiter // login + register, per client IP
	loginEmail *ipLimiter // login, per email (slows guessing one account from many IPs)
}

// NewRouter builds the root handler: routes plus recover, access log, CORS
// and body-limit middleware.
func NewRouter(d Deps) http.Handler {
	a := &api{Deps: d}
	if d.TrackRatePerMin > 0 {
		a.trackLimit = newIPLimiter(d.TrackRatePerMin)
	}
	if d.LoginRatePerMin > 0 {
		a.loginIP = newIPLimiter(d.LoginRatePerMin)
		a.loginEmail = newIPLimiter(d.LoginRatePerMin)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", a.healthz)
	if d.WS != nil {
		mux.Handle("GET /ws", d.WS) // the hub authenticates itself
	}

	any_ := []auth.Role{auth.RoleCustomer, auth.RoleDispatcher, auth.RoleRider, auth.RoleAdmin}
	route := func(pattern string, h http.HandlerFunc, roles ...auth.Role) {
		mux.Handle(pattern, RequireAuth(d.Verifier, roles...)(h))
	}
	const p = "/api/v1"

	// auth
	mux.HandleFunc("POST "+p+"/auth/register", a.register)
	mux.HandleFunc("POST "+p+"/auth/login", a.login)
	route("GET "+p+"/auth/me", a.me, any_...)

	// quotes and public tracking
	mux.HandleFunc("POST "+p+"/quotes", a.quote)
	mux.HandleFunc("GET "+p+"/track/{trackingId}", a.track)
	mux.HandleFunc("GET "+p+"/track/{trackingId}/photos/{stage}", a.trackPhoto)
	mux.HandleFunc("GET "+p+"/track/{trackingId}/rider-photo", a.trackRiderPhoto)

	// orders
	route("POST "+p+"/orders", a.bookOrder, auth.RoleCustomer, auth.RoleDispatcher)
	route("GET "+p+"/orders", a.listOrders, auth.RoleDispatcher, auth.RoleAdmin)
	route("GET "+p+"/orders/mine", a.listMyOrders, auth.RoleCustomer)
	route("GET "+p+"/orders/{id}", a.getOrder, any_...)
	route("POST "+p+"/orders/{id}/assign", a.assignOrder, auth.RoleDispatcher)
	route("POST "+p+"/orders/{id}/auto-assign", a.autoAssignOrder, auth.RoleDispatcher)
	route("POST "+p+"/orders/{id}/transition", a.transitionOrder, any_...)
	route("POST "+p+"/orders/{id}/photos/{stage}", a.uploadPhoto, auth.RoleRider, auth.RoleDispatcher, auth.RoleAdmin)

	// riders
	route("GET "+p+"/riders", a.listRiders, auth.RoleDispatcher, auth.RoleAdmin)
	route("POST "+p+"/riders", a.createRider, auth.RoleAdmin)
	route("PATCH "+p+"/riders/{id}", a.patchRider, auth.RoleAdmin)
	route("PUT "+p+"/riders/{id}/areas", a.putRiderAreas, auth.RoleAdmin)
	route("PUT "+p+"/riders/{id}/photo", a.putRiderPhoto, auth.RoleAdmin)
	route("GET "+p+"/riders/{id}/photo", a.getRiderPhoto, auth.RoleDispatcher, auth.RoleAdmin, auth.RoleRider)
	route("GET "+p+"/riders/live", a.liveRiders, auth.RoleDispatcher, auth.RoleAdmin)
	route("GET "+p+"/riders/me", a.myProfile, auth.RoleRider)
	route("GET "+p+"/riders/me/history", a.myHistory, auth.RoleRider)
	route("GET "+p+"/riders/me/tasks", a.myTasks, auth.RoleRider)
	route("POST "+p+"/riders/me/location", a.myLocation, auth.RoleRider)

	// notifications (own only)
	route("GET "+p+"/notifications", a.listNotifications, any_...)
	route("POST "+p+"/notifications/read-all", a.markAllNotificationsRead, any_...)
	route("POST "+p+"/notifications/{id}/read", a.markNotificationRead, any_...)

	// area coverage
	route("GET "+p+"/areas", a.listAreas, auth.RoleDispatcher, auth.RoleAdmin)

	// dashboard
	route("GET "+p+"/dashboard/kpis", a.kpis, auth.RoleDispatcher)
	route("GET "+p+"/reports/daily", a.dailyReport, auth.RoleDispatcher)
	route("GET "+p+"/alerts", a.listAlerts, auth.RoleDispatcher)
	route("POST "+p+"/alerts/{id}/resolve", a.resolveAlert, auth.RoleDispatcher)
	route("GET "+p+"/hubs", a.hubs, auth.RoleDispatcher, auth.RoleAdmin)
	route("GET "+p+"/strategies", a.strategies, auth.RoleDispatcher)

	var h http.Handler = mux
	h = limitBody(h)
	h = cors(d.AllowedOrigins)(h)
	h = recoverPanic(h)
	return accessLog(h)
}

func (a *api) healthz(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	code, db := http.StatusOK, "ok"
	if err := a.DB.Ping(ctx); err != nil {
		code, db = http.StatusServiceUnavailable, "down"
	}
	status := "ok"
	if code != http.StatusOK {
		status = "degraded"
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"status": status, "db": db, "version": a.Version})
}
