package http

import (
	"bytes"
	"context"
	"net/http/httptest"
	"strings"
	"testing"

	"raasta/internal/order"
	"raasta/internal/rider"
)

func (f *fakeOrders) RiderPhotoByTracking(_ context.Context, tid string) ([]byte, string, error) {
	if p, ok := f.riderPhotos[tid]; ok {
		return p.data, p.ct, nil
	}
	return nil, "", order.ErrNotFound
}

func (f *fakeRiders) SetPhoto(_ context.Context, id, ct string, data []byte) error {
	if f.setErr != nil {
		return f.setErr
	}
	if f.photos == nil {
		f.photos = map[string]storedPhoto{}
	}
	f.photos[id] = storedPhoto{ct, data}
	return nil
}

func (f *fakeRiders) Photo(_ context.Context, id string) ([]byte, string, error) {
	if p, ok := f.photos[id]; ok {
		return p.data, p.ct, nil
	}
	return nil, "", rider.ErrNotFound
}

func (e *env) put(path, token, ct string, body []byte) *httptest.ResponseRecorder {
	req := httptest.NewRequest("PUT", path, bytes.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if ct != "" {
		req.Header.Set("Content-Type", ct)
	}
	rec := httptest.NewRecorder()
	e.h.ServeHTTP(rec, req)
	return rec
}

func TestPutRiderPhoto(t *testing.T) {
	e := newEnv(t, nil)
	wantCode(t, e.put("/api/v1/riders/r1/photo", "admin", "image/jpeg", jpegBytes), 204)
	if p := e.riders.photos["r1"]; p.ct != "image/jpeg" || !bytes.Equal(p.data, jpegBytes) {
		t.Errorf("stored %+v", p)
	}
	wantCode(t, e.put("/api/v1/riders/r1/photo", "admin", "image/png", pngBytes), 204)

	// a body over the generic 1 MB cap but within 2 MiB is not cut off by limitBody
	big := append(append([]byte{}, jpegBytes...), bytes.Repeat([]byte{3}, 1500<<10)...)
	wantCode(t, e.put("/api/v1/riders/r1/photo", "admin", "image/jpeg", big), 204)
	if len(e.riders.photos["r1"].data) != len(big) {
		t.Errorf("stored %d bytes, want %d", len(e.riders.photos["r1"].data), len(big))
	}
}

func TestPutRiderPhotoRejections(t *testing.T) {
	e := newEnv(t, nil)
	path := "/api/v1/riders/r1/photo"
	wantCode(t, e.put(path, "dispatcher", "image/jpeg", jpegBytes), 403)
	wantCode(t, e.put(path, "rider", "image/jpeg", jpegBytes), 403)
	wantCode(t, e.put(path, "customer", "image/jpeg", jpegBytes), 403)
	wantCode(t, e.put(path, "", "image/jpeg", jpegBytes), 401)
	wantCode(t, e.put(path, "admin", "application/json", jpegBytes), 415)
	wantCode(t, e.put(path, "admin", "image/jpeg", []byte("<html>not an image</html>")), 415)
	big := append(append([]byte{}, jpegBytes...), bytes.Repeat([]byte{3}, order.MaxPhotoBytes)...)
	wantCode(t, e.put(path, "admin", "image/jpeg", big), 413)
	e.riders.setErr = rider.ErrNotFound
	wantCode(t, e.put("/api/v1/riders/ghost/photo", "admin", "image/jpeg", jpegBytes), 404)
	if len(e.riders.photos) != 0 {
		t.Error("rejected upload was stored")
	}
}

func TestGetRiderPhoto(t *testing.T) {
	e := newEnv(t, nil)
	e.riders.photos = map[string]storedPhoto{"r1": {"image/jpeg", jpegBytes}}
	path := "/api/v1/riders/r1/photo"

	for _, tok := range []string{"dispatcher", "admin", "rider"} { // rider = r1, their own
		rec := e.do("GET", path, tok, "")
		wantCode(t, rec, 200)
		if !bytes.Equal(rec.Body.Bytes(), jpegBytes) {
			t.Errorf("%s: bytes differ", tok)
		}
		h := rec.Header()
		if h.Get("Content-Type") != "image/jpeg" || h.Get("Cache-Control") != "private, max-age=300" ||
			h.Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("%s: headers %v", tok, h)
		}
	}
	wantCode(t, e.do("GET", path, "rider2", ""), 403) // another rider's photo
	wantCode(t, e.do("GET", path, "customer", ""), 403)
	wantCode(t, e.do("GET", path, "", ""), 401)
	wantCode(t, e.do("GET", "/api/v1/riders/r2/photo", "dispatcher", ""), 404) // no photo
	wantCode(t, e.do("GET", "/api/v1/riders/r2/photo", "rider2", ""), 404)
}

func TestTrackRiderPhotoPublic(t *testing.T) {
	e := newEnv(t, nil)
	e.orders.riderPhotos = map[string]storedPhoto{"PK-26-00001": {"image/jpeg", jpegBytes}}

	rec := e.do("GET", "/api/v1/track/PK-26-00001/rider-photo", "", "") // no auth
	wantCode(t, rec, 200)
	if !bytes.Equal(rec.Body.Bytes(), jpegBytes) {
		t.Error("bytes differ")
	}
	if h := rec.Header(); h.Get("Cache-Control") != "private, max-age=300" || h.Get("Content-Type") != "image/jpeg" {
		t.Errorf("headers %v", h)
	}
	// the service answers 404 for delivered orders, unknown ids and missing photos
	wantCode(t, e.do("GET", "/api/v1/track/PK-26-99999/rider-photo", "", ""), 404)
}

func TestTrackRiderPhotoRateLimited(t *testing.T) {
	e := newEnv(t, func(d *Deps) { d.TrackRatePerMin = 1 })
	wantCode(t, e.do("GET", "/api/v1/track/PK-26-00001/rider-photo", "", ""), 404)
	wantCode(t, e.do("GET", "/api/v1/track/PK-26-00001/rider-photo", "", ""), 429)
}

func TestRiderJSONHasPhotoFlag(t *testing.T) {
	b, err := jsonOf(rider.Rider{ID: "r1", HasPhoto: true})
	if err != nil || !strings.Contains(b, `"hasPhoto":true`) {
		t.Errorf("%s %v", b, err)
	}
}

func jsonOf(v any) (string, error) {
	rec := httptest.NewRecorder()
	writeJSON(rec, 200, v)
	return rec.Body.String(), nil
}
