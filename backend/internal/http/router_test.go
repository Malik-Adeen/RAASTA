package http

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"raasta/internal/admin"
	"raasta/internal/alerts"
	"raasta/internal/assignment"
	"raasta/internal/auth"
	"raasta/internal/geo"
	"raasta/internal/order"
	"raasta/internal/rider"
)

// ---- fakes ----

type fakePinger struct{ err error }

func (f fakePinger) Ping(context.Context) error { return f.err }

type stubVerifier struct{}

var tokens = map[string]auth.Claims{
	"customer":   {UserID: "c1", Role: auth.RoleCustomer},
	"customer2":  {UserID: "c2", Role: auth.RoleCustomer},
	"dispatcher": {UserID: "d1", Role: auth.RoleDispatcher},
	"admin":      {UserID: "a1", Role: auth.RoleAdmin},
	"rider":      {UserID: "r1", Role: auth.RoleRider},
	"rider2":     {UserID: "r2", Role: auth.RoleRider},
}

func (stubVerifier) Verify(t string) (auth.Claims, error) {
	if c, ok := tokens[t]; ok {
		return c, nil
	}
	return auth.Claims{}, auth.ErrInvalidToken
}

type fakeAuth struct{}

func (fakeAuth) Register(_ context.Context, name, email, _, _ string) (auth.User, string, error) {
	return auth.User{ID: "c9", Name: name, Email: email, Role: auth.RoleCustomer}, "tok", nil
}
func (fakeAuth) Login(_ context.Context, _, _ string) (auth.User, string, error) {
	return auth.User{}, "", auth.ErrInvalidCredentials
}
func (fakeAuth) Me(_ context.Context, id string) (auth.User, error) {
	return auth.User{ID: id, Role: auth.RoleCustomer}, nil
}

type fakeOrders struct {
	orders         map[string]*order.Order
	transitionErr  error
	transitions    int
	lastTransition order.TransitionRequest
	lastBook       order.BookRequest
	lastFilter     order.ListFilter
	photoErr       error
	photoCalls     int
	lastPhoto      photoCall
	stored         map[string]storedPhoto // key: trackingID/stage
	riderPhotos    map[string]storedPhoto // key: trackingID
}

func (f *fakeOrders) Book(_ context.Context, r order.BookRequest) (*order.Order, error) {
	f.lastBook = r
	o := order.NewOrder()
	o.ID, o.TrackingID, o.CustomerID, o.PricePKR = "o-new", "PK-26-00001", r.CustomerID, 450
	o.Pickup, o.Drop = r.Pickup, r.Drop
	o.SetDeliveryOTP("4821")
	return o, nil
}
func (f *fakeOrders) Get(_ context.Context, id string) (*order.Order, error) {
	if o, ok := f.orders[id]; ok {
		return o, nil
	}
	return nil, order.ErrNotFound
}
func (f *fakeOrders) Detail(ctx context.Context, id string) (*order.Order, []order.TimelineEntry, []geo.Point, error) {
	o, err := f.Get(ctx, id)
	return o, nil, nil, err
}
func (f *fakeOrders) List(_ context.Context, fl order.ListFilter) ([]*order.Order, int, error) {
	f.lastFilter = fl
	return []*order.Order{}, 0, nil
}
func (f *fakeOrders) Assign(_ context.Context, id, riderID, _ string) (*order.Order, error) {
	o, err := f.Get(context.Background(), id)
	if err != nil {
		return nil, err
	}
	if riderID == "ghost" {
		return nil, order.ErrRiderNotFound
	}
	return o, nil
}
func (f *fakeOrders) Transition(_ context.Context, id string, t order.TransitionRequest) (*order.Order, error) {
	f.transitions++
	f.lastTransition = t
	if f.transitionErr != nil {
		return nil, f.transitionErr
	}
	return f.Get(context.Background(), id)
}
func (f *fakeOrders) Track(_ context.Context, tid string) (order.TrackView, error) {
	if tid != "PK-26-00001" {
		return order.TrackView{}, order.ErrNotFound
	}
	return order.TrackView{TrackingID: tid, OrderID: "o1", Status: order.StatusInTransit,
		PickupArea: "F-7", DropArea: "I-8"}, nil
}

type fakeQuotes struct{}

func (fakeQuotes) Quote(context.Context, order.QuoteRequest) (order.Quote, error) {
	return order.Quote{PricePKR: 500, DistanceKm: 4.2}, nil
}

type fakeAssign struct{ err error }

