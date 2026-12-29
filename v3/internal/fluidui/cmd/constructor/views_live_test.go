package main

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/automation"
	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// TestLiveSwitchesViews uses the header dropdown as a person would.
func TestLiveSwitchesViews(t *testing.T) {
	directory := t.TempDir()
	for name, title := range map[string]string{"billing": "Billing", "preferences": "Preferences"} {
		path := filepath.Join(directory, name+viewdoc.ViewFileSuffix)
		if err := os.WriteFile(path, []byte(fmt.Sprintf(liveCloseView, title)), 0600); err != nil {
			t.Fatal(err)
		}
	}
	app := launchProject(t, filepath.Join(directory, "billing"+viewdoc.ViewFileSuffix), "--width=1440", "--height=900")
	titled := func(title string) func([]fluidui.WidgetInfo) bool {
		return func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "design:title").Text == title }
	}
	state := app.waitFor(titled("Billing"))
	pick := func() {
		t.Helper()
		app.click(app.widget(app.inspect(), "editor:window"))
		app.input(automation.InputEvent{Type: "key", Key: "end"}, automation.InputEvent{Type: "key", Key: "enter"})
	}
	pick()
	state = app.waitFor(titled("Preferences"))

	// Unsaved work is asked about, here as anywhere.
	app.click(app.widget(state, "design:title"))
	state = app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "property:text").ID != "" })
	app.typeInto(app.widget(state, "property:text"), "Mine")
	app.waitFor(titled("Mine"))
	pick()
	state = app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "editor:dirty-dialog").Open })
	app.click(app.widget(state, "editor:dirty-cancel"))
	app.waitFor(func(s []fluidui.WidgetInfo) bool { return !findConstructorWidget(s, "editor:dirty-dialog").Open })
	app.waitFor(titled("Mine"))
	pick()
	state = app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "editor:dirty-dialog").Open })
	app.click(app.widget(state, "editor:dirty-discard"))
	app.waitFor(titled("Billing"))
}
