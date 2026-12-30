//go:build linux && !android && !gtk3 && (purego || fluidui) && !server

package window_test

import (
	"bytes"
	"os"
	"os/exec"
	"testing"
	"testing/fstest"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui/view"
)

// Views are drawn with GTK. With this backend WebKitGTK is loaded by the first web view,
// so opening a window of views must not bring it in.
func TestAWindowOfViewsLoadsNoWebKit(t *testing.T) {
	const marker = "WAILS_VIEWS_WEBKIT_TEST_CHILD"
	if os.Getenv(marker) == "" {
		child := exec.Command(os.Args[0], "-test.run=^TestAWindowOfViewsLoadsNoWebKit$", "-test.count=1")
		child.Env = append(os.Environ(), marker+"=1")
		if output, err := child.CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, output)
		}
		return
	}
	const page = `{"version": 1, "requires": ["wails.native-views/1"], "name": "Page",
  "windows": [{"id": "main", "name": "Page", "title": "Page", "width": 320, "height": 240,
    "root": {"id": "page", "type": "page", "children": [{"id": "title", "type": "heading", "props": {"text": "Hello"}}]}}]}`
	loaded, err := view.LoadView(fstest.MapFS{"page.view.json": {Data: []byte(page)}}, "page.view.json", nil)
	if err != nil {
		t.Fatal(err)
	}
	app := application.New(application.Options{Name: "views"})
	if _, err := view.Content(loaded).NewWindow(app, application.WebviewWindowOptions{}); err != nil {
		t.Fatal(err)
	}
	libraries, err := os.ReadFile("/proc/self/maps")
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(libraries, []byte("libwebkitgtk")) {
		t.Fatal("a window of views loaded WebKitGTK")
	}
}