func (f fakeAssign) AutoAssign(context.Context, string, string) (string, error) { return "r1", f.err }
func (fakeAssign) Strategies() []string                                         { return []string{"least_loaded", "nearest", "zone"} }

type fakeRiders struct {
	lastLat float64
	pings   int
	photos  map[string]storedPhoto // key: rider id
	setErr  error
	areaErr error
	areas   []string
}

func (f *fakeRiders) Create(_ context.Context, n rider.NewRider) (rider.Rider, error) {
	return rider.Rider{ID: "r9", Name: n.Name, Vehicle: n.Vehicle, Active: true}, nil
}
func (f *fakeRiders) List(context.Context) ([]rider.Rider, error) { return nil, nil }
func (f *fakeRiders) Get(_ context.Context, id string) (rider.Rider, error) {
	return rider.Rider{ID: id, Active: false}, nil
}
func (f *fakeRiders) SetAreas(_ context.Context, id string, a []string) (rider.Rider, error) {
	if f.areaErr != nil {
		return rider.Rider{}, f.areaErr
	}
	f.areas = a
	return rider.Rider{ID: id, Areas: a}, nil
}
func (f *fakeRiders) Areas(context.Context) ([]rider.AreaCoverage, error) {
	return []rider.AreaCoverage{{Name: "F-7", Riders: []rider.AreaRider{{ID: "r1", Name: "A"}}, WaitingOrders: 1}}, nil
}
func (f *fakeRiders) Live(context.Context) ([]rider.LiveRider, error) {
	return []rider.LiveRider{{ID: "r1", Name: "A", Status: "busy", Areas: []string{"F-7"},
		CurrentTask: &rider.RiderTask{OrderID: "o1", TrackingID: "x"}, AssignedTasks: []rider.RiderTask{}}}, nil
}
func (f *fakeRiders) Me(_ context.Context, id string) (rider.Profile, error) {
	return rider.Profile{Rider: rider.Rider{ID: id, Name: "Rida", Active: true, Areas: []string{"F-7"}},
		Today: rider.DayStats{DeliveredCount: 3, CodCollectedPKR: 1200}}, nil
}
func (f *fakeRiders) SetActive(context.Context, string, bool) error { return nil }
func (f *fakeRiders) UpdateLocation(_ context.Context, _ string, lat, _ float64, _ string) error {
	f.pings++
	f.lastLat = lat
	return nil
}

type fakeAlerts struct{}

func (fakeAlerts) List(context.Context, bool, int) ([]alerts.Alert, error) { return nil, nil }
func (fakeAlerts) Resolve(context.Context, string) error                   { return alerts.ErrNotFound }

type fakeReports struct{}

func (fakeReports) KPIs(context.Context) (admin.KPIs, error)  { return admin.KPIs{Total: 3}, nil }
func (fakeReports) Hubs(context.Context) ([]admin.Hub, error) { return nil, nil }
func (fakeReports) Daily(_ context.Context, date string) (admin.DailyReport, error) {
	switch date {
	case "bad":
		return admin.DailyReport{}, admin.ErrInvalidDate
	case "2999-01-01":
		return admin.DailyReport{}, admin.ErrFutureDate
	}
	return admin.DailyReport{Date: date, ByHour: make([]int, 24)}, nil
}

func TestDailyReportRoute(t *testing.T) {
	e := newEnv(t, nil)
	const u = "/api/v1/reports/daily"
	wantCode(t, e.do("GET", u, "", ""), 401)
	wantCode(t, e.do("GET", u, "customer", ""), 403)
	wantCode(t, e.do("GET", u, "rider", ""), 403)
	wantCode(t, e.do("GET", u, "dispatcher", ""), 200)
	rec := e.do("GET", u+"?date=2026-11-30", "admin", "")
	wantCode(t, rec, 200)
	if !strings.Contains(rec.Body.String(), `"date":"2026-11-30"`) {
		t.Fatalf("body = %s", rec.Body)
	}
	wantCode(t, e.do("GET", u+"?date=bad", "dispatcher", ""), 400)
	wantCode(t, e.do("GET", u+"?date=2999-01-01", "dispatcher", ""), 400)
}

// ---- harness ----

type env struct {
	h      http.Handler
	orders *fakeOrders
	riders *fakeRiders
}

