package http

import (
	"net/http"
	"strconv"

	"raasta/internal/admin"
	"raasta/internal/alerts"
)

func (a *api) kpis(w http.ResponseWriter, r *http.Request) {
	k, err := a.Reports.KPIs(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, k)
}

// dailyReport serves GET /reports/daily?date=YYYY-MM-DD (default today, Karachi).
func (a *api) dailyReport(w http.ResponseWriter, r *http.Request) {
	rep, err := a.Reports.Daily(r.Context(), r.URL.Query().Get("date"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, rep)
}

// listAlerts returns open alerts by default; ?open=false includes resolved ones.
func (a *api) listAlerts(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	onlyOpen := q.Get("open") != "false"
	limit := 100
	if s := q.Get("limit"); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil || n <= 0 || n > 500 {
			writeError(w, http.StatusBadRequest, "invalid limit")
			return
		}
		limit = n
	}
	items, err := a.Alerts.List(r.Context(), onlyOpen, limit)
	if err != nil {
		writeErr(w, err)
		return
	}
	if items == nil {
		items = []alerts.Alert{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (a *api) resolveAlert(w http.ResponseWriter, r *http.Request) {
	if err := a.Alerts.Resolve(r.Context(), r.PathValue("id")); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (a *api) hubs(w http.ResponseWriter, r *http.Request) {
	hs, err := a.Reports.Hubs(r.Context())
	if err != nil {
		writeErr(w, err)
		return
	}
	if hs == nil {
		hs = []admin.Hub{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": hs})
}

func (a *api) strategies(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"items": a.Assign.Strategies()})
}
