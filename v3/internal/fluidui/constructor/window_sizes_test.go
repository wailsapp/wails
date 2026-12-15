package constructor

import (
	"encoding/json"
	"math"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestSetWindowSizeIsValidatedUndoableAndSerialized(t *testing.T) {
	d, err := NewDocument(viewdoc.NewProject())
	if err != nil {
		t.Fatal(err)
	}
	if err := d.SetWindowSize("main", "Resize window", 1280, 800); err != nil {
		t.Fatal(err)
	}
	if got := d.CurrentWindow(); got.Width != 1280 || got.Height != 800 || !d.Dirty() {
		t.Fatalf("window size was not applied: %+v dirty=%v", got, d.Dirty())
	}
	data, err := json.Marshal(d.Project)
	if err != nil {
		t.Fatal(err)
	}
	var restored viewdoc.Project
	if err := json.Unmarshal(data, &restored); err != nil {
		t.Fatal(err)
	}
	if restored.Windows[0].Width != 1280 || restored.Windows[0].Height != 800 {
		t.Fatalf("edited dimensions did not round-trip: %+v", restored.Windows[0])
	}
	if !d.Undo() || d.CurrentWindow().Width != 640 || d.CurrentWindow().Height != 540 || d.Dirty() {
		t.Fatal("undo did not restore the saved dimensions and clean state")
	}
	if !d.Redo() || d.CurrentWindow().Width != 1280 || d.CurrentWindow().Height != 800 || !d.Dirty() {
		t.Fatal("redo did not restore the edited dimensions and dirty state")
	}
	if err := d.SetWindowSize("main", "Invalid size", 0, 800); err == nil {
		t.Fatal("non-positive dimensions should be rejected")
	}
	if err := d.SetWindowSize("missing", "Invalid window", 800, 600); err == nil {
		t.Fatal("missing window should be rejected")
	}
	if d.CurrentWindow().Width != 1280 || d.CurrentWindow().Height != 800 {
		t.Fatal("invalid edits changed the current dimensions")
	}
}

func TestWindowSizePresetsAndRotationAreSingleUndoableEdits(t *testing.T) {
	project := viewdoc.NewProject()
	second := &viewdoc.Window{ID: "secondary", Name: "Utility", Title: "Utility", Width: 440, Height: 300, Root: &viewdoc.Node{ID: "secondary-root", Type: "page"}}
	project.Windows = append(project.Windows, second)
	d, err := NewDocument(project)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.ApplyWindowSizePreset("main", "phone"); err != nil {
		t.Fatal(err)
	}
	if d.window("main").Width != 390 || d.window("main").Height != 844 {
		t.Fatal("phone preset was not applied")
	}
	if d.window("secondary").Width != 440 || d.window("secondary").Height != 300 {
		t.Fatal("preset changed a different window")
	}
	if windowSizePresetFor(844, 390) != "phone" {
		t.Fatal("rotated preset was not recognized")
	}
	if err := d.RotateWindow("main"); err != nil {
		t.Fatal(err)
	}
	if d.window("main").Width != 844 || d.window("main").Height != 390 {
		t.Fatal("rotation did not swap dimensions")
	}
	if !d.Undo() || d.window("main").Width != 390 || d.window("main").Height != 844 {
		t.Fatal("rotation was not one undoable edit")
	}
	if !d.Undo() || d.window("main").Width != 640 || d.window("main").Height != 540 {
		t.Fatal("preset was not one undoable edit")
	}
	if err := d.ApplyWindowSizePreset("main", "unknown"); err == nil {
		t.Fatal("unknown preset should be rejected")
	}
}

func TestWindowSizeInspectorEditsDimensionsAndViewportPresets(t *testing.T) {
	e := editorFixture(t)
	e.inspectorTab = "Project"
	e.inspectorDirty = true
	e.Tick()
	for _, id := range []string{"settings:window-width", "settings:window-height", "settings:window-preset", "settings:window-rotate"} {
		if _, ok := e.UI.Lookup(id); !ok {
			t.Fatalf("window editor control %s was not mounted: %s", id, e.Status)
		}
	}
	width, _ := e.UI.Bounds("settings:window-width")
	height, _ := e.UI.Bounds("settings:window-height")
	if width.X+width.W > height.X || width.Y != height.Y {
		t.Fatalf("dimension fields overlap or are not side-by-side: width=%+v height=%+v", width, height)
	}
	preset, _ := e.UI.Bounds("settings:window-preset")
	rotate, _ := e.UI.Bounds("settings:window-rotate")
	if preset.Y+preset.H > rotate.Y {
		t.Fatalf("preset and rotate controls overlap: preset=%+v rotate=%+v", preset, rotate)
	}
	change := func(id string, value any, typ fluidui.EventType) {
		t.Helper()
		widget, ok := e.UI.Lookup(id)
		if !ok {
			t.Fatalf("missing %s", id)
		}
		widget.OnEvent(fluidui.Event{Type: typ, ID: id, Value: value})
		e.Tick()
	}
	change("settings:window-width", "1280", fluidui.Change)
	if e.Document.CurrentWindow().Width != 1280 || !e.Document.Dirty() {
		t.Fatal("width field did not update the project")
	}
	change("settings:window-height", "0", fluidui.Change)
	if e.Document.CurrentWindow().Height != 540 || !strings.Contains(e.Status, "whole number") {
		t.Fatalf("invalid height was not rejected: window=%+v status=%q", e.Document.CurrentWindow(), e.Status)
	}
	change("settings:window-preset", "phone", fluidui.Change)
	if e.Document.CurrentWindow().Width != 390 || e.Document.CurrentWindow().Height != 844 {
		t.Fatal("preset selector did not update canvas dimensions")
	}
	e.Tick()
	if err := e.UI.Layout(e.bounds); err != nil {
		t.Fatal(err)
	}
	if b, _ := e.UI.Bounds(e.canvasRoot); math.Abs(b.W-390*e.zoom) > 1 {
		t.Fatalf("the page did not follow the selected window size: %v at zoom %v", b.W, e.zoom)
	}
	change("settings:window-rotate", nil, fluidui.Click)
	if e.Document.CurrentWindow().Width != 844 || e.Document.CurrentWindow().Height != 390 {
		t.Fatal("rotate button did not update canvas dimensions")
	}
}