func newEnv(t *testing.T, mut func(*Deps)) *env {
	t.Helper()
	assigned := func(id, cust, riderID string, st order.Status) *order.Order {
		o := order.NewOrder()
		o.ID, o.CustomerID = id, cust
		o.Sender = order.Contact{Name: "S", Phone: "0300"}
		o.SetDeliveryOTP("4821")
		if riderID != "" {
			o.RiderID = &riderID
		}
		s, _ := order.StateFor(st)
		o.SetState(s)
		return o
	}
	fo := &fakeOrders{orders: map[string]*order.Order{
		"o1":     assigned("o1", "c1", "r1", order.StatusAssigned),
		"o2":     assigned("o2", "c2", "r2", order.StatusAssigned),
		"booked": assigned("booked", "c1", "", order.StatusBooked),
	}}
	fr := &fakeRiders{}
	d := Deps{
		DB: fakePinger{}, Auth: fakeAuth{}, Verifier: stubVerifier{}, Orders: fo,
		Quotes: fakeQuotes{}, Assign: fakeAssign{}, Riders: fr, Alerts: fakeAlerts{}, Reports: fakeReports{},
		AllowedOrigins: []string{"http://localhost:5173"},
	}
	if mut != nil {
		mut(&d)
	}
	return &env{h: NewRouter(d), orders: fo, riders: fr}
}

func (e *env) do(method, path, token, body string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	return rec
}

func wantCode(t *testing.T, rec *httptest.ResponseRecorder, code int) {
	t.Helper()
	if rec.Code != code {
		t.Fatalf("status = %d, want %d; body=%s", rec.Code, code, rec.Body)
	}
}

// ---- tests ----

func TestHealthz(t *testing.T) {
	cases := []struct {
		name string
		err  error
		code int
		db   string
	}{
		{"up", nil, 200, `"db":"ok"`},
		{"down", errors.New("x"), 503, `"db":"down"`},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			e := newEnv(t, func(d *Deps) { d.DB = fakePinger{c.err} })
			rec := e.do("GET", "/healthz", "", "")
			if rec.Code != c.code || !strings.Contains(rec.Body.String(), c.db) {
				t.Fatalf("code=%d body=%s", rec.Code, rec.Body)
			}
		})
	}
	wantCode(t, newEnv(t, nil).do("POST", "/healthz", "", ""), http.StatusMethodNotAllowed)
}

func TestAuthRequiredAndRoles(t *testing.T) {
	e := newEnv(t, nil)
	wantCode(t, e.do("GET", "/api/v1/orders", "", ""), 401)
	wantCode(t, e.do("GET", "/api/v1/orders", "bogus", ""), 401)
	wantCode(t, e.do("GET", "/api/v1/orders", "customer", ""), 403)
	wantCode(t, e.do("GET", "/api/v1/orders", "dispatcher", ""), 200)
	wantCode(t, e.do("POST", "/api/v1/riders", "dispatcher", `{}`), 403)
	wantCode(t, e.do("GET", "/api/v1/riders/me/tasks", "customer", ""), 403)
	wantCode(t, e.do("GET", "/api/v1/dashboard/kpis", "rider", ""), 403)
	wantCode(t, e.do("GET", "/api/v1/dashboard/kpis", "dispatcher", ""), 200)
	wantCode(t, e.do("GET", "/api/v1/hubs", "admin", ""), 200)
	wantCode(t, e.do("GET", "/api/v1/strategies", "dispatcher", ""), 200)
	wantCode(t, e.do("GET", "/api/v1/auth/me", "customer", ""), 200)
	// admin is a superset of dispatcher
	wantCode(t, e.do("GET", "/api/v1/dashboard/kpis", "admin", ""), 200)
	wantCode(t, e.do("GET", "/api/v1/strategies", "admin", ""), 200)
	wantCode(t, e.do("GET", "/api/v1/alerts", "admin", ""), 200)
	// ...but not of customer or rider
	wantCode(t, e.do("GET", "/api/v1/orders/mine", "admin", ""), 403)
	wantCode(t, e.do("GET", "/api/v1/riders/me/tasks", "admin", ""), 403)
}

func TestGetOrderObjectAuthorisation(t *testing.T) {
	e := newEnv(t, nil)
	wantCode(t, e.do("GET", "/api/v1/orders/o1", "customer", ""), 200)
	wantCode(t, e.do("GET", "/api/v1/orders/o1", "customer2", ""), 404) // another's order
	wantCode(t, e.do("GET", "/api/v1/orders/o1", "rider", ""), 200)
	wantCode(t, e.do("GET", "/api/v1/orders/o1", "rider2", ""), 404)
	wantCode(t, e.do("GET", "/api/v1/orders/o1", "dispatcher", ""), 200)
	wantCode(t, e.do("GET", "/api/v1/orders/o1", "admin", ""), 200)
	wantCode(t, e.do("GET", "/api/v1/orders/nope", "dispatcher", ""), 404)
}

