package http

import (
	"net/http/httptest"
	"testing"
)

func TestClientIP(t *testing.T) {
	cases := []struct {
		name string
		xff  []string
		hops int
		want string
	}{
		{"no proxy ignores header", []string{"1.1.1.1"}, 0, "10.0.0.9"},
		{"one hop takes rightmost", []string{"6.6.6.6, 2.2.2.2"}, 1, "2.2.2.2"},
		{"forged left entry ignored", []string{"6.6.6.6", "3.3.3.3"}, 1, "3.3.3.3"},
		{"two hops", []string{"4.4.4.4, 5.5.5.5, 10.1.1.1"}, 2, "5.5.5.5"},
		{"header too short falls back", nil, 1, "10.0.0.9"},
		{"garbage falls back", []string{"not-an-ip"}, 1, "10.0.0.9"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := httptest.NewRequest("GET", "/", nil)
			r.RemoteAddr = "10.0.0.9:5555"
			for _, v := range c.xff {
				r.Header.Add("X-Forwarded-For", v)
			}
			if got := clientIP(r, c.hops); got != c.want {
				t.Fatalf("got %q, want %q", got, c.want)
			}
		})
	}
}
