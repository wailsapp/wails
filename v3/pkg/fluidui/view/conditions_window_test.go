package view

import (
	"testing"
	"testing/fstest"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// watchingView watches its own window and another view's, by the names open: gives
// them: app for app.view.json, settings for settings.view.json beside it.
const watchingView = `{
  "version": 1, "requires": ["wails.native-views/1"], "name": "App",
  "windows": [{"id": "main", "name": "App", "width": 400, "height": 300,
    "root": {"id": "page", "type": "page", "children": [
      {"id": "here", "type": "text", "props": {"text": "Here", "visibleWhen": {"window": "app", "open": true}}},
      {"id": "tip", "type": "text", "props": {"text": "Settings are open", "visibleWhen": {"window": "settings", "open": true}}},
      {"id": "main-named", "type": "text", "props": {"text": "Main", "visibleWhen": {"window": "main", "open": true}}}
    ]}}]}`

// TestAWindowConditionNamesAViewAsOpenDoes: a running view's window conditions name
// views as open: does, so one watching settings follows settings.view.json's window,
// and the window's own ID, main in every view file, names no view.
func TestAWindowConditionNamesAViewAsOpenDoes(t *testing.T) {
	files := fstest.MapFS{
		"app.view.json":      {Data: []byte(watchingView)},
		"settings.view.json": {Data: []byte(rememberingView)},
	}
	bindings := NewBindings()
	app, err := LoadView(files, "app.view.json", bindings)
	if err != nil {
		t.Fatal(err)
	}
	native := mountedView(t, app)
	native.UI.Flush()
	shown := func(id string) bool { return native.UI.Visible(viewdoc.WidgetID(id)) }
	if !shown("here") || shown("tip") || shown("main-named") {
		t.Fatalf("at first: here %v, tip %v, main %v; want only here", shown("here"), shown("tip"), shown("main-named"))
	}
	done := make(chan struct{})
	bindings.track("settings.view.json", &application.WebviewWindow{}, done)
	native.UI.Flush() // works the conditions out
	native.UI.Flush() // and shows what they give
	if !shown("tip") {
		t.Errorf("settings' window is open, and the note of it does not show")
	}
	close(done)
	for i := 0; i < 1000 && bindings.tracked("settings.view.json") != nil; i++ {
		time.Sleep(time.Millisecond)
	}
	native.UI.Flush()
	native.UI.Flush()
	if shown("tip") {
		t.Errorf("settings' window closed, and the note of it still shows")
	}
}
