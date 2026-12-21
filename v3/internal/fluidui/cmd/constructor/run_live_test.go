package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/wailsapp/wails/v3/internal/devrun"
	"github.com/wailsapp/wails/v3/internal/fluidui/automation"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const (
	// buildLimit covers a first compile of the toolkit into the application.
	buildLimit = 4 * time.Minute
	brokenGo   = "\nfunc broken() { return title }\n"
	// liveQuitFile asks the application to exit, as an application does by itself.
	// The automation server has no such request of it.
	liveQuitFile = "quit-now"
	liveQuitGo   = `package main

import (
	"os"
	"time"
)

func init() {
	go func() {
		for {
			if os.Remove("` + liveQuitFile + `") == nil {
				os.Exit(0)
			}
			time.Sleep(50 * time.Millisecond)
		}
	}()
}
`
)

var automationAddress = regexp.MustCompile(`View automation: http://([0-9.:]+)/mcp`)

// TestLiveBuildMoment records a real Build for the line along the top bar.
func TestLiveBuildMoment(t *testing.T) {
	wails3 := liveWails3Path()
	if wails3 == "" {
		t.Skip("set FLUIDUI_CONSTRUCTOR_WAILS3 to an absolute wails3 binary path")
	}
	useSmallScreen(t) // for its limit: a first build can take minutes
	root := newLiveProject(t, wails3)
	app := launchProject(t, filepath.Join(root, "views", "preferences.view.json"), liveWindow(wails3)...)
	app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "editor:run-app").ID != "" })
	app.showStage("deploy")
	app.call("start_video", map[string]any{"fps": 30, "max_seconds": 60})
	app.click(app.widget(app.inspect(), "deploy:build-app"))
	app.waitResult("Built ")
	time.Sleep(1200 * time.Millisecond)
	app.saveVideo()
}

// TestLiveBuildFailureMoment records a Build that does not compile, for the same line in
// the colour that says so.
func TestLiveBuildFailureMoment(t *testing.T) {
	wails3 := liveWails3Path()
	if wails3 == "" {
		t.Skip("set FLUIDUI_CONSTRUCTOR_WAILS3 to an absolute wails3 binary path")
	}
	useSmallScreen(t) // for its limit: a first build can take minutes
	root := newLiveProject(t, wails3)
	source := filepath.Join(root, "views", "preferences.go")
	original, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, source, append(original, []byte(brokenGo)...))
	app := launchProject(t, filepath.Join(root, "views", "preferences.view.json"), liveWindow(wails3)...)
	app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "editor:run-app").ID != "" })
	app.showStage("deploy")
	app.call("start_video", map[string]any{"fps": 30, "max_seconds": 60})
	app.click(app.widget(app.inspect(), "deploy:build-app"))
	app.waitLonger(buildLimit, func(s []fluidui.WidgetInfo) bool {
		return strings.HasPrefix(findConstructorWidget(s, "editor:console-banner").Text, "Does not compile") ||
			findConstructorWidget(s, "editor:console-state").Text == "Build failed"
	})
	time.Sleep(1200 * time.Millisecond)
	app.saveVideo()
}

