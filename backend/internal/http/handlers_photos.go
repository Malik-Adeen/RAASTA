package http

import (
	"errors"
	"io"
	"mime"
	"net/http"
	"strconv"

	"raasta/internal/auth"
	"raasta/internal/order"
)

// photoViews returns the order's photos for a response; a lookup failure
// degrades to an empty list (photos are informational).
func (a *api) photoViews(r *http.Request, o *order.Order) []order.PhotoView {
	metas, err := a.Orders.Photos(r.Context(), o.ID)
	if err != nil {
		return []order.PhotoView{}
	}
	return order.PhotoViews(o.TrackingID, metas)
}

// sniffImage returns the real content type when body is jpeg, png or webp.
func sniffImage(body []byte) (string, bool) {
	switch ct := http.DetectContentType(body); ct {
	case "image/jpeg", "image/png", "image/webp":
		return ct, true
	}
	return "", false
}

// readImageBody reads a raw image request body (jpeg, png or webp, at most
// order.MaxPhotoBytes) and returns the sniffed content type. On failure it has
// already written the error response.
func readImageBody(w http.ResponseWriter, r *http.Request) (string, []byte, bool) {
	// Declared type first (cheap), then sniff the real bytes.
	declared, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
	switch declared {
	case "image/jpeg", "image/png", "image/webp":
	default:
		writeErr(w, order.ErrPhotoType)
		return "", nil, false
	}
	r.Body = http.MaxBytesReader(w, r.Body, order.MaxPhotoBytes)
	data, err := io.ReadAll(r.Body)
	if err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			writeErr(w, order.ErrPhotoTooLarge)
		} else {
			writeError(w, http.StatusBadRequest, "could not read body")
		}
		return "", nil, false
	}
	ct, ok := sniffImage(data)
	if !ok {
		writeErr(w, order.ErrPhotoType)
		return "", nil, false
	}
	return ct, data, true
}

// writeImage writes image bytes with the cache headers shared by all photo GETs.
func writeImage(w http.ResponseWriter, ct string, data []byte) {
	h := w.Header()
	h.Set("Content-Type", ct)
	h.Set("Content-Length", strconv.Itoa(len(data)))
	h.Set("Cache-Control", "private, max-age=300")
	h.Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}

// uploadPhoto handles POST /orders/{id}/photos/{stage}: the body is the raw
// image. Riders may only upload for their own order (404 otherwise).
func (a *api) uploadPhoto(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	stage := order.PhotoStage(r.PathValue("stage"))
	if !order.ValidStage(stage) {
		writeError(w, http.StatusBadRequest, "stage must be pickup or delivery")
		return
	}
	c := claimsOf(r)
	o, err := a.Orders.Get(r.Context(), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	if !canView(c, o) {
		writeError(w, http.StatusNotFound, "not found") // do not leak existence
		return
	}
	ct, data, ok := readImageBody(w, r)
	if !ok {
		return
	}
	riderID := ""
	if c.Role == auth.RoleRider {
		riderID = c.UserID
	}
	meta, err := a.Orders.AddPhoto(r.Context(), o.ID, stage, ct, data, riderID)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, photoResp{
		Stage: meta.Stage, TakenAt: meta.TakenAt, URL: order.PhotoURL(o.TrackingID, meta),
	})
}

// trackPhoto handles the public GET /track/{trackingId}/photos/{stage}.
func (a *api) trackPhoto(w http.ResponseWriter, r *http.Request) {
	if a.rateLimited(w, r) {
		return
	}
	ct, data, err := a.Orders.PhotoByTracking(r.Context(), r.PathValue("trackingId"), order.PhotoStage(r.PathValue("stage")))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeImage(w, ct, data)
}

// trackRiderPhoto handles the public GET /track/{trackingId}/rider-photo. The
// tracking id is the secret, as for parcel photos; the photo is served only
// while the parcel is with the rider (the service decides).
func (a *api) trackRiderPhoto(w http.ResponseWriter, r *http.Request) {
	if a.rateLimited(w, r) {
		return
	}
	data, ct, err := a.Orders.RiderPhotoByTracking(r.Context(), r.PathValue("trackingId"))
	if err != nil {
		writeErr(w, err)
		return
	}
	writeImage(w, ct, data)
}

// putRiderPhoto handles PUT /riders/{id}/photo (admin): raw image body, 204.
func (a *api) putRiderPhoto(w http.ResponseWriter, r *http.Request) {
	ct, data, ok := readImageBody(w, r)
	if !ok {
		return
	}
	if err := a.Riders.SetPhoto(r.Context(), r.PathValue("id"), ct, data); err != nil {
		writeErr(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// getRiderPhoto handles GET /riders/{id}/photo: dispatcher and admin any
// rider, a rider only their own.
func (a *api) getRiderPhoto(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if c := claimsOf(r); c.Role == auth.RoleRider && c.UserID != id {
		writeError(w, http.StatusForbidden, "not your photo")
		return
	}
	data, ct, err := a.Riders.Photo(r.Context(), id)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeImage(w, ct, data)
}
