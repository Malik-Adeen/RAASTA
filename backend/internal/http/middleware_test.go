package http

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"raasta/internal/auth"
)

type fakeVerifier map[string]auth.Claims

func (f fakeVerifier) Verify(t string) (auth.Claims, error) {
	if c, ok := f[t]; ok {
		return c, nil
	}
	return auth.Claims{}, errors.New("bad")
}

func TestRequireAuth(t *testing.T) {
	v := fakeVerifier{
		"cust":  {UserID: "1", Role: auth.RoleCustomer},
		"admin": {UserID: "2", Role: auth.RoleAdmin},
	}
	tests := []struct {
		name   string
		header string
		roles  []auth.Role
		want   int
	}{
		{"no header", "", nil, 401},
		{"not bearer", "Basic abc", nil, 401},
		{"bad token", "Bearer nope", nil, 401},
		{"any role ok", "Bearer cust", nil, 200},
		{"role allowed", "Bearer admin", []auth.Role{auth.RoleAdmin, auth.RoleDispatcher}, 200},
		{"role forbidden", "Bearer cust", []auth.Role{auth.RoleAdmin}, 403},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var gotClaims auth.Claims
			h := RequireAuth(v, tc.roles...)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotClaims, _ = auth.FromContext(r.Context())
				w.WriteHeader(200)
			}))
			req := httptest.NewRequest("GET", "/", nil)
			if tc.header != "" {
				req.Header.Set("Authorization", tc.header)
			}
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, req)
			if rec.Code != tc.want {
				t.Fatalf("code = %d, want %d", rec.Code, tc.want)
			}
			if tc.want == 200 && gotClaims.UserID == "" {
				t.Fatal("claims not in context")
			}
			if tc.want != 200 && rec.Header().Get("Content-Type") != "application/json" {
				t.Fatal("error not JSON")
			}
		})
	}
}
