package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const liveMain = `package main

import "example.com/notes/views"

func main() {
	_ = views.Notes{}
}
`

// TestLiveOpenFileReachesTheWholeProject has the panel on a model and an error in
// main.go, with no editor on the system: Open file moves the panel there, and what
// is saved there is checked as main.go, not as the views package.
func TestLiveOpenFileReachesTheWholeProject(t *testing.T) {
	wails3 := liveWails3Path()
	if wails3 == "" {
		t.Skip("set FLUIDUI_CONSTRUCTOR_WAILS3 to a built wails3")
	}
	useSmallScreen(t)
	t.Setenv("PATH", filepath.Dir(wails3)+string(os.PathListSeparator)+os.Getenv("PATH"))
	failingEditors(t)
	view, _ := liveCodeProject(t, "borealis", "light")
	main := filepath.Join(filepath.Dir(filepath.Dir(view)), "main.go")
	writeFile(t, main, []byte(liveMain))
	app := launchProject(t, view, "--width=1440", "--height=900", "--problem=./main.go:6:2: a problem to go to")
	app.showStage("test")
	app.waitFor(func(s []fluidui.WidgetInfo) bool { return !findConstructorWidget(s, "editor:console-banner").Hidden })
	app.settled()
	app.openMethod()
	app.showStage("test")

	app.click(app.widget(app.inspect(), "editor:console-action"))
	state := app.waitLong(func(s []fluidui.WidgetInfo) bool { return strings.HasPrefix(panelText(s), "package main") })
	if title := app.widget(state, "code:title").Text; title != "main.go" {
		t.Fatalf("the panel is on %q", title)
	}
	app.settled()
	app.screenshot("open-file-main.png")

	app.typeText("var broken int = \"text\"\n")
	app.save()
	state = app.waitLonger(buildLimit, func(s []fluidui.WidgetInfo) bool {
		return strings.Contains(message(s), "Does not compile") && strings.Contains(message(s), "main.go")
	})
	app.settled()
	app.screenshot("main-does-not-compile.png")

	writeFile(t, main, []byte(liveMain))
	state = app.waitLonger(buildLimit, func(s []fluidui.WidgetInfo) bool {
		return message(s) == "" && findConstructorWidget(s, "editor:console-banner").Hidden
	})
	if console := app.console(state); strings.Contains(console, "a problem to go to") {
		t.Fatalf("the old error stayed in the Console:\n%s", console)
	}
}

// TestLiveEmptyFormShowsWhereToDrop drops into the area, which is all an empty form has.
func TestLiveEmptyFormShowsWhereToDrop(t *testing.T) {
	app := launchConstructor(t)
	app.searchLibrary("form")
	state := app.settled()
	page := app.widget(state, "design-hit:page")
	app.drag(app.widget(state, "palette:form").Bounds, page.Bounds.X+page.Bounds.W/2, page.Bounds.Y+page.Bounds.H-14)
	state = app.waitFor(func(s []fluidui.WidgetInfo) bool {
		return findConstructorWidget(s, "design:form_1::drop-area").ID != ""
	})
	app.settled()
	app.screenshot("empty-form.png")
	area := app.widget(state, "design:form_1::drop-area")
	if area.Bounds.W < 100 || area.Bounds.H < 30 {
		t.Fatalf("the area is %+v", area.Bounds)
	}
	app.searchLibrary("input")
	state = app.settled()
	area = app.widget(state, "design:form_1::drop-area")
	app.drag(app.widget(state, "palette:input").Bounds, area.Bounds.X+area.Bounds.W/2, area.Bounds.Y+area.Bounds.H/2)
	state = app.waitFor(func(s []fluidui.WidgetInfo) bool {
		return strings.HasPrefix(findConstructorWidget(s, "design:input_1").Parent, "design:form_1")
	})
	if hasWidget(state, "design:form_1::drop-area") {
		t.Fatal("the area stayed once the form had something in it")
	}
}

// TestLiveOpensTheBuiltApp builds a project and runs the result from the Console.
func TestLiveOpensTheBuiltApp(t *testing.T) {
	wails3 := liveWails3Path()
	if wails3 == "" {
		t.Skip("set FLUIDUI_CONSTRUCTOR_WAILS3 to a built wails3")
	}
	useSmallScreen(t)
	root := newLiveProject(t, wails3)
	app := launchProject(t, filepath.Join(root, "views", "preferences.view.json"), liveWindow(wails3)...)
	app.settled()
	app.showStage("deploy")
	app.click(app.widget(app.inspect(), "editor:build-app"))
	app.waitResult("Built ")
	open := app.widget(app.settled(), "editor:console-open")
	if open.Hidden || open.Text != "Open built app" {
		t.Fatalf("no way to run it: %+v", open)
	}
	app.click(open)
	t.Cleanup(func() { stopProcess("liverun") })
	app.settled()
	t.Logf("after Open built app, status %q", findConstructorWidget(app.inspect(), "editor:status").Text)
	deadline := time.Now().Add(30 * time.Second)
	for !processRunning("liverun") {
		if time.Now().After(deadline) {
			t.Fatalf("the built app is not running; Console %q", app.console(app.inspect()))
		}
		time.Sleep(200 * time.Millisecond)
	}
	app.settled()
	app.screenshot("opened-built-app.png")
}