// The owner customer may see the delivery code again (they pass it to the
// recipient); the rider and dispatcher never see it.
func TestGetOrderOTPOnlyForOwner(t *testing.T) {
	e := newEnv(t, nil)
	rec := e.do("GET", "/api/v1/orders/o1", "customer", "")
	wantCode(t, rec, 200)
	var own map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &own)
	if own["deliveryOtp"] != "4821" {
		t.Fatalf("owner should see the delivery code: %s", rec.Body.String())
	}
	for _, tok := range []string{"rider", "dispatcher"} {
		rec := e.do("GET", "/api/v1/orders/o1", tok, "")
		wantCode(t, rec, 200)
		body := rec.Body.String()
		if strings.Contains(strings.ToLower(body), "otp") || strings.Contains(body, "4821") {
			t.Fatalf("%s: detail leaks otp: %s", tok, body)
		}
		var m map[string]any
		_ = json.Unmarshal(rec.Body.Bytes(), &m)
		if _, ok := m["timeline"].([]any); !ok {
			t.Fatalf("timeline should be an array: %s", body)
		}
	}
}

func TestBookReturnsOTP(t *testing.T) {
	e := newEnv(t, nil)
	body := `{"sender":{"name":"A","phone":"1"},"recipient":{"name":"B","phone":"2"},
		"pickup":{"address":"F-7","lat":33.7,"lng":73.05},"drop":{"address":"I-8","lat":33.66,"lng":73.07},
		"parcel":{"weightKg":1,"lengthCm":10,"widthCm":10,"heightCm":10},"serviceType":"standard","paymentType":"cod"}`
	rec := e.do("POST", "/api/v1/orders", "customer", body)
	wantCode(t, rec, 201)
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out["deliveryOtp"] != "4821" || out["trackingId"] != "PK-26-00001" || out["status"] != "booked" ||
		out["pricePkr"].(float64) != 450 || out["distanceKm"].(float64) != 4.2 {
		t.Fatalf("unexpected body: %s", rec.Body)
	}
	if e.orders.lastBook.CustomerID != "c1" {
		t.Fatalf("customer id = %q", e.orders.lastBook.CustomerID)
	}
	wantCode(t, e.do("POST", "/api/v1/orders", "dispatcher", body), 201)
	if e.orders.lastBook.CustomerID != "d1" {
		t.Fatalf("dispatcher booking customer id = %q", e.orders.lastBook.CustomerID)
	}
	wantCode(t, e.do("POST", "/api/v1/orders", "rider", body), 403)
	wantCode(t, e.do("POST", "/api/v1/orders", "customer", `{bad json`), 400)
}

func TestTransitionAuthorisation(t *testing.T) {
	e := newEnv(t, nil)
	tr := func(tok, id, action string) *httptest.ResponseRecorder {
		return e.do("POST", "/api/v1/orders/"+id+"/transition", tok, fmt.Sprintf(`{"action":%q}`, action))
	}
	// rider: unassigned order and another rider's order are forbidden
	wantCode(t, tr("rider", "booked", "pickup"), 403)
	wantCode(t, tr("rider", "o2", "pickup"), 403)
	if e.orders.transitions != 0 {
		t.Fatal("forbidden transitions reached the service")
	}
	// rider: only the rider actions
	for _, a := range []string{"pickup", "depart", "out_for_delivery", "deliver", "fail"} {
		wantCode(t, tr("rider", "o1", a), 200)
	}
	for _, a := range []string{"cancel", "reschedule", "return", "receive_at_hub"} {
		wantCode(t, tr("rider", "o1", a), 403)
	}
	// customer: own order, cancel/reschedule only
	wantCode(t, tr("customer", "o1", "cancel"), 200)
	wantCode(t, tr("customer", "o1", "pickup"), 403)
	wantCode(t, tr("customer2", "o1", "cancel"), 403)
	// dispatcher/admin: anything
	wantCode(t, tr("dispatcher", "o2", "return"), 200)
	wantCode(t, tr("admin", "o2", "cancel"), 200)
	wantCode(t, tr("rider", "ghost", "pickup"), 404)
}

