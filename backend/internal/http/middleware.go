package http

import (
	"encoding/json"
	"net/http"
	"strings"

	"raasta/internal/auth"
)

// TokenVerifier is satisfied by *auth.AuthService.
type TokenVerifier interface {
	Verify(token string) (auth.Claims, error)
}

// RequireAuth demands a valid bearer token; if roles are given the caller must hold one.
func RequireAuth(v TokenVerifier, roles ...auth.Role) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := r.Header.Get("Authorization")
			tok, ok := strings.CutPrefix(h, "Bearer ")
			if !ok || strings.TrimSpace(tok) == "" {
				writeError(w, http.StatusUnauthorized, "missing bearer token")
				return
			}
			claims, err := v.Verify(strings.TrimSpace(tok))
			if err != nil {
				writeError(w, http.StatusUnauthorized, "invalid token")
				return
			}
			if len(roles) > 0 {
				allowed := false
				for _, role := range roles {
					// Admin is a supervisor: everything a dispatcher may do, it may do.
					if claims.Role == role || (claims.Role == auth.RoleAdmin && role == auth.RoleDispatcher) {
						allowed = true
						break
					}
				}
				if !allowed {
					writeError(w, http.StatusForbidden, "insufficient role")
					return
				}
			}
			next.ServeHTTP(w, r.WithContext(auth.WithClaims(r.Context(), claims)))
		})
	}
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}
