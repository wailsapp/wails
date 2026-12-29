package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const liveCloseView = `{
  "version": 1,
  "name": "Close",
  "windows": [{
    "id": "main", "name": "Close", "title": "Close", "width": 560, "height": 480,
    "root": {"id": "content", "type": "page", "children": [
      {"id": "title", "type": "heading", "props": {"text": %q, "level": 2}}
    ]}
  }]
}`

// liveClose opens a view with an unsaved edit and asks the window to close.
func liveClose(t *testing.T, name string) (*constructorLive, string) {
	t.Helper()
	project := filepath.Join(t.TempDir(), name+viewdoc.ViewFileSuffix)
	if err := os.WriteFile(project, []byte(fmt.Sprintf(liveCloseView, "Before")), 0600); err != nil {
		t.Fatal(err)
	}
	app := launchProject(t, project, "--width=1440", "--height=900")
	state := app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "design:title").ID != "" })
	app.click(app.widget(state, "design:title"))
	state = app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "property:text").ID != "" })
	app.typeInto(app.widget(state, "property:text"), "Mine")
	app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "design:title").Text == "Mine" })
	return app, project
}

func (a *constructorLive) askToClose() []fluidui.WidgetInfo {
	a.t.Helper()
	a.call("close_window", nil)
	return a.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "editor:dirty-dialog").Open })
}

func (a *constructorLive) waitForExit() {
	a.t.Helper()
	select {
	case err := <-a.exited:
		if err != nil {
			a.t.Fatalf("Constructor did not exit cleanly: %v", err)
		}
	case <-time.After(5 * time.Second):
		a.t.Fatal("the window did not close")
	}
}

func (a *constructorLive) stillRunning() {
	a.t.Helper()
	select {
	case err := <-a.exited:
		a.t.Fatalf("Constructor exited: %v", err)
	case <-time.After(1200 * time.Millisecond):
	}
}

// TestLiveCloseAsksAboutUnsavedWork drives the running editor's own pointer and
// keyboard. Set FLUIDUI_CONSTRUCTOR_LIVE to a built binary.
func TestLiveCloseAsksAboutUnsavedWork(t *testing.T) {
	contains := func(t *testing.T, path, text string) bool {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return strings.Contains(string(data), text)
	}
	t.Run("cancel keeps editing, discard closes", func(t *testing.T) {
		app, project := liveClose(t, "discard")
		state := app.askToClose()
		app.click(app.widget(state, "editor:dirty-cancel"))
		app.waitFor(func(s []fluidui.WidgetInfo) bool { return !findConstructorWidget(s, "editor:dirty-dialog").Open })
		app.stillRunning()
		state = app.askToClose()
		app.click(app.widget(state, "editor:dirty-discard"))
		app.waitForExit()
		if contains(t, project, "Mine") {
			t.Fatal("Discard saved the edit")
		}
	})
	t.Run("save writes and closes", func(t *testing.T) {
		app, project := liveClose(t, "save")
		state := app.askToClose()
		app.click(app.widget(state, "editor:dirty-save"))
		app.waitForExit()
		if !contains(t, project, "Mine") {
			t.Fatal("Save did not write the edit")
		}
	})
	t.Run("a conflict keeps both sides and the window", func(t *testing.T) {
		app, project := liveClose(t, "conflict")
		if err := os.WriteFile(project, []byte(fmt.Sprintf(liveCloseView, "Theirs")), 0600); err != nil {
			t.Fatal(err)
		}
		state := app.askToClose()
		app.click(app.widget(state, "editor:dirty-save"))
		state = app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "editor:disk-dialog").Open })
		if got := app.widget(state, "design:title").Text; got != "Mine" {
			t.Fatalf("the unsaved edit went: %q", got)
		}
		if !contains(t, project, "Theirs") {
			t.Fatal("the save replaced the other tool's change")
		}
		app.stillRunning()
		app.click(app.widget(app.inspect(), "editor:disk-replace"))
		app.waitFor(func(s []fluidui.WidgetInfo) bool { return !findConstructorWidget(s, "editor:disk-dialog").Open })
		app.stillRunning()
		if !contains(t, project, "Mine") {
			t.Fatal("Replace file did not write the edit")
		}
	})
}