// TestLiveRunsProject goes from a new project to a package through the toolbar:
// Run, Save, a compile error and its fix, Stop, Build, Package, the app exiting by
// itself, and closing the editor with the app running. Set FLUIDUI_CONSTRUCTOR_LIVE
// to a built Constructor and FLUIDUI_CONSTRUCTOR_WAILS3 to a built wails3.
func TestLiveRunsProject(t *testing.T) {
	wails3 := liveWails3Path()
	if wails3 == "" {
		t.Skip("set FLUIDUI_CONSTRUCTOR_WAILS3 to an absolute wails3 binary path")
	}
	useSmallScreen(t)
	opened := fakeSystemOpen(t)
	root := newLiveProject(t, wails3)
	writeFile(t, filepath.Join(root, "quit.go"), []byte(liveQuitGo))
	source := filepath.Join(root, "views", "preferences.go")
	original, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	if family := os.Getenv("FLUIDUI_CONSTRUCTOR_FAMILY"); family != "" {
		view := filepath.Join(root, "views", "preferences.view.json")
		data, err := os.ReadFile(view)
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, view, []byte(strings.Replace(string(data), `"family": "borealis"`, fmt.Sprintf(`"family": %q`, family), 1)))
	}

	app := launchProject(t, filepath.Join(root, "views", "preferences.view.json"), liveWindow(wails3)...)
	app.settled()
	app.screenshot("run-idle.png")

	first := app.run()
	first.waitForText(t, "Preferences")
	app.screenshot("run-running.png")

	// Save reaches the running application with no compile.
	app.showStage("design")
	state := app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "design-hit:title").ID != "" })
	app.click(app.widget(state, "design-hit:title"))
	state = app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "property:text").ID != "" })
	app.typeInto(app.visibleInInspector(state, "property:text"), "Followed by the app")
	app.waitFor(func(s []fluidui.WidgetInfo) bool {
		return findConstructorWidget(s, "design:title").Text == "Followed by the app"
	})
	app.click(app.widget(app.inspect(), "editor:save"))
	first.waitForText(t, "Followed by the app")

	// A compile error shows in the Console with the application still up.
	writeFile(t, source, append(append([]byte(nil), original...), brokenGo...))
	state = app.waitLonger(buildLimit, func(s []fluidui.WidgetInfo) bool {
		return strings.Contains(findConstructorWidget(s, "editor:console-banner").Text, "undefined: title")
	})
	if text := app.widget(state, "editor:console-banner").Text; !strings.Contains(text, filepath.ToSlash("views/preferences.go")) && !strings.Contains(text, `views\preferences.go`) {
		t.Fatalf("banner names no file: %q", text)
	}
	if text := app.widget(state, "editor:console-state").Text; text != "Running the last build that compiled" {
		t.Fatalf("console says %q while the old build runs", text)
	}
	first.waitForText(t, "Followed by the app")
	app.settled()
	app.screenshot("run-compile-error.png")
	app.showStage("test")
	app.click(app.widget(app.inspect(), "editor:console-banner"))
	app.waitLonger(5*time.Second, func(s []fluidui.WidgetInfo) bool {
		return findConstructorWidget(s, "code:title").Text == "preferences.go"
	})

	// The fix replaces the application.
	writeFile(t, source, original)
	state = app.waitLonger(buildLimit, func(s []fluidui.WidgetInfo) bool {
		return findConstructorWidget(s, "editor:console-banner").Hidden && findConstructorWidget(s, "editor:console-state").Text == "Running"
	})
	second := app.automation()
	second.waitForText(t, "Followed by the app")

	// Stop takes the application with it.
	app.click(app.widget(state, "editor:stop-app"))
	app.waitRunnable()
	second.waitGone(t)
	app.screenshot("run-stopped.png")

	// Build and Package report what they made.
	app.showStage("deploy")
	app.click(app.widget(app.inspect(), "deploy:build-app"))
	state = app.waitResult("Built ")
	app.screenshot("run-built.png")
	app.click(app.widget(state, "editor:console-action"))
	app.waitLonger(5*time.Second, func([]fluidui.WidgetInfo) bool { return opened.saw("bin") })
	app.click(app.widget(state, "deploy:package-app"))
	state = app.waitResult("Packaged ")
	app.screenshot("run-packaged.png")
	banner := app.widget(state, "editor:console-banner").Text
	if runtime.GOOS == "darwin" && !strings.Contains(banner, "Ad-hoc signed") {
		t.Fatalf("an ad-hoc signed application went unmentioned: %q", banner)
	}

	// Stop ends a build as well as a run. A change gives the build work to do, or a
	// cached one can end before Stop is pressed, and the press then starts a Run.
	model := filepath.Join(root, "views", "preferences.go")
	code, readErr := os.ReadFile(model)
	if readErr != nil {
		t.Fatal(readErr)
	}
	writeFile(t, model, append(code, []byte("\nvar stopBuild = \""+time.Now().String()+"\"\n")...))
	app.showStage("deploy")
	app.click(app.widget(app.inspect(), "deploy:build-app"))
	state = app.waitLonger(10*time.Second, func(s []fluidui.WidgetInfo) bool { return !findConstructorWidget(s, "editor:stop-app").Hidden })
	app.click(app.widget(state, "editor:stop-app"))
	app.showStage("test")
	app.waitRunnable()

	// The application exiting by itself returns the toolbar to Run.
	third := app.run()
	writeFile(t, filepath.Join(root, liveQuitFile), nil)
	third.waitGone(t)
	app.waitRunnable()
	if text := app.widget(app.inspect(), "editor:console-state").Text; text != "The app has exited" {
		t.Fatalf("console says %q after the app closed", text)
	}

	// Closing the editor says it stops what is running, then does.
	fourth := app.run()
	app.call("close_window", nil)
	inspected := app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "editor:close-dialog").Open })
	app.stillRunning()
	app.screenshot("run-close.png")
	app.click(app.widget(inspected, "editor:close-stop"))
	select {
	case err := <-app.exited:
		if err != nil {
			t.Fatalf("Constructor did not exit cleanly: %v", err)
		}
	case <-time.After(closeWait + 2*time.Second):
		t.Fatal("the window did not close")
	}
	fourth.waitGone(t)
}

