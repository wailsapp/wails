//go:build cef && !server && (darwin || windows || linux)

package application

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWindowHTMLIsServedToItsWindow(t *testing.T) {
	previous := cefWindowRegistry
	t.Cleanup(func() { cefWindowRegistry = previous })
	cefWindowRegistry = map[uint]*cefWebviewWindow{
		7: {cefPage: cefPage{html: "<p>seven</p>"}},
		8: {cefPage: cefPage{html: "<p>eight</p>"}},
	}

	tests := []struct {
		target string
		served bool
		status int
		body   string
	}{
		{cefHTMLAddress(7), true, http.StatusOK, "<p>seven</p>"},
		{cefHTMLAddress(8), true, http.StatusOK, "<p>eight</p>"},
		{cefHTMLAddress(9), true, http.StatusNotFound, ""},
		{"/?" + cefHTMLQuery + "=x", true, http.StatusNotFound, ""},
		{"/", false, 0, ""},
		{"/page?" + cefHTMLQuery + "=7", false, 0, ""},
	}
	for _, test := range tests {
		rw := httptest.NewRecorder()
		served := serveCefHTML(rw, httptest.NewRequest(http.MethodGet, test.target, nil))
		if served != test.served {
			t.Errorf("%s: served %v, want %v", test.target, served, test.served)
			continue
		}
		if served && (rw.Code != test.status || test.body != "" && rw.Body.String() != test.body) {
			t.Errorf("%s: got %d %q, want %d %q", test.target, rw.Code, rw.Body, test.status, test.body)
		}
	}
}

func TestStyleScriptKeepsTheCSSAString(t *testing.T) {
	js := cefStyleJS("a::after{content:\"it's\"}\n</script>")
	if !strings.Contains(js, `"a::after{content:\"it's\"}\n\u003c/script\u003e"`) {
		t.Errorf("the CSS is not one quoted string: %s", js)
	}
}
