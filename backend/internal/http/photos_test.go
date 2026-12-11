package http

import (
	"bytes"
	"context"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"raasta/internal/order"
)

type photoCall struct {
	orderID     string
	stage       order.PhotoStage
	contentType string
	size        int
	riderID     string
}

type storedPhoto struct {
	ct   string
	data []byte
}

var (
	jpegBytes = append([]byte{0xFF, 0xD8, 0xFF, 0xE0, 0, 0x10, 'J', 'F', 'I', 'F', 0}, bytes.Repeat([]byte{1}, 64)...)
	pngBytes  = append([]byte("\x89PNG\r\n\x1a\n"), bytes.Repeat([]byte{2}, 64)...)
)

var photoTime = time.Date(2026, 12, 2, 14, 20, 0, 0, time.UTC)

func (f *fakeOrders) AddPhoto(_ context.Context, id string, st order.PhotoStage, ct string, data []byte, riderID string) (order.PhotoMeta, error) {
	f.photoCalls++
	f.lastPhoto = photoCall{id, st, ct, len(data), riderID}
	if f.photoErr != nil {
		return order.PhotoMeta{}, f.photoErr
	}
	return order.PhotoMeta{Stage: st, TakenAt: photoTime}, nil
}

func (f *fakeOrders) Photos(context.Context, string) ([]order.PhotoMeta, error) {
	return []order.PhotoMeta{}, nil
}

func (f *fakeOrders) PhotosFor(context.Context, []string) (map[string][]order.PhotoMeta, error) {
	return map[string][]order.PhotoMeta{}, nil
}

func (f *fakeOrders) PhotoByTracking(_ context.Context, tid string, st order.PhotoStage) (string, []byte, error) {
	if p, ok := f.stored[tid+"/"+string(st)]; ok {
		return p.ct, p.data, nil
	}
	return "", nil, order.ErrNotFound
}

func (e *env) upload(path, token, ct string, body []byte) *httptest.ResponseRecorder {
	req := httptest.NewRequest("POST", path, bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+token)
	if ct != "" {
		req.Header.Set("Content-Type", ct)
	}
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	return rec
}

func TestUploadPhoto(t *testing.T) {
	e := newEnv(t, nil)
	e.orders.orders["o1"].TrackingID = "PK-26-00001"

	rec := e.upload("/api/v1/orders/o1/photos/pickup", "rider", "image/jpeg", jpegBytes)
	wantCode(t, rec, 201)
	for _, want := range []string{`"stage":"pickup"`, `"takenAt":"2026-12-02T14:20:00Z"`,
		`"url":"/api/v1/track/PK-26-00001/photos/pickup?v=` + itoa(photoTime.Unix()) + `"`} {
		if !strings.Contains(rec.Body.String(), want) {
			t.Errorf("body %s lacks %s", rec.Body, want)
		}
	}
	if c := e.orders.lastPhoto; c.orderID != "o1" || c.riderID != "r1" || c.contentType != "image/jpeg" || c.size != len(jpegBytes) {
		t.Errorf("service call %+v", c)
	}

	// png accepted; dispatcher upload has no rider id.
	wantCode(t, e.upload("/api/v1/orders/o1/photos/delivery", "dispatcher", "image/png", pngBytes), 201)
	if e.orders.lastPhoto.riderID != "" || e.orders.lastPhoto.contentType != "image/png" {
		t.Errorf("dispatcher call %+v", e.orders.lastPhoto)
	}
}

func TestUploadPhotoRejections(t *testing.T) {
	e := newEnv(t, nil)
	// rider not assigned to the order: same object-level rule as GET
	wantCode(t, e.upload("/api/v1/orders/o1/photos/pickup", "rider2", "image/jpeg", jpegBytes), 404)
	wantCode(t, e.upload("/api/v1/orders/nope/photos/pickup", "dispatcher", "image/jpeg", jpegBytes), 404)
	// roles and auth
	wantCode(t, e.upload("/api/v1/orders/o1/photos/pickup", "customer", "image/jpeg", jpegBytes), 403)
	wantCode(t, e.do("POST", "/api/v1/orders/o1/photos/pickup", "", ""), 401)
	// bad stage
	wantCode(t, e.upload("/api/v1/orders/o1/photos/lunch", "rider", "image/jpeg", jpegBytes), 400)
	// non-image: wrong declared type, and right declared type with text bytes
	wantCode(t, e.upload("/api/v1/orders/o1/photos/pickup", "rider", "application/json", jpegBytes), 415)
	wantCode(t, e.upload("/api/v1/orders/o1/photos/pickup", "rider", "image/jpeg", []byte("<html>not an image</html>")), 415)
	// oversize: 2 MiB + 1
	big := append(append([]byte{}, jpegBytes...), bytes.Repeat([]byte{3}, order.MaxPhotoBytes)...)
	wantCode(t, e.upload("/api/v1/orders/o1/photos/pickup", "rider", "image/jpeg", big), 413)
	// exactly at the limit still reaches the service
	ok := append(append([]byte{}, jpegBytes...), bytes.Repeat([]byte{3}, order.MaxPhotoBytes-len(jpegBytes))...)
	wantCode(t, e.upload("/api/v1/orders/o1/photos/pickup", "rider", "image/jpeg", ok), 201)
	if e.orders.photoCalls != 1 {
		t.Errorf("service reached %d times, want 1", e.orders.photoCalls)
	}
	// service errors map to 409
	e.orders.photoErr = order.ErrPhotoNotAllowed
	wantCode(t, e.upload("/api/v1/orders/o1/photos/delivery", "rider", "image/jpeg", jpegBytes), 409)
}

func TestTrackPhotoPublic(t *testing.T) {
	e := newEnv(t, nil)
	e.orders.stored = map[string]storedPhoto{"PK-26-00001/pickup": {"image/jpeg", jpegBytes}}

	rec := e.do("GET", "/api/v1/track/PK-26-00001/photos/pickup", "", "") // no auth
	wantCode(t, rec, 200)
	if !bytes.Equal(rec.Body.Bytes(), jpegBytes) {
		t.Error("bytes differ")
	}
	h := rec.Header()
	if h.Get("Content-Type") != "image/jpeg" || h.Get("Cache-Control") != "private, max-age=300" ||
		h.Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("headers %v", h)
	}
	wantCode(t, e.do("GET", "/api/v1/track/PK-26-00001/photos/delivery", "", ""), 404)
	wantCode(t, e.do("GET", "/api/v1/track/PK-26-99999/photos/pickup", "", ""), 404)
}

func TestTrackPhotoRateLimited(t *testing.T) {
	e := newEnv(t, func(d *Deps) { d.TrackRatePerMin = 1 })
	wantCode(t, e.do("GET", "/api/v1/track/PK-26-00001/photos/pickup", "", ""), 404)
	wantCode(t, e.do("GET", "/api/v1/track/PK-26-00001/photos/pickup", "", ""), 429)
}

func TestOrderResponsesCarryPhotosArray(t *testing.T) {
	e := newEnv(t, nil)
	rec := e.do("GET", "/api/v1/orders/o1", "rider", "")
	wantCode(t, rec, 200)
	if !strings.Contains(rec.Body.String(), `"photos":[]`) {
		t.Errorf("detail lacks photos array: %s", rec.Body)
	}
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }
