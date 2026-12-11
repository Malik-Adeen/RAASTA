package http

import (
	"net/http"

	"raasta/internal/auth"
	"raasta/internal/order"
	"raasta/internal/rider"
)

func (a *api) listRiders(w http.ResponseWriter, r *http.Request) {
	rs, err := a.Riders.List(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	if rs == nil {
		rs = []rider.Rider{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": rs})
}

func (a *api) createRider(w http.ResponseWriter, r *http.Request) {
	var req createRiderReq
	if !decode(w, r, &req) {
		return
	}
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		writeErr(w, err)
		return
	}
	rd, err := a.Riders.Create(r.Context(), rider.NewRider{
		Name: req.Name, Email: req.Email, Phone: req.Phone,
		PasswordHash: hash, Vehicle: req.Vehicle, Zone: req.Zone, Areas: req.Areas,
	})
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, rd)
}

func (a *api) patchRider(w http.ResponseWriter, r *http.Request) {
	var req patchRiderReq
	if !decode(w, r, &req) {
		return
	}
	if req.Active == nil {
		writeError(w, http.StatusBadRequest, "active is required")
		return
	}
	id := r.PathValue("id")
	if err := a.Riders.SetActive(r.Context(), id, *req.Active); err != nil {
		writeErr(w, err)
		return
	}
	rd, err := a.Riders.Get(r.Context(), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, rd)
}

// putRiderAreas replaces the set of areas a rider covers (admin).
func (a *api) putRiderAreas(w http.ResponseWriter, r *http.Request) {
	var req putAreasReq
	if !decode(w, r, &req) {
		return
	}
	rd, err := a.Riders.SetAreas(r.Context(), r.PathValue("id"), req.Areas)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, rd)
}

// listAreas returns every gazetteer area with its rider coverage.
func (a *api) listAreas(w http.ResponseWriter, r *http.Request) {
	items, err := a.Riders.Areas(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	if items == nil {
		items = []rider.AreaCoverage{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

// liveRiders returns active riders with position, state and tasks.
func (a *api) liveRiders(w http.ResponseWriter, r *http.Request) {
	items, err := a.Riders.Live(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	if items == nil {
		items = []rider.LiveRider{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

// myTasks lists the caller's orders that are still in progress.
func (a *api) myTasks(w http.ResponseWriter, r *http.Request) {
	a.writeList(w, r, order.ListFilter{
		RiderID: claimsOf(r).UserID,
		Statuses: []order.Status{
			order.StatusAssigned, order.StatusPickedUp, order.StatusInTransit, order.StatusOutForDelivery,
		},
		Limit: 100,
	})
}

// myProfile is the rider's own profile with today's stats.
func (a *api) myProfile(w http.ResponseWriter, r *http.Request) {
	p, err := a.Riders.Me(r.Context(), claimsOf(r).UserID)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, p)
}

// myHistory lists the caller's finished orders, most recently updated first.
func (a *api) myHistory(w http.ResponseWriter, r *http.Request) {
	f, bad := parseListFilter(r.URL.Query())
	if bad != "" {
		writeError(w, http.StatusBadRequest, bad)
		return
	}
	if f.Limit == 0 {
		f.Limit = 30
	}
	f.RiderID = claimsOf(r).UserID
	f.Statuses = []order.Status{
		order.StatusDelivered, order.StatusFailed, order.StatusReturnedToSender, order.StatusRescheduled,
	}
	f.ByUpdated = true
	a.writeList(w, r, f)
}

func (a *api) myLocation(w http.ResponseWriter, r *http.Request) {
	var req locationReq
	if !decode(w, r, &req) {
		return
	}
	me := claimsOf(r).UserID
	if req.OrderID != "" {
		o, err := a.Orders.Get(r.Context(), req.OrderID)
		if err != nil {
			writeErr(w, err)
			return
		}
		if o.RiderID == nil || *o.RiderID != me {
			writeError(w, http.StatusForbidden, "not your order")
			return
		}
	}
	if err := a.Riders.UpdateLocation(r.Context(), me, req.Lat, req.Lng, req.OrderID); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
