package automation

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestOnlyTheTokenGetsThrough(t *testing.T) {
	reached := 0
	guarded := RequireToken(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { reached++ }), "secret")
	for _, header := range []string{"", "secret", "Bearer wrong", "Bearer secret2", "bearer secret"} {
		r := httptest.NewRequest(http.MethodPost, "/mcp", nil)
		if header != "" {
			r.Header.Set("Authorization", header)
		}
		w := httptest.NewRecorder()
		guarded.ServeHTTP(w, r)
		if w.Code != http.StatusUnauthorized {
			t.Errorf("%q got %d", header, w.Code)
		}
	}
	if reached != 0 {
		t.Fatalf("reached %d times", reached)
	}
	r := httptest.NewRequest(http.MethodPost, "/mcp", nil)
	r.Header.Set("Authorization", "Bearer secret")
	guarded.ServeHTTP(httptest.NewRecorder(), r)
	if reached != 1 {
		t.Fatal("the token did not get through")
	}
}