// TestLiveRunNoticesATerminalsDev has wails3 dev already running the project, as it
// is for anyone following the old tutorial: Run says so and starts nothing, a second
// wails3 dev is refused, and the button stops the first and runs.
func TestLiveRunNoticesATerminalsDev(t *testing.T) {
	wails3 := liveWails3Path()
	if wails3 == "" {
		t.Skip("set FLUIDUI_CONSTRUCTOR_WAILS3 to an absolute wails3 binary path")
	}
	useSmallScreen(t)
	root := newLiveProject(t, wails3)
	terminal := exec.Command(wails3, "dev")
	terminal.Dir = root
	terminal.Env = append(os.Environ(), "NO_COLOR=1", "CGO_ENABLED=")
	output := &strings.Builder{}
	terminal.Stdout, terminal.Stderr = output, output
	if err := terminal.Start(); err != nil {
		t.Fatal(err)
	}
	ended := make(chan error, 1)
	go func() { ended <- terminal.Wait() }()
	t.Cleanup(func() {
		terminal.Process.Kill()
	})
	for deadline := time.Now().Add(buildLimit); ; time.Sleep(100 * time.Millisecond) {
		if _, ok := devrun.Find(root); ok {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("wails3 dev did not claim the project:\n%s", output)
		}
	}

	second := exec.Command(wails3, "dev")
	second.Dir = root
	refused, err := second.CombinedOutput()
	if err == nil || !strings.Contains(string(refused), "already running this project") {
		t.Fatalf("a second wails3 dev gave %v:\n%s", err, refused)
	}

	app := launchProject(t, filepath.Join(root, "views", "preferences.view.json"), liveWindow(wails3)...)
	app.settled()
	app.showStage("test")
	state := app.inspect()
	app.click(app.widget(state, "editor:run-app"))
	state = app.waitFor(func(s []fluidui.WidgetInfo) bool {
		return findConstructorWidget(s, "editor:console-action").Text == "Stop it and run" && hasWidget(s, "editor:console-action")
	})
	if text := app.widget(state, "editor:console-banner").Text; !strings.Contains(text, "already running") {
		t.Fatalf("banner %q", text)
	}
	if hasWidget(state, "editor:stop-app") {
		t.Fatal("Run started a second copy")
	}
	app.screenshot("run-dev-running.png")

	app.click(app.widget(state, "editor:console-action"))
	select {
	case <-ended:
	case <-time.After(15 * time.Second):
		t.Fatalf("the terminal's wails3 dev kept running:\n%s", output)
	}
	app.waitLonger(buildLimit, func(s []fluidui.WidgetInfo) bool {
		return findConstructorWidget(s, "editor:console-state").Text == "Running"
	})
	if !strings.Contains(app.console(app.inspect()), "this computer only") {
		t.Fatal("the Console does not explain automation")
	}
	app.screenshot("run-replaced.png")
	app.click(app.widget(app.inspect(), "editor:stop-app"))
	app.waitRunnable()
}

// TestLiveFromNothingToAPackage is the whole path: the Start screen, New Project,
// Run, Stop, Build and Package, with nothing prepared.
func TestLiveFromNothingToAPackage(t *testing.T) {
	wails3 := liveWails3(t)
	useSmallScreen(t)
	app := launchStart(t, wails3, "--width=1200", "--height=720")
	state := app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "editor:start-new").ID != "" })
	if hasWidget(state, "editor:run-app") || hasWidget(state, "deploy:package-app") || hasWidget(state, "editor:console-copy") {
		t.Fatal("the Start screen offers what only a project can do")
	}
	app.click(app.widget(state, "editor:start-new"))
	state = app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "editor:new-project-dialog").Open })
	app.typeInto(app.widget(state, "editor:new-name"), "Journey")
	state = app.waitFor(func(s []fluidui.WidgetInfo) bool { return !findConstructorWidget(s, "editor:new-create").Disabled })
	app.click(app.widget(state, "editor:new-create"))
	state = app.constructorLive.waitLonger(buildLimit, func(s []fluidui.WidgetInfo) bool {
		return hasWidget(s, "editor:run-app") && hasWidget(s, "editor:search")
	})
	app.screenshot("journey-opened.png")

	running := app.run()
	app.click(app.widget(app.inspect(), "editor:stop-app"))
	app.waitRunnable()
	running.waitGone(t)
	app.showStage("deploy")
	app.click(app.widget(app.inspect(), "deploy:build-app"))
	app.waitResult("Built ")
	app.showStage("deploy")
	app.click(app.widget(app.inspect(), "deploy:package-app"))
	app.waitResult("Packaged ")
	app.screenshot("journey-packaged.png")
	app.call("close_window", nil)
}