func TestTransitionErrors(t *testing.T) {
	cases := []struct {
		err  error
		code int
	}{
		{order.ErrIllegalTransition, 409},
		{order.ErrConflict, 409},
		{order.ErrInvalidOTP, 422},
		{order.ErrReasonRequired, 400},
		{order.ErrUnknownAction, 400},
		{order.ErrHubNotFound, 400},
	}
	for _, c := range cases {
		e := newEnv(t, nil)
		e.orders.transitionErr = fmt.Errorf("wrapped: %w", c.err)
		rec := e.do("POST", "/api/v1/orders/o1/transition", "dispatcher", `{"action":"deliver","otp":"0000"}`)
		wantCode(t, rec, c.code)
	}
}

func TestAssign(t *testing.T) {
	e := newEnv(t, nil)
	wantCode(t, e.do("POST", "/api/v1/orders/o1/assign", "dispatcher", `{"riderId":"r1"}`), 200)
	wantCode(t, e.do("POST", "/api/v1/orders/o1/assign", "dispatcher", `{"riderId":"ghost"}`), 400)
	wantCode(t, e.do("POST", "/api/v1/orders/o1/assign", "rider", `{"riderId":"r1"}`), 403)
	wantCode(t, e.do("POST", "/api/v1/orders/o1/auto-assign", "dispatcher", `{"strategy":"nearest"}`), 200)

	for err, code := range map[error]int{
		assignment.ErrNoRider:         409,
		assignment.ErrUnknownStrategy: 400,
		order.ErrNotFound:             404,
		order.ErrIllegalTransition:    409,
	} {
		e := newEnv(t, func(d *Deps) { d.Assign = fakeAssign{err} })
		wantCode(t, e.do("POST", "/api/v1/orders/o1/auto-assign", "dispatcher", `{"strategy":"zone"}`), code)
	}
}

func TestTrackPublic(t *testing.T) {
	e := newEnv(t, nil)
	rec := e.do("GET", "/api/v1/track/PK-26-00001", "", "")
	wantCode(t, rec, 200)
	low := strings.ToLower(rec.Body.String())
	if strings.Contains(low, "otp") || strings.Contains(low, "phone") {
		t.Fatalf("track leaks private data: %s", rec.Body)
	}
	if !strings.Contains(low, `"route":[]`) {
		t.Fatalf("route should be an empty array: %s", rec.Body)
	}
	wantCode(t, e.do("GET", "/api/v1/track/PK-00-00000", "", ""), 404)
}

func TestTrackRateLimit(t *testing.T) {
	e := newEnv(t, func(d *Deps) { d.TrackRatePerMin = 2 })
	for i := 0; i < 2; i++ {
		wantCode(t, e.do("GET", "/api/v1/track/PK-26-00001", "", ""), 200)
	}
	wantCode(t, e.do("GET", "/api/v1/track/PK-26-00001", "", ""), 429)
	// other endpoints are not limited
	wantCode(t, e.do("GET", "/healthz", "", ""), 200)
}

func TestLimiterRefill(t *testing.T) {
	l := newIPLimiter(60)
	now := time.Unix(1000, 0)
	l.now = func() time.Time { return now }
	for i := 0; i < 60; i++ {
		if !l.allow("a") {
			t.Fatalf("request %d denied", i)
		}
	}
	if l.allow("a") {
		t.Fatal("bucket should be empty")
	}
	if !l.allow("b") {
		t.Fatal("other key should be independent")
	}
	now = now.Add(2 * time.Second) // 1 token/second
	if !l.allow("a") {
		t.Fatal("token should have refilled")
	}
	now = now.Add(time.Hour)
	l.allow("c")
	if len(l.buckets) != 1 {
		t.Fatalf("idle buckets not cleaned: %d", len(l.buckets))
	}
}

func TestQuotes(t *testing.T) {
	e := newEnv(t, nil)
	body := `{"pickup":{"address":"F-7","lat":33.72,"lng":73.05},"drop":{"address":"I-8","lat":33.66,"lng":73.07},
		"parcel":{"weightKg":1,"lengthCm":10,"widthCm":10,"heightCm":10},"serviceType":"standard"}`
	rec := e.do("POST", "/api/v1/quotes", "", body)
	wantCode(t, rec, 200)
	if !strings.Contains(rec.Body.String(), `"pricePkr":500`) {
		t.Fatalf("body = %s", rec.Body)
	}
	// no coordinates and no geocoder
	wantCode(t, e.do("POST", "/api/v1/quotes", "", `{"pickup":{"address":"x"},"drop":{"address":"y"}}`), 400)
	// with a geocoder
	e = newEnv(t, func(d *Deps) { d.Geo = geo.NewSimpleGridAdapter() })
	wantCode(t, e.do("POST", "/api/v1/quotes", "", `{"pickup":{"address":"F-7"},"drop":{"address":"I-8"},"serviceType":"standard"}`), 200)
	wantCode(t, e.do("POST", "/api/v1/quotes", "", `{"pickup":{"address":"Mars"},"drop":{"address":"I-8"}}`), 400)
}

