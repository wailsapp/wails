package automation

import (
	"crypto/subtle"
	"net/http"
)

// RequireToken lets through only requests that carry the token as a bearer credential.
// Loopback alone keeps other computers out, but not other programs on this one.
func RequireToken(next http.Handler, token string) http.Handler {
	want := []byte("Bearer " + token)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), want) != 1 {
			w.Header().Set("WWW-Authenticate", "Bearer")
			http.Error(w, "this server needs the token Constructor shows", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}
