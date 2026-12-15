package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/automation"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const liveProjectView = `{
  "version": 1,
  "requires": ["wails.native-views/1"],
  "name": "Home",
  "theme": {"family": "borealis", "mode": "light"},
  "windows": [{
    "id": "main", "name": "Home", "title": "Home", "width": 560, "height": 420,
    "root": {"id": "content", "type": "page", "props": {"padding": "32px", "gap": "16px"}, "children": [
      {"id": "title", "type": "heading", "props": {"text": "Home", "level": 2}}
    ]}
  }]
}`

const liveProjectConfig = `version: '3'
native: true

info:
  companyName: "Acme" # The name of the company
  productName: "Notes Desktop" # The name of the application
  productIdentifier: "com.acme.notes" # The unique product identifier
  description: "Keeps notes" # The application description
  version: "1.2.3" # The application version

dev_mode:
  root_path: .
`

// reveal scrolls the Inspector until a control is on screen.
func (a *constructorLive) reveal(id string) fluidui.WidgetInfo {
	a.t.Helper()
	panel := a.widget(a.inspect(), "editor:inspector")
	bottom := panel.Bounds.Y + 400
	for range 40 {
		w := a.widget(a.settled(), id)
		if w.Bounds.Y > 60 && w.Bounds.Y+w.Bounds.H < 880 {
			return w
		}
		a.input(automation.InputEvent{Type: "scroll", X: panel.Bounds.X + 60, Y: bottom, DeltaY: 200})
	}
	a.t.Fatalf("%s never came into view", id)
	return fluidui.WidgetInfo{}
}

// TestLiveProjectTab goes through the Project tab as a person would, with the real
// wails3 writing the files. Set FLUIDUI_CONSTRUCTOR_LIVE and FLUIDUI_CONSTRUCTOR_WAILS3 to built
// binaries; FLUIDUI_CONSTRUCTOR_ARTIFACTS retains the screenshots.
func TestLiveProjectTab(t *testing.T) {
	wails3 := liveWails3Path()
	if wails3 == "" {
		t.Skip("set FLUIDUI_CONSTRUCTOR_WAILS3 to an absolute wails3 binary path")
	}
	t.Setenv("PATH", filepath.Dir(wails3)+string(os.PathListSeparator)+os.Getenv("PATH"))
	limit := liveLimit
	liveLimit = 3 * time.Minute
	t.Cleanup(func() { liveLimit = limit })
	root := t.TempDir()
	views, build := filepath.Join(root, "views"), filepath.Join(root, "build")
	for _, folder := range []string{views, build} {
		if err := os.Mkdir(folder, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	view := filepath.Join(views, "home.view.json")
	if err := os.WriteFile(view, []byte(liveProjectView), 0o644); err != nil {
		t.Fatal(err)
	}
	config := filepath.Join(build, "config.yml")
	if err := os.WriteFile(config, []byte(liveProjectConfig), 0o644); err != nil {
		t.Fatal(err)
	}
	app := launchProject(t, view, "--width=1440", "--height=900")

	// A startup hook, by the same gesture as a button's click.
	x, y := app.rightClick("design-hit:content")
	app.screenshot("page-menu.png")
	app.menuRow(x, y, 0, 0)
	app.waitQuickOpen()
	app.screenshot("on-load.png")
	app.input(automation.InputEvent{Type: "key", Key: "enter"})
	app.waitQuickClosed()
	waitForText(t, filepath.Join(views, "home.go"), "func (m *Home) Load() error {")
	waitForText(t, view, `"load": "home.load"`)

	// The identity comes from build/config.yml and goes back there.
	app.showStage("deploy")
	state := app.waitFor(func(s []fluidui.WidgetInfo) bool {
		return findConstructorWidget(s, "settings:productName").Text == "Notes Desktop"
	})
	for id, want := range map[string]string{"settings:companyName": "Acme", "settings:productIdentifier": "com.acme.notes", "settings:version": "1.2.3"} {
		if got := app.widget(state, id).Text; got != want {
			t.Errorf("%s shows %q", id, got)
		}
	}
	app.screenshot("deploy-identity.png")
	app.typeInto(app.widget(state, "settings:version"), "2.0.0")
	app.click(app.widget(app.inspect(), "settings:companyName"))
	text := waitForText(t, config, `version: "2.0.0" # The application version`)
	if got := strings.Replace(text, `"2.0.0"`, `"1.2.3"`, 1); got != liveProjectConfig {
		t.Fatalf("more of the file changed:\n%s", text)
	}
	app.showStage("design")
	app.click(app.widget(app.inspect(), "inspector:tab:Project"))

	// New component asks what to call it, opens it for editing, and it joins the Library.
	app.click(app.reveal("settings:new-component"))
	app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "wizard:dialog").Open })
	app.settled()
	app.click(app.widget(app.inspect(), "wizard:next"))
	app.typeInto(app.widget(app.waitFor(func(s []fluidui.WidgetInfo) bool { return hasWidget(s, "wizard:name") }), "wizard:name"), "stat-tile")
	app.screenshot("new-component.png")
	app.click(app.widget(app.inspect(), "wizard:next"))
	state = app.waitFor(func(s []fluidui.WidgetInfo) bool { return hasWidget(s, "component:save") })
	app.settled()
	app.screenshot("component-panel.png")
	component := filepath.Join(views, "components", "stat-tile.component.json")
	app.click(app.widget(state, "component:save"))
	waitForText(t, component, `"version": 1`)
	app.click(app.widget(app.inspect(), "component:close"))
	app.waitFor(func(s []fluidui.WidgetInfo) bool { return !hasWidget(s, "component:save") })
	app.showStage("design")
	app.click(app.widget(app.inspect(), "inspector:tab:Project"))
	app.waitFor(func(s []fluidui.WidgetInfo) bool {
		return findConstructorWidget(s, "settings:edit:stat-tile.component.json").ID != ""
	})

	// New theme, then choosing it restyles the design.
	app.click(app.reveal("settings:new-theme"))
	app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "editor:add-file-dialog").Open })
	app.settled()
	app.input(automation.InputEvent{Type: "text", Text: "brand"})
	app.input(automation.InputEvent{Type: "key", Key: "enter"})
	app.waitFor(func(s []fluidui.WidgetInfo) bool {
		return strings.Contains(findConstructorWidget(s, "file:source").Text, "australis")
	})
	app.click(app.widget(app.inspect(), "file:close"))
	app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "file:source").ID == "" })
	app.click(app.reveal("settings:family"))
	app.input(automation.InputEvent{Type: "key", Key: "end"}, automation.InputEvent{Type: "key", Key: "enter"})
	app.settled()
	app.screenshot("brand-look.png")

	// New view switches to it, with a Go type behind it.
	app.click(app.widget(app.inspect(), "editor:save"))
	waitForText(t, view, `"family": "brand"`)
	app.click(app.reveal("settings:new-view"))
	app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "editor:add-file-dialog").Open })
	app.settled()
	app.input(automation.InputEvent{Type: "text", Text: "settings"})
	app.input(automation.InputEvent{Type: "key", Key: "enter"})
	waitForText(t, filepath.Join(views, "settings.go"), "type Settings struct")
	app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "design:title").Text == "Settings" })
	app.settled()
	app.screenshot("new-view.png")
}