func TestListFilters(t *testing.T) {
	e := newEnv(t, nil)
	rec := e.do("GET", "/api/v1/orders?status=booked,assigned&riderId=r1&zone=F-7&q=PK-26&from=2026-12-01&to=2026-12-02&limit=5&offset=10", "dispatcher", "")
	wantCode(t, rec, 200)
	f := e.orders.lastFilter
	if len(f.Statuses) != 2 || f.Statuses[0] != order.StatusBooked || f.Statuses[1] != order.StatusAssigned ||
		f.RiderID != "r1" || f.Zone != "F-7" || f.Search != "PK-26" || f.Limit != 5 || f.Offset != 10 {
		t.Fatalf("filter = %+v", f)
	}
	if f.From == nil || !f.From.Equal(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("from = %v", f.From)
	}
	if f.To == nil || f.To.Day() != 2 || f.To.Hour() != 23 {
		t.Fatalf("date-only to should be end of day: %v", f.To)
	}
	var out map[string]any
	_ = json.Unmarshal(rec.Body.Bytes(), &out)
	if out["limit"].(float64) != 5 || out["offset"].(float64) != 10 || out["total"].(float64) != 0 {
		t.Fatalf("body = %s", rec.Body)
	}
	e.do("GET", "/api/v1/orders?from=2026-12-01T10:00:00Z", "admin", "")
	if e.orders.lastFilter.From == nil || e.orders.lastFilter.From.Hour() != 10 {
		t.Fatalf("RFC3339 from not parsed: %v", e.orders.lastFilter.From)
	}
	for _, q := range []string{"status=bogus", "from=yesterday", "to=x", "limit=-1", "offset=abc"} {
		wantCode(t, e.do("GET", "/api/v1/orders?"+q, "dispatcher", ""), 400)
	}
}

func TestRiderEndpoints(t *testing.T) {
	e := newEnv(t, nil)
	wantCode(t, e.do("GET", "/api/v1/riders/me/tasks", "rider", ""), 200)
	if f := e.orders.lastFilter; f.RiderID != "r1" || len(f.Statuses) != 4 {
		t.Fatalf("tasks filter = %+v", f)
	}
	wantCode(t, e.do("POST", "/api/v1/riders/me/location", "rider", `{"lat":33.7,"lng":73.0}`), 204)
	wantCode(t, e.do("POST", "/api/v1/riders/me/location", "rider", `{"lat":33.7,"lng":73.0,"orderId":"o1"}`), 204)
	wantCode(t, e.do("POST", "/api/v1/riders/me/location", "rider", `{"lat":33.7,"lng":73.0,"orderId":"o2"}`), 403)
	wantCode(t, e.do("POST", "/api/v1/riders/me/location", "rider", `{"lat":33.7,"lng":73.0,"orderId":"zzz"}`), 404)
	if e.riders.pings != 2 {
		t.Fatalf("pings = %d", e.riders.pings)
	}
	wantCode(t, e.do("POST", "/api/v1/riders", "admin",
		`{"name":"R","email":"r@x.pk","phone":"1","password":"longenough1","vehicle":"bike","zone":"F-7"}`), 201)
	wantCode(t, e.do("POST", "/api/v1/riders", "admin",
		`{"name":"R","email":"r@x.pk","password":"short","vehicle":"bike"}`), 400)
	wantCode(t, e.do("PATCH", "/api/v1/riders/r1", "admin", `{"active":false}`), 200)
	wantCode(t, e.do("PATCH", "/api/v1/riders/r1", "admin", `{}`), 400)
	wantCode(t, e.do("PATCH", "/api/v1/riders/r1", "dispatcher", `{"active":false}`), 403)
}

