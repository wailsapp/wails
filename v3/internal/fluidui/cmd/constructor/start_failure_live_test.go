package main

import (
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// realWails3 is the wails3 that TestLiveStart runs, for what a stand-in cannot show.
func realWails3(t *testing.T) string {
	t.Helper()
	wails3 := liveWails3Path()
	if wails3 == "" {
		t.Skip("set FLUIDUI_CONSTRUCTOR_WAILS3 to an absolute wails3 path")
	}
	return wails3
}

func (a *liveStart) openNewProject() []fluidui.WidgetInfo {
	a.t.Helper()
	state := a.waitFor(func(s []fluidui.WidgetInfo) bool { return hasWidget(s, "editor:start-use") })
	a.click(a.widget(state, "editor:start-use"))
	return a.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "editor:new-project-dialog").Open })
}

// TestLiveStartRefusesNamesGoCannotBuild types a name that used to enable Create
// and then fail.
func TestLiveStartRefusesNamesGoCannotBuild(t *testing.T) {
	app := launchStart(t, realWails3(t))
	state := app.openNewProject()
	app.typeInto(app.widget(state, "editor:new-name"), "go")
	state = app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "editor:new-create").Disabled })
	if got := app.widget(state, "editor:new-problem").Text; !strings.Contains(got, "Go keeps the name") {
		t.Fatalf("problem = %q", got)
	}
	app.settled()
	app.screenshot("new-project-go.png")
	app.typeInto(app.widget(state, "editor:new-name"), "go-app")
	app.waitFor(func(s []fluidui.WidgetInfo) bool { return !findConstructorWidget(s, "editor:new-create").Disabled })
}

// TestLiveStartExplainsAFolderItCannotUse creates a project with the real wails3
// in a folder that refuses it. The dialog gets a sentence and keeps Retry.
func TestLiveStartExplainsAFolderItCannotUse(t *testing.T) {
	app := launchStart(t, realWails3(t))
	refuseWrites(t, app.projects)
	state := app.openNewProject()
	app.typeInto(app.widget(state, "editor:new-name"), "hello")
	state = app.waitFor(func(s []fluidui.WidgetInfo) bool { return !findConstructorWidget(s, "editor:new-create").Disabled })
	app.click(app.widget(state, "editor:new-create"))
	state = app.waitFor(func(s []fluidui.WidgetInfo) bool { return hasWidget(s, "editor:new-retry") })
	output := app.widget(state, "editor:new-output").Text
	if !strings.Contains(output, "you do not have permission to use") {
		t.Fatalf("output = %q", output)
	}
	for _, raw := range []string{"panic", "goroutine", "exit status"} {
		if strings.Contains(output, raw) {
			t.Fatalf("the dialog shows %q:\n%s", raw, output)
		}
	}
	app.settled()
	app.screenshot("new-project-denied.png")
}