// TestLiveOffersSoftwareRendering needs a machine with no GPU, where the application
// refuses to start until a person allows a software driver. That is a Linux or Windows
// virtual machine: macOS has no software renderer to allow, so a Mac can never reach
// the offer. Set FLUIDUI_CONSTRUCTOR_NO_GPU, and leave WAILS_FLUIDUI_SOFTWARE unset.
func TestLiveOffersSoftwareRendering(t *testing.T) {
	if runtime.GOOS == "darwin" {
		t.Skip("macOS has no software renderer, so it needs a Linux or Windows machine with no GPU")
	}
	wails3 := liveWails3Path()
	if wails3 == "" || os.Getenv("FLUIDUI_CONSTRUCTOR_NO_GPU") == "" {
		t.Skip("set FLUIDUI_CONSTRUCTOR_WAILS3 and FLUIDUI_CONSTRUCTOR_NO_GPU on a machine with no GPU")
	}
	useSmallScreen(t)
	root := newLiveProject(t, wails3)
	app := launchProject(t, filepath.Join(root, "views", "preferences.view.json"), liveWindow(wails3)...)
	app.click(app.widget(app.settled(), "editor:run-app"))
	state := app.waitLonger(buildLimit, func(s []fluidui.WidgetInfo) bool {
		return findConstructorWidget(s, "editor:console-action").Text == "Use software rendering" && !findConstructorWidget(s, "editor:console-action").Hidden
	})
	app.screenshot("run-gpu-refused.png")
	started := len(automationAddress.FindAllString(app.console(state), -1))
	app.click(app.widget(state, "editor:console-action"))
	app.waitLonger(buildLimit, func(s []fluidui.WidgetInfo) bool {
		return findConstructorWidget(s, "editor:console-state").Text == "Running" && strings.Contains(app.console(s), "software rendering") && len(automationAddress.FindAllString(app.console(s), -1)) > started
	})
	app.automation().waitForText(t, "Preferences")
	app.screenshot("run-software.png")
	app.click(app.widget(app.inspect(), "editor:stop-app"))
	app.waitRunnable()
}

// visibleInInspector scrolls a field into view, as a small window puts it below the
// fold.
func (a *constructorLive) visibleInInspector(state []fluidui.WidgetInfo, id string) fluidui.WidgetInfo {
	a.t.Helper()
	field, panel := a.widget(state, id), a.widget(state, "workspace::content:inspector")
	if overflow := field.Bounds.Y + field.Bounds.H + 12 - panel.Bounds.Y - panel.Bounds.H; overflow > 0 {
		a.input(automation.InputEvent{Type: "scroll", X: panel.Bounds.X + panel.Bounds.W/2, Y: panel.Bounds.Y + panel.Bounds.H/2, DeltaY: overflow})
		return a.widget(a.settled(), id)
	}
	return field
}

// useSmallScreen allows for a build and for a virtual machine's desktop.
func useSmallScreen(t *testing.T) {
	liveLimit, liveCaptureW, liveCaptureH = 3*buildLimit, 1060, 660
	t.Cleanup(func() { liveLimit, liveCaptureW, liveCaptureH = 45*time.Second, smallestWidth, smallestHeight })
}

func liveWindow(wails3 string) []string {
	return []string{"--wails3=" + wails3, "--width=1200", "--height=720"}
}

// newLiveProject makes a project as a person does. Its replace lines are relative,
// so it stays where wails3 init put it.
func newLiveProject(t *testing.T, wails3 string) string {
	t.Helper()
	directory, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(wails3, "init", "-n", "liverun", "-t", "fluid-views")
	cmd.Dir = directory
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("wails3 init: %v\n%s", err, output)
	}
	return filepath.Join(directory, "liverun")
}