func TestRiderProfileAndHistory(t *testing.T) {
	e := newEnv(t, nil)
	rec := e.do("GET", "/api/v1/riders/me", "rider", "")
	wantCode(t, rec, 200)
	if b := rec.Body.String(); !strings.Contains(b, `"id":"r1"`) || !strings.Contains(b, `"codCollectedPkr":1200`) {
		t.Fatalf("profile body = %s", b)
	}
	wantCode(t, e.do("GET", "/api/v1/riders/me", "customer", ""), 403)
	wantCode(t, e.do("GET", "/api/v1/riders/me", "", ""), 401)

	wantCode(t, e.do("GET", "/api/v1/riders/me/history?riderId=r9&status=booked", "rider", ""), 200)
	f := e.orders.lastFilter
	if f.RiderID != "r1" || f.Limit != 30 || !f.ByUpdated || len(f.Statuses) != 4 || f.Statuses[0] != order.StatusDelivered {
		t.Fatalf("history filter = %+v", f)
	}
	wantCode(t, e.do("GET", "/api/v1/riders/me/history?limit=5&offset=10", "rider", ""), 200)
	if f := e.orders.lastFilter; f.Limit != 5 || f.Offset != 10 {
		t.Fatalf("paging = %+v", f)
	}
	wantCode(t, e.do("GET", "/api/v1/riders/me/history?limit=x", "rider", ""), 400)
	wantCode(t, e.do("GET", "/api/v1/riders/me/history", "dispatcher", ""), 403)
	// riders only read their own orders
	wantCode(t, e.do("GET", "/api/v1/orders/o2", "rider", ""), 404)
	wantCode(t, e.do("GET", "/api/v1/orders/o1", "rider", ""), 200)
}

func TestAlertsAndAuthHandlers(t *testing.T) {
	e := newEnv(t, nil)
	wantCode(t, e.do("GET", "/api/v1/alerts", "dispatcher", ""), 200)
	wantCode(t, e.do("POST", "/api/v1/alerts/zz/resolve", "dispatcher", ""), 404)
	wantCode(t, e.do("POST", "/api/v1/auth/register", "", `{"name":"N","email":"n@x.pk","password":"longenough1"}`), 201)
	wantCode(t, e.do("POST", "/api/v1/auth/login", "", `{"email":"n@x.pk","password":"nope"}`), 401)
}

func TestCORS(t *testing.T) {
	e := newEnv(t, nil)
	req := httptest.NewRequest("OPTIONS", "/api/v1/orders", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	req.Header.Set("Access-Control-Request-Method", "POST")
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	wantCode(t, rec, 204)
	h := rec.Header()
	if h.Get("Access-Control-Allow-Origin") != "http://localhost:5173" ||
		!strings.Contains(h.Get("Access-Control-Allow-Headers"), "Authorization") ||
		!strings.Contains(h.Get("Access-Control-Allow-Methods"), "PATCH") {
		t.Fatalf("headers = %v", h)
	}
	// disallowed origin gets no CORS headers
	req = httptest.NewRequest("OPTIONS", "/api/v1/orders", nil)
	req.Header.Set("Origin", "http://evil.example")
	req.Header.Set("Access-Control-Request-Method", "POST")
	rec = httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	if rec.Header().Get("Access-Control-Allow-Origin") != "" {
		t.Fatal("evil origin allowed")
	}
	// simple request from an allowed origin carries the header too
	req = httptest.NewRequest("GET", "/healthz", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	rec = httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	if rec.Header().Get("Access-Control-Allow-Origin") == "" {
		t.Fatal("missing allow-origin on normal request")
	}
}

func TestBodyLimitAndPanic(t *testing.T) {
	e := newEnv(t, nil)
	big := `{"name":"` + strings.Repeat("a", 2<<20) + `"}`
	wantCode(t, e.do("POST", "/api/v1/auth/register", "", big), http.StatusRequestEntityTooLarge)

	h := accessLog(recoverPanic(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("boom") })))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/x", nil))
	wantCode(t, rec, 500)
	if strings.Contains(rec.Body.String(), "boom") {
		t.Fatal("panic detail leaked")
	}
}

func TestWSRoute(t *testing.T) {
	called := false
	e := newEnv(t, func(d *Deps) {
		d.WS = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { called = true; w.WriteHeader(204) })
	})
	wantCode(t, e.do("GET", "/ws", "", ""), 204) // no auth middleware: the hub authenticates
	if !called {
		t.Fatal("ws handler not called")
	}
}

