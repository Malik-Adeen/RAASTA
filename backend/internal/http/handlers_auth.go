package http

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"raasta/internal/auth"
)

// decode reads a JSON body into v and writes the error response itself.
func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(r.Body).Decode(v); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			writeError(w, http.StatusRequestEntityTooLarge, "request body too large")
		} else {
			writeError(w, http.StatusBadRequest, "invalid JSON body")
		}
		return false
	}
	return true
}

func claimsOf(r *http.Request) auth.Claims {
	c, _ := auth.FromContext(r.Context())
	return c
}

func (a *api) register(w http.ResponseWriter, r *http.Request) {
	if a.loginLimited(w, a.loginIP, clientIP(r, a.TrustedProxyHops)) {
		return
	}
	var req registerReq
	if !decode(w, r, &req) {
		return
	}
	u, tok, err := a.Auth.Register(r.Context(), req.Name, req.Email, req.Phone, req.Password)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, authResp{User: u, Token: tok})
}

func (a *api) login(w http.ResponseWriter, r *http.Request) {
	if a.loginLimited(w, a.loginIP, clientIP(r, a.TrustedProxyHops)) {
		return
	}
	var req loginReq
	if !decode(w, r, &req) {
		return
	}
	if a.loginLimited(w, a.loginEmail, strings.ToLower(strings.TrimSpace(req.Email))) {
		return
	}
	u, tok, err := a.Auth.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, authResp{User: u, Token: tok})
}

func (a *api) me(w http.ResponseWriter, r *http.Request) {
	u, err := a.Auth.Me(r.Context(), claimsOf(r).UserID)
	if err != nil {
		writeErr(w, err)
		return
	}
	writeJSON(w, http.StatusOK, u)
}

// loginLimited answers 429 and returns true when limiter l (nil = off) has no
// attempts left for key. Every attempt counts, successful or not, so the limit
// must sit well above what one person types (default 10 a minute).
func (a *api) loginLimited(w http.ResponseWriter, l *ipLimiter, key string) bool {
	if l == nil || l.allow(key) {
		return false
	}
	w.Header().Set("Retry-After", "60")
	writeError(w, http.StatusTooManyRequests, "too many sign-in attempts; wait a minute and try again")
	return true
}
