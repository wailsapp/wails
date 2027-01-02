package application

import (
	"bytes"
	"testing"
	"testing/fstest"

	"github.com/wailsapp/wails/v3/internal/assetserver/assethttp"
)

type fsTestResponseWriter struct {
	header assethttp.Header
	code   int
	body   bytes.Buffer
}

func (w *fsTestResponseWriter) Header() assethttp.Header {
	if w.header == nil {
		w.header = make(assethttp.Header)
	}
	return w.header
}

func (w *fsTestResponseWriter) WriteHeader(code int)        { w.code = code }
func (w *fsTestResponseWriter) Write(p []byte) (int, error) { return w.body.Write(p) }

func TestAssetOptionsFS(t *testing.T) {
	assets := fstest.MapFS{
		"dist/index.html": {Data: []byte("<html>hello fs</html>")},
		"dist/app.js":     {Data: []byte("console.log('hi')")},
	}

	opts := AssetOptions{FS: assets}
	handler := opts.resolveHandler()
	if handler == nil {
		t.Fatal("resolveHandler returned nil for AssetOptions{FS: assets}")
	}

	req, err := assethttp.NewRequest(assethttp.MethodGet, "/app.js", nil)
	if err != nil {
		t.Fatal(err)
	}
	rw := &fsTestResponseWriter{}
	handler.ServeAsset(rw, req)

	if rw.code != assethttp.StatusOK {
		t.Fatalf("status = %d, want 200", rw.code)
	}
	if rw.body.String() != "console.log('hi')" {
		t.Fatalf("body = %q, want console.log('hi')", rw.body.String())
	}
}
