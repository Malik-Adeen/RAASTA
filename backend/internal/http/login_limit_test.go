package http

import (
	"net/http"
	"testing"
)

func TestLoginRateLimit(t *testing.T) {
	e := newEnv(t, func(d *Deps) { d.LoginRatePerMin = 3 })
	body := func(email string) string { return `{"email":"` + email + `","password":"x"}` }
	for i := 0; i < 3; i++ {
		wantCode(t, e.do("POST", "/api/v1/auth/login", "", body("a@x.pk")), http.StatusUnauthorized)
	}
	rec := e.do("POST", "/api/v1/auth/login", "", body("a@x.pk"))
	wantCode(t, rec, http.StatusTooManyRequests)
	if rec.Header().Get("Retry-After") == "" {
		t.Fatal("missing Retry-After")
	}
	// The per-IP budget is spent too, so register from the same IP is refused.
	wantCode(t, e.do("POST", "/api/v1/auth/register", "", `{"name":"N","email":"n@x.pk","password":"password1"}`), http.StatusTooManyRequests)
}

func TestLoginRateLimitPerEmail(t *testing.T) {
	e := newEnv(t, func(d *Deps) { d.LoginRatePerMin = 2; d.TrustedProxyHops = 1 })
	try := func(ip string) int {
		req := `{"email":"victim@x.pk","password":"x"}`
		r := e.req("POST", "/api/v1/auth/login", req)
		r.Header.Set("X-Forwarded-For", ip)
		return e.serve(r).Code
	}
	if try("1.1.1.1") != 401 || try("2.2.2.2") != 401 {
		t.Fatal("first two attempts should reach the service")
	}
	if c := try("3.3.3.3"); c != http.StatusTooManyRequests {
		t.Fatalf("third attempt on the same email from a new IP: got %d, want 429", c)
	}
}

func TestLoginUnlimitedByDefault(t *testing.T) {
	e := newEnv(t, nil)
	for i := 0; i < 50; i++ {
		wantCode(t, e.do("POST", "/api/v1/auth/login", "", `{"email":"a@x.pk","password":"x"}`), http.StatusUnauthorized)
	}
}
