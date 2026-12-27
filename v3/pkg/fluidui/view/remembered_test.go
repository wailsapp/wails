package view

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

const rememberingView = `{
  "version": 1, "requires": ["wails.native-views/1"], "name": "Settings",
  "windows": [{"id": "main", "name": "Settings", "width": 400, "height": 300,
    "root": {"id": "page", "type": "page", "children": [
      {"id": "volume", "type": "slider", "props": {"label": "Volume", "remember": true}},
      {"id": "city", "type": "input", "props": {"label": "City", "remember": true}},
      {"id": "note", "type": "input", "props": {"label": "Note"}},
      {"id": "near", "type": "text", "props": {"text": "Near", "visibleWhen": {"node": "city", "value": "Cardiff"}}}
    ]}}]}`

// rememberIn has the views of a test keep their values in a folder of its own.
func rememberIn(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	was := rememberedFolder
	rememberedFolder = func() (string, error) { return dir, nil }
	t.Cleanup(func() {
		rememberedFolder = was
		rememberedStoresMu.Lock()
		delete(rememberedStores, filepath.Join(dir, rememberedFile))
		rememberedStoresMu.Unlock()
	})
	return dir
}

func forgetOpenStores(dir string) {
	rememberedStoresMu.Lock()
	delete(rememberedStores, filepath.Join(dir, rememberedFile))
	rememberedStoresMu.Unlock()
}

// TestARememberedValueOutlastsTheWindow: what a remembered slider and field hold is
// written once it stays put, and the next launch starts from it, conditions included.
func TestARememberedValueOutlastsTheWindow(t *testing.T) {
	dir := rememberIn(t)
	files := fstest.MapFS{"settings.view.json": {Data: []byte(rememberingView)}}
	first, err := LoadView(files, "settings.view.json", NewBindings())
	if err != nil {
		t.Fatal(err)
	}
	native := mountedView(t, first)
	if _, err := os.Stat(filepath.Join(dir, rememberedFile)); err == nil {
		t.Fatalf("opening the window wrote %s before anything changed", rememberedFile)
	}
	volume := first.control("volume")
	city := first.control("city")
	volume.Value, city.Text, first.control("note").Text = 70, "Cardiff", "not kept"
	native.UI.Flush()
	deadline := time.Now().Add(5 * time.Second)
	var kept map[string]map[string]any
	for {
		raw, err := os.ReadFile(filepath.Join(dir, rememberedFile))
		if err == nil && json.Unmarshal(raw, &kept) == nil && kept["settings.view.json"]["city"] == "Cardiff" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("%s holds %v, %v", rememberedFile, kept, err)
		}
		time.Sleep(50 * time.Millisecond)
	}
	if got := kept["settings.view.json"]; got["volume"] != 70. || len(got) != 2 {
		t.Errorf("kept %v, want the volume and the city only", got)
	}
	city.Text = "Newport"
	native.UI.Flush()
	first.dispose() // closing writes what is still waiting

	forgetOpenStores(dir) // as a new launch, which reads the file again
	again, err := LoadView(files, "settings.view.json", NewBindings())
	if err != nil {
		t.Fatal(err)
	}
	native = mountedView(t, again)
	native.UI.Flush()
	if got := again.control("volume").Value; got != 70 {
		t.Errorf("the next launch starts the volume at %v, want 70", got)
	}
	if got := again.control("city").Text; got != "Newport" {
		t.Errorf("the next launch starts the city at %q, want Newport, written as the window closed", got)
	}
	if got := again.control("note").Text; got != "" {
		t.Errorf("a field without remember starts at %q", got)
	}
	if native.UI.Visible(viewdoc.WidgetID("near")) {
		t.Errorf("Near shows for Newport")
	}
}