func TestMapError(t *testing.T) {
	cases := []struct {
		err  error
		code int
	}{
		{order.ErrNotFound, 404}, {rider.ErrNotFound, 404}, {alerts.ErrNotFound, 404},
		{fmt.Errorf("%w: x", order.ErrValidation), 400}, {order.ErrUnknownAction, 400},
		{order.ErrRiderRequired, 400}, {order.ErrRiderNotFound, 400}, {order.ErrHubNotFound, 400},
		{assignment.ErrUnknownStrategy, 400},
		{order.ErrIllegalTransition, 409}, {order.ErrConflict, 409}, {assignment.ErrNoRider, 409},
		{auth.ErrEmailTaken, 409}, {rider.ErrEmailTaken, 409},
		{order.ErrInvalidOTP, 422},
		{auth.ErrInvalidCredentials, 401}, {auth.ErrInvalidToken, 401},
		{errors.New("pq: connection refused"), 500},
	}
	for _, c := range cases {
		code, msg := mapError(c.err)
		if code != c.code {
			t.Errorf("%v: code %d, want %d", c.err, code, c.code)
		}
		if code == 500 && strings.Contains(msg, "pq") {
			t.Errorf("500 leaked internal error: %q", msg)
		}
	}
}

func TestMyOrdersScopedToCaller(t *testing.T) {
	e := newEnv(t, nil)
	wantCode(t, e.do("GET", "/api/v1/orders/mine?riderId=r9&limit=5", "customer", ""), 200)
	if f := e.orders.lastFilter; f.CustomerID != "c1" || f.RiderID != "" || f.Limit != 5 {
		t.Fatalf("filter = %+v", f)
	}
	wantCode(t, e.do("GET", "/api/v1/orders/mine", "dispatcher", ""), 403)
	wantCode(t, e.do("GET", "/api/v1/orders/mine", "", ""), 401)
}

func TestRiderAreasRoutes(t *testing.T) {
	e := newEnv(t, nil)
	body := `{"areas":["F-7","G-9"]}`
	wantCode(t, e.do("PUT", "/api/v1/riders/r1/areas", "", body), 401)
	wantCode(t, e.do("PUT", "/api/v1/riders/r1/areas", "dispatcher", body), 403)
	wantCode(t, e.do("PUT", "/api/v1/riders/r1/areas", "rider", body), 403)
	rec := e.do("PUT", "/api/v1/riders/r1/areas", "admin", body)
	wantCode(t, rec, 200)
	if !strings.Contains(rec.Body.String(), `"areas":["F-7","G-9"]`) {
		t.Fatalf("body = %s", rec.Body)
	}
	wantCode(t, e.do("PUT", "/api/v1/riders/r1/areas", "admin", `not json`), 400)

	e.riders.areaErr = fmt.Errorf("%w: unknown area", rider.ErrInvalidAreas)
	wantCode(t, e.do("PUT", "/api/v1/riders/r1/areas", "admin", `{"areas":["Atlantis"]}`), 422)
	wantCode(t, e.do("PUT", "/api/v1/riders/r1/areas", "admin", `{"areas":[]}`), 422)
	e.riders.areaErr = rider.ErrNotFound
	wantCode(t, e.do("PUT", "/api/v1/riders/zzz/areas", "admin", body), 404)
}

func TestListAreasRoute(t *testing.T) {
	e := newEnv(t, nil)
	wantCode(t, e.do("GET", "/api/v1/areas", "", ""), 401)
	wantCode(t, e.do("GET", "/api/v1/areas", "customer", ""), 403)
	wantCode(t, e.do("GET", "/api/v1/areas", "rider", ""), 403)
	for _, tok := range []string{"dispatcher", "admin"} {
		rec := e.do("GET", "/api/v1/areas", tok, "")
		wantCode(t, rec, 200)
		if !strings.Contains(rec.Body.String(), `"waitingOrders":1`) || !strings.Contains(rec.Body.String(), `"center"`) {
			t.Fatalf("%s body = %s", tok, rec.Body)
		}
	}
}

func TestLiveRidersRoute(t *testing.T) {
	e := newEnv(t, nil)
	wantCode(t, e.do("GET", "/api/v1/riders/live", "", ""), 401)
	wantCode(t, e.do("GET", "/api/v1/riders/live", "customer", ""), 403)
	wantCode(t, e.do("GET", "/api/v1/riders/live", "rider", ""), 403)
	for _, tok := range []string{"dispatcher", "admin"} {
		rec := e.do("GET", "/api/v1/riders/live", tok, "")
		wantCode(t, rec, 200)
		if !strings.Contains(rec.Body.String(), `"status":"busy"`) || !strings.Contains(rec.Body.String(), `"assignedTasks":[]`) {
			t.Fatalf("%s body = %s", tok, rec.Body)
		}
	}
}

func (e *env) req(method, path, body string) *http.Request {
	return httptest.NewRequest(method, path, strings.NewReader(body))
}

func (e *env) serve(r *http.Request) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, r)
	return rec
}
