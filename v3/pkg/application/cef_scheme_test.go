//go:build cef && !server && (darwin || windows || linux)

package application

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

// An empty value is legal, and the pairs after it must stay in step.
func TestHeadersKeepEmptyValues(t *testing.T) {
	flat := flattenCefHeaders(http.Header{"X-Empty": {""}})
	if flat != "X-Empty\n\n" {
		t.Errorf("an empty value was encoded as %q", flat)
	}
	if flat := flattenCefHeaders(http.Header{"X-Bad": {"a\nb", "a\x00b"}}); flat != "" {
		t.Errorf("a value that would corrupt the list was let through: %q", flat)
	}
	flat = flattenCefHeaders(http.Header{"Link": {"a", "b"}})
	if flat != "Link\na\nLink\nb\n" {
		t.Errorf("a header with two values was encoded as %q", flat)
	}
}

func TestRequestKeepsItsPathAndHeaders(t *testing.T) {
	req, err := newCefRequest(context.Background(), "POST", "wails://localhost/a%3Fb%20100%25/c?q=1%262#f",
		"X-Empty\n\nX-Wails-Window-Name\nmain\n", []byte("body"))
	if err != nil {
		t.Fatal(err)
	}
	if req.URL.Path != "/a?b 100%/c" || req.URL.RawQuery != "q=1%262" {
		t.Errorf("the path is %q and the query %q", req.URL.Path, req.URL.RawQuery)
	}
	if !strings.HasPrefix(req.RequestURI, "/a%3Fb%20100%25/c?") {
		t.Errorf("the request URI is %q", req.RequestURI)
	}
	if v, ok := req.Header["X-Empty"]; !ok || v[0] != "" || req.Header.Get("x-wails-window-name") != "main" {
		t.Errorf("the headers are %v", req.Header)
	}
	if body, _ := io.ReadAll(req.Body); string(body) != "body" || req.ContentLength != 4 {
		t.Errorf("the body is %q with length %d", body, req.ContentLength)
	}

	req, err = newCefRequest(context.Background(), "", "wails://localhost", "", nil)
	if err != nil || req.URL.Path != "/" || req.Method != http.MethodGet {
		t.Errorf("a bare URL gave %v, %v", req, err)
	}
}
