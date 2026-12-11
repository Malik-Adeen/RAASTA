package http

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"raasta/internal/auth"
	"raasta/internal/geo"
	"raasta/internal/order"
)

func (a *api) quote(w http.ResponseWriter, r *http.Request) {
	var req quoteReq
	if !decode(w, r, &req) {
		return
	}
	pickup, drop := req.Pickup.toOrder(), req.Drop.toOrder()
	for _, l := range []*order.Location{&pickup, &drop} {
		if l.Lat != 0 || l.Lng != 0 {
			continue
		}
		if a.Geo == nil || strings.TrimSpace(l.Address) == "" {
			writeError(w, http.StatusBadRequest, "pickup and drop coordinates are required")
			return
		}
		p, err := a.Geo.Geocode(r.Context(), l.Address)
		if err != nil {
			if errors.Is(err, geo.ErrNotFound) {
				writeError(w, http.StatusBadRequest, "address not found: "+l.Address)
				return
			}
			writeErr(w, err)
			return
		}
		l.Lat, l.Lng = p.Lat, p.Lng
	}
	q, err := a.Quotes.Quote(r.Context(), order.QuoteRequest{
		Pickup: pickup, Drop: drop, Parcel: req.Parcel, ServiceType: req.ServiceType,
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, quoteResp{PricePKR: q.PricePKR, DistanceKm: q.DistanceKm, ServiceType: req.ServiceType})
}

func (a *api) bookOrder(w http.ResponseWriter, r *http.Request) {
	var req bookReq
	if !decode(w, r, &req) {
		return
	}
	o, err := a.Orders.Book(r.Context(), order.BookRequest{
		CustomerID:  claimsOf(r).UserID, // dispatchers book walk-ins under their own id
		Sender:      order.Contact{Name: req.Sender.Name, Phone: req.Sender.Phone},
		Recipient:   order.Contact{Name: req.Recipient.Name, Phone: req.Recipient.Phone},
		Pickup:      req.Pickup.toOrder(),
		Drop:        req.Drop.toOrder(),
		Parcel:      req.Parcel,
		ServiceType: req.ServiceType,
		PaymentType: req.PaymentType,
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	resp := bookResp{
		OrderID: o.ID, TrackingID: o.TrackingID, PricePKR: o.PricePKR,
		Status: o.Status(), DeliveryOTP: o.DeliveryOTP(),
	}
	// Distance is informational; a failed re-quote just omits it.
	if q, err := a.Quotes.Quote(r.Context(), order.QuoteRequest{
		Pickup: o.Pickup, Drop: o.Drop, Parcel: o.Parcel, ServiceType: o.ServiceType,
	}); err == nil {
		resp.DistanceKm = &q.DistanceKm
	}
	writeJSON(w, http.StatusCreated, resp)
}

// canView reports whether the caller may see order o.
func canView(c auth.Claims, o *order.Order) bool {
	switch c.Role {
	case auth.RoleDispatcher, auth.RoleAdmin:
		return true
	case auth.RoleCustomer:
		return o.CustomerID == c.UserID
	case auth.RoleRider:
		return o.RiderID != nil && *o.RiderID == c.UserID
	}
	return false
}

func (a *api) getOrder(w http.ResponseWriter, r *http.Request) {
	o, tl, rt, err := a.Orders.Detail(r.Context(), r.PathValue("id"))
	if err != nil {
		writeErr(w, err)
		return
	}
	if !canView(claimsOf(r), o) {
		writeError(w, http.StatusNotFound, "not found") // do not leak existence
		return
	}
	if tl == nil {
		tl = []order.TimelineEntry{}
	}
	if rt == nil {
		rt = []geo.Point{}
	}
	dto := toOrderDTO(o)
	dto.Photos = a.photoViews(r, o)
	resp := orderDetailDTO{orderDTO: dto, Timeline: tl, Route: rt}
	if c := claimsOf(r); c.Role == auth.RoleCustomer && o.CustomerID == c.UserID {
		resp.DeliveryOTP = o.DeliveryOTP()
	}
	writeJSON(w, http.StatusOK, resp)
}

func parseTime(s string, endOfDay bool) (*time.Time, bool) {
	if s == "" {
		return nil, true
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return &t, true
	}
	t, err := time.Parse("2006-01-02", s)
	if err != nil {
		return nil, false
	}
	if endOfDay {
		t = t.Add(24*time.Hour - time.Nanosecond)
	}
	return &t, true
}

func parseListFilter(q map[string][]string) (order.ListFilter, string) {
	get := func(k string) string {
		if v := q[k]; len(v) > 0 {
			return strings.TrimSpace(v[0])
		}
		return ""
	}
	f := order.ListFilter{RiderID: get("riderId"), Zone: get("zone"), Search: get("q")}
	for _, s := range strings.Split(get("status"), ",") {
		if s = strings.TrimSpace(s); s != "" {
			if _, err := order.StateFor(order.Status(s)); err != nil {
				return f, "unknown status " + strconv.Quote(s)
			}
			f.Statuses = append(f.Statuses, order.Status(s))
		}
	}
	var ok bool
	if f.From, ok = parseTime(get("from"), false); !ok {
		return f, "invalid from (use RFC3339 or YYYY-MM-DD)"
	}
	if f.To, ok = parseTime(get("to"), true); !ok {
		return f, "invalid to (use RFC3339 or YYYY-MM-DD)"
	}
	for _, p := range []struct {
		key string
		dst *int
	}{{"limit", &f.Limit}, {"offset", &f.Offset}} {
		if s := get(p.key); s != "" {
			n, err := strconv.Atoi(s)
			if err != nil || n < 0 {
				return f, "invalid " + p.key
			}
			*p.dst = n
		}
	}
	return f, ""
}

func (a *api) listOrders(w http.ResponseWriter, r *http.Request) {
	f, bad := parseListFilter(r.URL.Query())
	if bad != "" {
		writeError(w, http.StatusBadRequest, bad)
		return
	}
	a.writeList(w, r, f)
}

// listMyOrders is the customer "my parcels" list: same filters, always scoped to the caller.
func (a *api) listMyOrders(w http.ResponseWriter, r *http.Request) {
	f, bad := parseListFilter(r.URL.Query())
	if bad != "" {
		writeError(w, http.StatusBadRequest, bad)
		return
	}
	c, _ := auth.FromContext(r.Context())
	f.CustomerID = c.UserID
	f.RiderID = ""
	a.writeList(w, r, f)
}

func (a *api) writeList(w http.ResponseWriter, r *http.Request, f order.ListFilter) {
	items, total, err := a.Orders.List(r.Context(), f)
	if err != nil {
		writeErr(w, err)
		return
	}
	limit := f.Limit
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	ids := make([]string, 0, len(items))
	for _, o := range items {
		ids = append(ids, o.ID)
	}
	photos, err := a.Orders.PhotosFor(r.Context(), ids)
	if err != nil {
		writeErr(w, err)
		return
	}
	out := make([]orderDTO, 0, len(items))
	for _, o := range items {
		d := toOrderDTO(o)
		d.Photos = order.PhotoViews(o.TrackingID, photos[o.ID])
		out = append(out, d)
	}
	writeJSON(w, http.StatusOK, listResp{Items: out, Total: total, Limit: limit, Offset: max(f.Offset, 0)})
}

func (a *api) assignOrder(w http.ResponseWriter, r *http.Request) {
	var req assignReq
	if !decode(w, r, &req) {
		return
	}
	o, err := a.Orders.Assign(r.Context(), r.PathValue("id"), req.RiderID, "manual")
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, assignResp{OrderID: o.ID, RiderID: req.RiderID, Strategy: "manual", Status: o.Status()})
}

func (a *api) autoAssignOrder(w http.ResponseWriter, r *http.Request) {
	var req autoAssignReq
	if !decode(w, r, &req) {
		return
	}
	id := r.PathValue("id")
	if req.Strategy == "" {
		req.Strategy = "nearest"
	}
	riderID, err := a.Assign.AutoAssign(r.Context(), id, req.Strategy)
	if err != nil {
		writeErr(w, err)
		return
	}
	resp := assignResp{OrderID: id, RiderID: riderID, Strategy: req.Strategy, Status: order.StatusAssigned}
	writeJSON(w, http.StatusOK, resp)
}

var (
	riderActions    = map[order.Action]bool{order.ActionPickUp: true, order.ActionDepart: true, order.ActionOutForDelivery: true, order.ActionDeliver: true, order.ActionFail: true}
	customerActions = map[order.Action]bool{order.ActionCancel: true, order.ActionReschedule: true}
)

func (a *api) transitionOrder(w http.ResponseWriter, r *http.Request) {
	var req transitionReq
	if !decode(w, r, &req) {
		return
	}
	id := r.PathValue("id")
	c := claimsOf(r)
	switch c.Role {
	case auth.RoleDispatcher, auth.RoleAdmin:
	case auth.RoleRider, auth.RoleCustomer:
		allowed := riderActions
		if c.Role == auth.RoleCustomer {
			allowed = customerActions
		}
		if !allowed[req.Action] {
			writeError(w, http.StatusForbidden, "action not allowed for your role")
			return
		}
		o, err := a.Orders.Get(r.Context(), id)
		if err != nil {
			writeErr(w, err)
			return
		}
		if !canView(c, o) {
			writeError(w, http.StatusForbidden, "not your order")
			return
		}
	default:
		writeError(w, http.StatusForbidden, "insufficient role")
		return
	}
	o, err := a.Orders.Transition(r.Context(), id, order.TransitionRequest{
		Action: req.Action, Reason: req.Reason, OTP: req.OTP, HubID: req.HubID,
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	dto := toOrderDTO(o)
	dto.Photos = a.photoViews(r, o)
	writeJSON(w, http.StatusOK, dto)
}

// rateLimited answers 429 and returns true when the public-endpoint limiter
// rejects the caller (shared by /track and its photos).
func (a *api) rateLimited(w http.ResponseWriter, r *http.Request) bool {
	if a.trackLimit != nil && !a.trackLimit.allow(clientIP(r, a.TrustedProxyHops)) {
		w.Header().Set("Retry-After", "60")
		writeError(w, http.StatusTooManyRequests, "too many requests")
		return true
	}
	return false
}

func (a *api) track(w http.ResponseWriter, r *http.Request) {
	if a.rateLimited(w, r) {
		return
	}
	v, err := a.Orders.Track(r.Context(), r.PathValue("trackingId"))
	if err != nil {
		writeErr(w, err)
		return
	}
	if v.Route == nil {
		v.Route = []geo.Point{}
	}
	if v.Timeline == nil {
		v.Timeline = []order.TimelineEntry{}
	}
	writeJSON(w, http.StatusOK, v)
}
