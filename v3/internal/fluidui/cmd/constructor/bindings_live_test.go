package main

import (
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/automation"
	"github.com/wailsapp/wails/v3/internal/fluidui/constructor"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const liveBindingsView = `{
  "version": 1,
  "name": "Preferences",
  "theme": {"family": %q, "mode": %q},
  "windows": [{
    "id": "main", "name": "Preferences", "title": "Preferences", "width": 560, "height": 480,
    "root": {"id": "content", "type": "page", "props": {"padding": "32px", "gap": "16px"}, "children": [
      {"id": "title", "type": "heading", "props": {"text": "Preferences", "level": 2}},
      {"id": "plain", "type": "input", "props": {"label": "Display name", "placeholder": "Your name"}},
      {"id": "stale", "type": "input", "props": {"label": "Stale binding"}, "bindings": {"value": {"source": "preferences.removed", "mode": "twoWay"}}},
      {"id": "go", "type": "button", "props": {"label": "Save"}, "events": {"click": "preferences.removed"}}
    ]}
  }]
}`

const liveBindingsManifest = `{"version":1,"properties":[{"name":"preferences.dark","type":"bool"},{"name":"preferences.name","type":"string"},{"name":"preferences.status","type":"string"}],"actions":["preferences.open","preferences.save"]}`

// TestLiveBindings edits bindings with the real pointer and keyboard in each
// skin, then checks what reached the file. Set FLUIDUI_CONSTRUCTOR_LIVE to a built
// binary; FLUIDUI_CONSTRUCTOR_ARTIFACTS retains the screenshots.
func TestLiveBindings(t *testing.T) {
	for _, tc := range []struct {
		family, mode  string
		width, height int
	}{
		{"borealis", "light", 1440, 900},
		{"australis", "light", 1440, 900},
		{"borealis", "dark", 1100, 700},
		{"australis", "dark", 1100, 700},
	} {
		name := fmt.Sprintf("%s-%s-%dx%d", tc.family, tc.mode, tc.width, tc.height)
		t.Run(name, func(t *testing.T) {
			directory := t.TempDir()
			project := filepath.Join(directory, "preferences.view.json")
			view := fmt.Sprintf(liveBindingsView, tc.family, tc.mode)
			if err := os.WriteFile(project, []byte(view), 0600); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(directory, viewdoc.ViewManifestFile), []byte(liveBindingsManifest), 0600); err != nil {
				t.Fatal(err)
			}
			app := launchProject(t, project, "--width="+strconv.Itoa(tc.width), "--height="+strconv.Itoa(tc.height))

			app.click(app.widget(app.inspect(), "design-hit:plain"))
			app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "inspector:binding:value").ID != "" })
			source := app.revealInInspector("inspector:binding:value")
			app.screenshot(name + "-unbound.png")

			app.click(source)
			app.waitFor(func(s []fluidui.WidgetInfo) bool { return true })
			time.Sleep(250 * time.Millisecond) // let the menu finish opening for the capture
			app.screenshot(name + "-menu.png")
			app.input(automation.InputEvent{Type: "key", Key: "down"}, automation.InputEvent{Type: "key", Key: "down"}, automation.InputEvent{Type: "key", Key: "enter"})
			app.waitFor(func(s []fluidui.WidgetInfo) bool {
				return findConstructorWidget(s, "inspector:binding:value:mode").ID != ""
			})
			app.revealInInspector("inspector:binding:value:mode")
			app.screenshot(name + "-bound.png")

			app.click(app.widget(app.inspect(), "editor:save"))
			app.waitForFile(project, "plain", "bindings", `{"value":{"source":"preferences.status","mode":"twoWay"}}`)

			app.click(app.widget(app.inspect(), "design-hit:stale"))
			app.waitFor(func(s []fluidui.WidgetInfo) bool {
				return findConstructorWidget(s, "inspector:binding:value:issue:0").ID != ""
			})
			app.revealInInspector("inspector:binding:value:issue:0")
			app.screenshot(name + "-missing.png")

			app.click(app.widget(app.inspect(), "design-hit:go"))
			app.waitFor(func(s []fluidui.WidgetInfo) bool {
				return findConstructorWidget(s, "inspector:event:click:issue:0").ID != ""
			})
			app.revealInInspector("inspector:event:click:issue:0")
			app.screenshot(name + "-event.png")

			app.click(app.widget(app.inspect(), "editor:undo"))
			app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "editor:undo").Disabled })
			app.click(app.widget(app.inspect(), "editor:save"))
			app.waitForFile(project, "plain", "bindings", "")
			app.waitForFile(project, "stale", "bindings", `{"value":{"source":"preferences.removed","mode":"twoWay"}}`)
			app.waitForFile(project, "go", "events", `{"click":"preferences.removed"}`)
		})
	}
}

// revealInInspector scrolls the panel until the widget is on screen.
func (a *constructorLive) revealInInspector(id string) fluidui.WidgetInfo {
	a.t.Helper()
	const panelID = "editor:inspector-body"
	for range 60 {
		state := a.inspect()
		panel, w := a.widget(state, panelID), a.widget(state, id)
		if w.Bounds.Y >= panel.Bounds.Y && w.Bounds.Y+w.Bounds.H <= panel.Bounds.Y+panel.Bounds.H {
			return w
		}
		delta := 160.
		if w.Bounds.Y < panel.Bounds.Y {
			delta = -160
		}
		a.input(automation.InputEvent{Type: "scroll", X: panel.Bounds.X + panel.Bounds.W/2, Y: panel.Bounds.Y + panel.Bounds.H/2, DeltaY: delta})
		time.Sleep(40 * time.Millisecond)
	}
	a.t.Fatalf("could not scroll %s into view", id)
	return fluidui.WidgetInfo{}
}

// waitForFile waits for Save to write the exact field to the node.
func (a *constructorLive) waitForFile(project, node, field, want string) {
	a.t.Helper()
	got := ""
	for deadline := time.Now().Add(4 * time.Second); time.Now().Before(deadline); time.Sleep(30 * time.Millisecond) {
		doc, err := constructor.Load(project)
		if err != nil {
			continue
		}
		if got = compactField(doc, node, field); got == want {
			return
		}
	}
	a.t.Fatalf("%s %s in file = %s, want %s", node, field, got, want)
}

func compactField(doc *constructor.Document, node, field string) string {
	n := doc.Node(node)
	if n == nil {
		return ""
	}
	return string(n.Extra[field])
}
