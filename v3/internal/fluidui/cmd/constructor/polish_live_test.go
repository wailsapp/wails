package main

import (
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/automation"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

var frontName = regexp.MustCompile(`"([^"]+)"`)

// frontApplication names the frontmost application, on macOS, with no permission asked.
func frontApplication(t *testing.T) string {
	t.Helper()
	front, err := exec.Command("lsappinfo", "front").Output()
	if err != nil {
		t.Fatal(err)
	}
	info, err := exec.Command("lsappinfo", "info", "-only", "name", strings.TrimSpace(string(front))).Output()
	if err != nil {
		t.Fatal(err)
	}
	if match := frontName.FindStringSubmatch(string(info)); match != nil {
		return match[1]
	}
	return ""
}

func waitForFront(t *testing.T, name string) {
	t.Helper()
	deadline := time.Now().Add(8 * time.Second)
	for frontApplication(t) != name {
		if time.Now().After(deadline) {
			t.Fatalf("%q is in front, not %q", frontApplication(t), name)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// TestLiveShowAppAndLaterRuns: a Run leaves focus where it is, the first as much as a
// later one, Show app brings the window forward, and Package lists what it made. macOS
// is the only place frontmost can be read without a window manager's help, and a Mac
// at its login window has nothing in front to read, so that part then only checks
// that the application answers.
func TestLiveShowAppAndLaterRuns(t *testing.T) {
	wails3 := liveWails3Path()
	if wails3 == "" {
		t.Skip("set FLUIDUI_CONSTRUCTOR_WAILS3 to an absolute wails3 binary path")
	}
	if runtime.GOOS != "darwin" {
		t.Skip("reads the frontmost application with lsappinfo")
	}
	useSmallScreen(t)
	root := newLiveProject(t, wails3)
	app := launchProject(t, filepath.Join(root, "views", "preferences.view.json"), liveWindow(wails3)...)
	t.Cleanup(func() { stopProcess(builtDevApp) })

	desktop := frontApplication(t) != "loginwindow"
	toFinder := func() {
		if desktop {
			if err := exec.Command("open", "-a", "Finder").Run(); err != nil {
				t.Fatal(err)
			}
			waitForFront(t, "Finder")
		}
	}
	app.settled() // Constructor is in front by now, and stays where toFinder puts it
	app.showStage("test")
	toFinder()
	running := app.run()
	time.Sleep(1500 * time.Millisecond)
	if got := frontApplication(t); desktop && got != "Finder" {
		t.Fatalf("the first Run took focus for %q", got)
	}
	state := app.settled()
	show := app.widget(state, "editor:show-app")
	if show.Hidden {
		t.Fatal("no Show app while the app runs")
	}
	app.click(show)
	if desktop {
		waitForFront(t, builtDevApp)
	}
	if err := raiseApplication(running.address); err != nil {
		t.Fatalf("the application did not answer: %v", err)
	}
	app.screenshot("show-app.png")

	app.click(app.widget(app.inspect(), "editor:stop-app"))
	app.waitRunnable()
	toFinder()
	app.run()
	time.Sleep(1500 * time.Millisecond)
	if got := frontApplication(t); desktop && got != "Finder" {
		t.Fatalf("a later Run took focus for %q", got)
	}
	app.click(app.widget(app.inspect(), "editor:stop-app"))
	app.waitRunnable()

	app.showStage("deploy")
	app.click(app.widget(app.inspect(), "deploy:package-app"))
	state = app.waitResult("Packaged ")
	app.screenshot("packaged.png")
	var names []string
	for _, w := range state {
		if strings.HasSuffix(w.ID, ":name") && strings.HasPrefix(w.ID, "editor:console-made:rows:") && !w.Hidden {
			names = append(names, w.Text)
		}
	}
	if !slices.Contains(names, "liverun.app") {
		t.Fatalf("listed %v, banner %q", names, findConstructorWidget(state, "editor:console-banner").Text)
	}
	if names[0] != "liverun.app" {
		t.Fatalf("listed %v", names)
	}
	if strings.Contains(strings.Join(names, " "), "-dev") {
		t.Fatalf("a development binary is listed: %v", names)
	}
}

// TestLiveCodeStage goes to the Code stage, which opens the view's Go with room to work,
// and reaches main.go from its list, with the real wails3.
func TestLiveCodeStage(t *testing.T) {
	wails3 := liveWails3Path()
	if wails3 == "" {
		t.Skip("set FLUIDUI_CONSTRUCTOR_WAILS3 to an absolute wails3 binary path")
	}
	useSmallScreen(t)
	root := newLiveProject(t, wails3)
	app := launchProject(t, filepath.Join(root, "views", "preferences.view.json"), liveWindow(wails3)...)
	app.settled()
	app.showStage("code")
	state := app.waitFor(func(s []fluidui.WidgetInfo) bool {
		return hasWidget(s, "code:source") && findConstructorWidget(s, "files:tree::rows").Bounds.H > 24
	})
	if source := app.widget(state, "code:source").Bounds; source.H < 300 {
		t.Fatalf("the editor is %v high", source.H)
	}
	app.screenshot("code-stage.png")
	// The tree paints its rows itself, folders first, so main.go is reached with the keys:
	// from the last row, wails.yaml, README.md and then main.go are the three at the end.
	rows := app.widget(state, "files:tree::rows").Bounds
	app.input(automation.InputEvent{Type: "click", X: rows.X + rows.W/2, Y: rows.Y + 12})
	app.input(automation.InputEvent{Type: "key", Key: "end"}, automation.InputEvent{Type: "key", Key: "up"}, automation.InputEvent{Type: "key", Key: "up"}, automation.InputEvent{Type: "key", Key: "enter"})
	app.waitFor(func(s []fluidui.WidgetInfo) bool {
		return strings.Contains(findConstructorWidget(s, "code:source").Text, "package main")
	})
	app.screenshot("code-main-go.png")
}