func writeFile(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
}

type systemOpenLog string

// saw reports whether the system's default app was given text. Windows runs the
// real one, which leaves no record.
func (l systemOpenLog) saw(text string) bool {
	if l == "" {
		return true
	}
	data, _ := os.ReadFile(string(l))
	return strings.Contains(string(data), text)
}

// fakeSystemOpen records what the system's default app was given, so that a test
// run leaves the desktop alone.
func fakeSystemOpen(t *testing.T) systemOpenLog {
	t.Helper()
	directory := t.TempDir()
	log := systemOpenLog(filepath.Join(directory, "opened.log"))
	if runtime.GOOS == "windows" {
		return "" // rundll32 cannot be stood in for.
	}
	script := fmt.Sprintf("#!/bin/sh\necho \"$@\" >> %q\n", string(log))
	// dbus-send is how Linux asks the desktop's file manager to select a file. Where one
	// answers, nothing reaches xdg-open at all.
	for _, name := range []string{"open", "xdg-open", "dbus-send"} {
		if err := os.WriteFile(filepath.Join(directory, name), []byte(script), 0700); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", directory+string(os.PathListSeparator)+os.Getenv("PATH"))
	return log
}

// TestLiveSaveFetchesWhatNewCodeImports is the tester's dead end: with the application
// running, code that imports pkg/data is pasted into Code and saved once. go.mod has
// nothing for it, and getting past that must take no terminal and no second Save.
func TestLiveSaveFetchesWhatNewCodeImports(t *testing.T) {
	wails3 := liveWails3Path()
	if wails3 == "" {
		t.Skip("set FLUIDUI_CONSTRUCTOR_WAILS3 to an absolute wails3 binary path")
	}
	// Two builds and a fetch: more than a test that only drives the editor is given.
	limit := liveLimit
	liveLimit = 3 * buildLimit
	t.Cleanup(func() { liveLimit = limit })
	root := newLiveProject(t, wails3)
	source := filepath.Join(root, "views", "preferences.go")
	original, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	summed, err := os.ReadFile(filepath.Join(root, "go.sum"))
	if err != nil {
		t.Fatal(err)
	}
	app := launchProject(t, filepath.Join(root, "views", "preferences.view.json"), liveWindow(wails3)...)
	app.settled()
	app.run()
	started := len(automationAddress.FindAllString(app.console(app.inspect()), -1))

	app.showStage("code")
	app.waitFor(func(s []fluidui.WidgetInfo) bool {
		return strings.HasPrefix(findConstructorWidget(s, "code:title").Text, "preferences.go")
	})
	imported := strings.Replace(string(original), "\"os\"\n", "\"os\"\n\n\t_ \"github.com/wailsapp/wails/v3/pkg/data\"\n", 1)
	if imported == string(original) {
		t.Fatal("the source has no import to add to")
	}
	app.click(app.widget(app.inspect(), "code:source"))
	app.input(automation.InputEvent{Type: "key", Key: "a", Meta: true})
	app.typeText(imported)
	app.save()

	state := app.waitLonger(buildLimit, func(s []fluidui.WidgetInfo) bool {
		return len(automationAddress.FindAllString(app.console(s), -1)) > started
	})
	if banner := app.widget(state, "editor:console-banner"); !banner.Hidden {
		t.Fatalf("a problem stayed: %q", banner.Text)
	}
	if after, _ := os.ReadFile(filepath.Join(root, "go.sum")); len(after) <= len(summed) {
		t.Fatal("go.sum was not brought up to date")
	}
	app.settled()
	app.screenshot("save-fetched-modules.png")
}

// run presses Run and connects to the application it starts.
func (a *constructorLive) run() *liveApplication {
	a.t.Helper()
	a.showStage("test")
	state := a.inspect()
	started := len(automationAddress.FindAllString(a.console(state), -1))
	// Run ignores a press just after a command ends, taking it for a second press on
	// the Stop that was there (constructor's runGuard, 400ms): wait that out.
	time.Sleep(500 * time.Millisecond)
	a.click(a.widget(state, "editor:run-app"))
	a.waitLonger(buildLimit, func(s []fluidui.WidgetInfo) bool {
		return findConstructorWidget(s, "editor:console-state").Text == "Running" && len(automationAddress.FindAllString(a.console(s), -1)) > started
	})
	return a.automation()
}

// automation connects to the application the Console says is newest.
func (a *constructorLive) automation() *liveApplication {
	a.t.Helper()
	matches := automationAddress.FindAllStringSubmatch(a.console(a.inspect()), -1)
	if len(matches) == 0 {
		a.t.Fatal("the Console shows no application")
	}
	address := matches[len(matches)-1][1]
	deadline := time.Now().Add(20 * time.Second)
	for {
		client, err := mcp.NewClient(&mcp.Implementation{Name: "constructor-run-test", Version: "1"}, nil).Connect(a.ctx, &mcp.StreamableClientTransport{Endpoint: "http://" + address + "/mcp"}, nil)
		if err == nil {
			a.t.Cleanup(func() { client.Close() })
			return &liveApplication{ctx: a.ctx, client: client, address: address}
		}
		if time.Now().After(deadline) {
			a.t.Fatalf("the application's automation did not start: %v", err)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func (a *constructorLive) console(state []fluidui.WidgetInfo) string {
	return findConstructorWidget(state, "editor:console-output").Text
}

func (a *constructorLive) waitLonger(limit time.Duration, test func([]fluidui.WidgetInfo) bool) []fluidui.WidgetInfo {
	a.t.Helper()
	deadline := time.Now().Add(limit)
	for {
		state := a.inspect()
		if test(state) {
			return state
		}
		if time.Now().After(deadline) {
			a.t.Fatalf("Console says %q, its banner %q, and shows:\n%s", findConstructorWidget(state, "editor:console-state").Text,
				findConstructorWidget(state, "editor:console-banner").Text, a.console(state))
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func (a *constructorLive) waitRunnable() []fluidui.WidgetInfo {
	a.t.Helper()
	return a.waitLonger(buildLimit, func(s []fluidui.WidgetInfo) bool {
		run := findConstructorWidget(s, "editor:run-app")
		return run.ID != "" && !run.Hidden && !run.Disabled
	})
}

func (a *constructorLive) waitResult(prefix string) []fluidui.WidgetInfo {
	a.t.Helper()
	return a.waitLonger(buildLimit, func(s []fluidui.WidgetInfo) bool {
		return strings.HasPrefix(findConstructorWidget(s, "editor:console-banner").Text, prefix) && !findConstructorWidget(s, "editor:run-app").Disabled
	})
}

// liveApplication is the application under Constructor, seen through its own
// automation server.
type liveApplication struct {
	ctx     context.Context
	client  *mcp.ClientSession
	address string
}

func (l *liveApplication) call(name string, args any) *mcp.CallToolResult {
	if args == nil {
		args = map[string]any{}
	}
	result, err := l.client.CallTool(l.ctx, &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		return nil
	}
	return result
}

// waitForText waits for a widget in the application to show text.
func (l *liveApplication) waitForText(t *testing.T, text string) {
	t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	var shown []string
	for {
		if result := l.call("inspect", nil); result != nil {
			if raw, err := json.Marshal(result.StructuredContent); err == nil && strings.Contains(string(raw), text) {
				return
			}
			shown = shownTexts(result.StructuredContent)
		}
		if time.Now().After(deadline) {
			var recent string
			if result := l.call("view_trace", map[string]any{"since": 0}); result != nil {
				raw, _ := json.Marshal(result.StructuredContent)
				recent = string(raw)
				if len(recent) > 3000 {
					recent = recent[len(recent)-3000:]
				}
			}
			t.Fatalf("the application does not show %q; it shows %q; its trace ends %s", text, shown, recent)
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// shownTexts is what an inspect result says each widget shows, for a failure to report.
func shownTexts(content any) []string {
	raw, err := json.Marshal(content)
	if err != nil {
		return nil
	}
	var state struct {
		Widgets []fluidui.WidgetInfo `json:"widgets"`
	}
	if json.Unmarshal(raw, &state) != nil {
		return nil
	}
	var texts []string
	for _, w := range state.Widgets {
		if w.Text != "" {
			texts = append(texts, w.ID+"="+w.Text)
		}
	}
	return texts
}

// waitGone waits for the application's automation port to close.
func (l *liveApplication) waitGone(t *testing.T) {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for {
		connection, err := net.DialTimeout("tcp", l.address, time.Second)
		if err != nil {
			return
		}
		connection.Close()
		if time.Now().After(deadline) {
			t.Fatal("the application outlived Stop")
		}
		time.Sleep(100 * time.Millisecond)
	}
}
