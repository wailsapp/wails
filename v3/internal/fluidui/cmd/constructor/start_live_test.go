package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/automation"
	"github.com/wailsapp/wails/v3/internal/viewgen"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// liveWails3 is the wails3 a live test creates projects with. Set
// FLUIDUI_CONSTRUCTOR_WAILS3 to one built from this checkout.
func liveWails3(t *testing.T) string {
	t.Helper()
	wails3 := liveWails3Path()
	if wails3 == "" {
		t.Skip("set FLUIDUI_CONSTRUCTOR_WAILS3 to an absolute wails3 path")
	}
	return wails3
}

type liveStart struct {
	*constructorLive
	state, projects string
}

func launchStart(t *testing.T, wails3 string, flags ...string) *liveStart {
	t.Helper()
	base := t.TempDir()
	state, projects := filepath.Join(base, "state"), filepath.Join(base, "projects")
	for _, folder := range []string{state, projects} {
		if err := os.Mkdir(folder, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return launchStartIn(t, wails3, state, projects, flags...)
}

func launchStartIn(t *testing.T, wails3, state, projects string, flags ...string) *liveStart {
	t.Helper()
	flags = append([]string{"-start", "-wails3=" + wails3, "-state=" + state, "-folder=" + projects, "--width=1440", "--height=900"}, flags...)
	return &liveStart{constructorLive: launchProject(t, filepath.Join(state, "unused.json"), flags...), state: state, projects: projects}
}

func hasWidget(state []fluidui.WidgetInfo, id string) bool {
	w := findConstructorWidget(state, id)
	return w.ID != "" && !w.Hidden
}

func (a *liveStart) recents() []string {
	a.t.Helper()
	data, err := os.ReadFile(filepath.Join(a.state, "recent-projects.json"))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		a.t.Fatal(err)
	}
	var recents []string
	if err := json.Unmarshal(data, &recents); err != nil {
		a.t.Fatal(err)
	}
	return recents
}

// waitLonger is waitFor for a step that runs wails3 init, which resolves modules.
func (a *liveStart) waitLonger(test func([]fluidui.WidgetInfo) bool) []fluidui.WidgetInfo {
	a.t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	for {
		state := a.inspect()
		if test(state) {
			return state
		}
		if time.Now().After(deadline) {
			a.screenshot("timed-out.png")
			a.t.Fatal("the step did not finish")
		}
		time.Sleep(100 * time.Millisecond)
	}
}

// chooseLast picks a select's last option with the keyboard, as a person can.
func (a *constructorLive) chooseLast(id string) {
	a.t.Helper()
	a.click(a.widget(a.inspect(), id))
	a.input(automation.InputEvent{Type: "key", Key: "end"}, automation.InputEvent{Type: "key", Key: "enter"})
}

// TestLiveStartCreatesAProject walks the whole journey in an empty folder: the Start
// screen, choosing a template and a look, a refused name, creating, and editing.
func TestLiveStartCreatesAProject(t *testing.T) {
	app := launchStart(t, liveWails3(t))
	state := app.waitFor(func(s []fluidui.WidgetInfo) bool {
		return findConstructorWidget(s, "editor:start-title").Text == "Blank" && findConstructorWidget(s, "design:title").Text == "Hello"
	})
	for _, id := range []string{"editor:save", "editor:undo", "editor:more", "editor:search"} {
		if hasWidget(state, id) {
			t.Errorf("%s shows on the Start screen", id)
		}
	}
	if !hasWidget(state, "editor:start-recent-empty") {
		t.Error("no sign that there are no recent projects")
	}
	app.screenshot("start-blank.png")

	app.click(app.widget(state, "editor:start-template:fluid-views"))
	state = app.waitFor(func(s []fluidui.WidgetInfo) bool {
		return findConstructorWidget(s, "design:title").Text == "Preferences" && findConstructorWidget(s, "editor:start-title").Text == "Settings"
	})
	app.screenshot("start-settings.png")

	// Blank again, in the other look.
	app.click(app.widget(state, "editor:start-template:views-blank"))
	state = app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "design:title").Text == "Hello" })
	app.click(app.widget(state, "editor:start-use"))
	state = app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "editor:new-project-dialog").Open })
	if !app.widget(state, "editor:new-create").Disabled {
		t.Error("Create is on with no name")
	}
	if !app.widget(state, "editor:new-git").Checked {
		t.Error("Git is not on by default")
	}
	app.chooseLast("editor:new-look")
	app.settled()
	app.screenshot("new-project-empty.png")

	// A folder with something in it is refused as it is typed.
	if err := os.MkdirAll(filepath.Join(app.projects, "taken", "src"), 0o755); err != nil {
		t.Fatal(err)
	}
	app.typeInto(app.widget(state, "editor:new-name"), "taken")
	app.waitFor(func(s []fluidui.WidgetInfo) bool {
		return strings.Contains(findConstructorWidget(s, "editor:new-problem").Text, "already has files") && findConstructorWidget(s, "editor:new-create").Disabled
	})
	app.screenshot("new-project-refused.png")
	app.typeInto(app.widget(state, "editor:new-name"), "Hello World")
	project := filepath.Join(app.projects, "Hello_World")
	state = app.waitFor(func(s []fluidui.WidgetInfo) bool {
		return findConstructorWidget(s, "editor:new-path").Text == "Creates "+project && !findConstructorWidget(s, "editor:new-create").Disabled
	})
	app.screenshot("new-project-ready.png")
	app.click(app.widget(state, "editor:new-create"))

	state = app.waitLonger(func(s []fluidui.WidgetInfo) bool { return hasWidget(s, "editor:more") && hasWidget(s, "editor:search") })
	if hasWidget(state, "editor:start-title") {
		t.Error("the Start screen stayed")
	}
	app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "design:title").Text == "Hello" })
	app.settled()
	app.screenshot("project-open.png")

	module, err := os.ReadFile(filepath.Join(project, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(module), "module hello-world\n") {
		t.Errorf("go.mod:\n%s", module)
	}
	view, err := os.ReadFile(filepath.Join(project, "views", "home.view.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(view), `"family": "australis"`) {
		t.Errorf("the look did not reach the project:\n%s", view)
	}
	log, err := exec.Command("git", "-C", project, "log", "--format=%s").Output()
	if err != nil || !strings.Contains(string(log), "Create Hello_World") {
		t.Errorf("git log: %q, %v", log, err)
	}
	if !slices.Equal(app.recents(), []string{project}) {
		t.Errorf("recents = %q", app.recents())
	}

	// A new Go property reaches the generated files when the window closes.
	source := filepath.Join(project, "views", "home.go")
	code, err := os.ReadFile(source)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(source, []byte(strings.Replace(string(code), "Message fluidui.Property[string]", "Message fluidui.Property[string]\n\tExtra fluidui.Property[string]", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	app.call("close_window", nil)
	app.waitForExit()
	manifest, err := os.ReadFile(filepath.Join(project, "views", viewgen.ManifestFile))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(manifest), "home.extra") {
		t.Errorf("closing did not sync:\n%s", manifest)
	}
}

// TestLiveStartWithoutGit leaves the repository out when asked.
func TestLiveStartWithoutGit(t *testing.T) {
	app := launchStart(t, liveWails3(t))
	state := app.waitFor(func(s []fluidui.WidgetInfo) bool { return hasWidget(s, "editor:start-use") })
	app.click(app.widget(state, "editor:start-use"))
	state = app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "editor:new-project-dialog").Open })
	app.click(app.widget(state, "editor:new-git"))
	state = app.waitFor(func(s []fluidui.WidgetInfo) bool { return !findConstructorWidget(s, "editor:new-git").Checked })
	app.typeInto(app.widget(state, "editor:new-name"), "plain")
	state = app.waitFor(func(s []fluidui.WidgetInfo) bool { return !findConstructorWidget(s, "editor:new-create").Disabled })
	app.click(app.widget(state, "editor:new-create"))
	app.waitLonger(func(s []fluidui.WidgetInfo) bool { return hasWidget(s, "editor:more") })
	if _, err := os.Stat(filepath.Join(app.projects, "plain", ".git")); !os.IsNotExist(err) {
		t.Fatalf(".git: %v", err)
	}
}

// TestLiveStartMakesAGoProject stays on the Start screen, because there are no views
// to edit, and says what to do instead.
func TestLiveStartMakesAGoProject(t *testing.T) {
	app := launchStart(t, liveWails3(t))
	state := app.waitFor(func(s []fluidui.WidgetInfo) bool { return hasWidget(s, "editor:start-template:fluid-starter") })
	app.click(app.widget(state, "editor:start-template:fluid-starter"))
	app.screenshot("blank-go-preview.png")
	state = app.waitFor(func(s []fluidui.WidgetInfo) bool { return hasWidget(s, "editor:start-use") })
	app.click(app.widget(state, "editor:start-use"))
	state = app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "editor:new-project-dialog").Open })
	app.typeInto(app.widget(state, "editor:new-name"), "byhand")
	state = app.waitFor(func(s []fluidui.WidgetInfo) bool { return !findConstructorWidget(s, "editor:new-create").Disabled })
	app.click(app.widget(state, "editor:new-create"))
	app.waitLonger(func(s []fluidui.WidgetInfo) bool {
		return strings.Contains(findConstructorWidget(s, "editor:start-note").Text, "written in Go")
	})
	app.screenshot("blank-go-created.png")
	project := filepath.Join(app.projects, "byhand")
	if _, err := os.Stat(filepath.Join(project, "main.go")); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(project, "views")); !os.IsNotExist(err) {
		t.Fatalf("views: %v", err)
	}
	if found := findConstructorWidget(app.inspect(), "editor:new-project-dialog"); found.Open {
		t.Fatal("the dialog should have closed")
	}
}

// fakeWails3 lists the real templates, and does as behaviour says for anything
// else, logging its arguments.
func fakeWails3(t *testing.T, behaviour string) (path, log string) {
	t.Helper()
	real := liveWails3(t)
	directory := t.TempDir()
	log = filepath.Join(directory, "calls.log")
	path = filepath.Join(directory, "wails3")
	script := fmt.Sprintf("#!/bin/sh\nif [ \"$2\" = \"-l\" ]; then exec %q \"$@\"; fi\necho \"$*\" >> %q\n%s\n", real, log, behaviour)
	if runtime.GOOS == "windows" {
		// Windows ignores a #! line, so a batch file hands the script to Git's shell.
		shell := filepath.Join(path + ".sh")
		if err := os.WriteFile(shell, []byte(script), 0o644); err != nil {
			t.Fatal(err)
		}
		script = fmt.Sprintf("@\"%s\" \"%s\" %%*\r\n@exit /b %%errorlevel%%\r\n", gitShell(t), shell)
		path += ".bat"
	}
	if err := os.WriteFile(path, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return path, log
}

// gitShell is the sh that comes with Git for Windows, which the checkout needs anyway.
func gitShell(t *testing.T) string {
	t.Helper()
	git, err := exec.LookPath("git")
	if err != nil {
		t.Skip("no Git, so no shell for a stand-in wails3")
	}
	shell := filepath.Join(filepath.Dir(filepath.Dir(git)), "bin", "sh.exe")
	if _, err := os.Stat(shell); err != nil {
		t.Skipf("no shell beside %s", git)
	}
	return shell
}

func logged(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	return string(data)
}

// TestLiveStartFailureOffersRetry keeps the output on screen and tries again.
func TestLiveStartFailureOffersRetry(t *testing.T) {
	wails3, log := fakeWails3(t, `echo "Resolving Go modules"; echo "the proxy said no" >&2; exit 3`)
	app := launchStart(t, wails3)
	state := app.waitFor(func(s []fluidui.WidgetInfo) bool { return hasWidget(s, "editor:start-use") })
	app.click(app.widget(state, "editor:start-use"))
	state = app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "editor:new-project-dialog").Open })
	app.typeInto(app.widget(state, "editor:new-name"), "hello")
	state = app.waitFor(func(s []fluidui.WidgetInfo) bool { return !findConstructorWidget(s, "editor:new-create").Disabled })
	app.click(app.widget(state, "editor:new-create"))
	state = app.waitFor(func(s []fluidui.WidgetInfo) bool { return hasWidget(s, "editor:new-retry") })
	if got := app.widget(state, "editor:new-output").Text; !strings.Contains(got, "the proxy said no") {
		t.Fatalf("output = %q", got)
	}
	app.screenshot("new-project-failed.png")
	if err := os.MkdirAll(filepath.Join(app.projects, "hello", "partial"), 0o755); err != nil {
		t.Fatal(err)
	}
	app.click(app.widget(state, "editor:new-retry"))
	app.waitFor(func(s []fluidui.WidgetInfo) bool {
		return strings.Count(logged(t, log), "\n") == 2 && hasWidget(s, "editor:new-retry")
	})
	if _, err := os.Stat(filepath.Join(app.projects, "hello", "partial")); !os.IsNotExist(err) {
		t.Fatalf("Retry kept what the failed attempt left: %v", err)
	}
	app.click(app.widget(app.inspect(), "editor:new-cancel"))
	app.waitFor(func(s []fluidui.WidgetInfo) bool { return !findConstructorWidget(s, "editor:new-project-dialog").Open })
}

// TestLiveStartRelaunchesOnAnotherToolkit hands a project built against a different
// checkout to the wails3 that started Constructor, and exits.
func TestLiveStartRelaunchesOnAnotherToolkit(t *testing.T) {
	wails3, log := fakeWails3(t, "exit 0")
	base := t.TempDir()
	state, projects := filepath.Join(base, "state"), filepath.Join(base, "projects")
	project := filepath.Join(projects, "elsewhere")
	if err := os.MkdirAll(filepath.Join(project, "views"), 0o755); err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(base, "other", "v3")
	if err := os.MkdirAll(other, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(state, 0o755); err != nil {
		t.Fatal(err)
	}
	module := fmt.Sprintf("module elsewhere\n\ngo 1.26.0\n\nreplace github.com/wailsapp/wails/v3 => %s\n", other)
	if err := os.WriteFile(filepath.Join(project, "go.mod"), []byte(module), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, "views", "home.view.json"), []byte(fmt.Sprintf(liveCloseView, "Elsewhere")), 0o644); err != nil {
		t.Fatal(err)
	}
	// A file gone from a folder that is still there: a folder that has gone is left out.
	gone := filepath.Join(projects, "gone.view.json")
	recents, err := json.Marshal([]string{gone, project})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(state, "recent-projects.json"), recents, 0o644); err != nil {
		t.Fatal(err)
	}
	app := launchStartIn(t, wails3, state, projects)
	inspected := app.waitFor(func(s []fluidui.WidgetInfo) bool { return hasWidget(s, "editor:start-recent:1") })
	if !app.widget(inspected, "editor:start-recent:0").Disabled {
		t.Error("a missing project is not greyed")
	}
	if !hasWidget(inspected, "editor:start-remove:0") {
		t.Error("a missing project cannot be removed")
	}
	app.screenshot("start-recents.png")
	app.click(app.widget(inspected, "editor:start-remove:0"))
	inspected = app.waitFor(func(s []fluidui.WidgetInfo) bool { return !hasWidget(s, "editor:start-remove:0") })
	if !slices.Equal(app.recents(), []string{project}) {
		t.Errorf("recents = %q", app.recents())
	}
	app.click(app.widget(inspected, "editor:start-recent:0"))
	app.waitForExit()
	deadline := time.Now().Add(5 * time.Second)
	for logged(t, log) == "" && time.Now().Before(deadline) {
		time.Sleep(50 * time.Millisecond)
	}
	if got := logged(t, log); !strings.HasPrefix(got, "constructor "+project+" -- -mcp=") {
		t.Fatalf("calls = %q", got)
	}
}

// TestLiveStartFixesAMovedProject moves a real project, opens it from the recent
// list, and points it at the toolkit Constructor came from.
func TestLiveStartFixesAMovedProject(t *testing.T) {
	wails3 := liveWails3(t)
	original := newLiveProject(t, wails3)
	base := t.TempDir()
	state, projects := filepath.Join(base, "state"), filepath.Join(base, "somewhere", "deeper")
	for _, folder := range []string{state, projects} {
		if err := os.MkdirAll(folder, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	project := filepath.Join(projects, "liverun")
	if err := os.Rename(original, project); err != nil {
		t.Fatal(err)
	}
	recents, err := json.Marshal([]string{project})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(state, "recent-projects.json"), recents, 0o644); err != nil {
		t.Fatal(err)
	}
	app := launchStartIn(t, wails3, state, projects)
	inspected := app.waitFor(func(s []fluidui.WidgetInfo) bool { return hasWidget(s, "editor:start-recent:0") })
	app.click(app.widget(inspected, "editor:start-recent:0"))
	inspected = app.waitFor(func(s []fluidui.WidgetInfo) bool { return hasWidget(s, "editor:start-point") })
	if note := app.widget(inspected, "editor:start-note").Text; !strings.Contains(note, "go-text/typesetting") {
		t.Fatalf("note = %q", note)
	}
	app.screenshot("start-moved.png")
	app.click(app.widget(inspected, "editor:start-point"))
	app.waitFor(func(s []fluidui.WidgetInfo) bool { return hasWidget(s, "editor:run-app") })
	source, err := os.ReadFile(filepath.Join(project, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	if lines := strings.Count(string(source), "replace "); lines != 3 {
		t.Fatalf("%d replace lines:\n%s", lines, source)
	}
	found := viewgen.Locate(project)
	if found.Root == "" {
		t.Fatalf("still moved: %+v", found)
	}
	app.screenshot("start-moved-fixed.png")
}

// TestLiveStartShowsBothLooks keeps pictures of each look, in each appearance.
func TestLiveStartShowsBothLooks(t *testing.T) {
	app := launchStart(t, liveWails3(t))
	state := app.waitFor(func(s []fluidui.WidgetInfo) bool { return hasWidget(s, "editor:start-use") })
	app.click(app.widget(state, "editor:theme"))
	app.settled()
	time.Sleep(time.Second)
	app.screenshot("start-borealis-dark.png")
	app.click(app.widget(app.inspect(), "editor:theme"))
	app.settled()
	app.click(app.widget(app.inspect(), "editor:start-use"))
	app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "editor:new-project-dialog").Open })
	app.chooseLast("editor:new-look")
	app.settled()
	app.click(app.widget(app.inspect(), "editor:new-cancel"))
	app.waitFor(func(s []fluidui.WidgetInfo) bool { return !findConstructorWidget(s, "editor:new-project-dialog").Open })
	app.settled()
	time.Sleep(time.Second)
	app.screenshot("start-australis.png")
	app.click(app.widget(app.inspect(), "editor:start-template:fluid-views"))
	app.waitFor(func(s []fluidui.WidgetInfo) bool {
		return findConstructorWidget(s, "design:title").Text == "Preferences"
	})
	app.settled()
	time.Sleep(time.Second)
	app.screenshot("start-australis-settings.png")
	app.click(app.widget(app.inspect(), "editor:theme"))
	app.settled()
	time.Sleep(time.Second)
	app.screenshot("start-australis-dark.png")
}

// TestLiveOpenFolderExplainsWhatItFound leaves a web project alone.
func TestLiveOpenFolderExplainsWhatItFound(t *testing.T) {
	app := launchStart(t, liveWails3(t))
	web := filepath.Join(app.projects, "web")
	if err := os.MkdirAll(web, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{"go.mod": "module web\n", "wails.yaml": "name: web\n"} {
		if err := os.WriteFile(filepath.Join(web, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	state := app.waitFor(func(s []fluidui.WidgetInfo) bool { return hasWidget(s, "editor:start-open") })
	app.click(app.widget(state, "editor:start-open"))
	state = app.waitFor(func(s []fluidui.WidgetInfo) bool { return hasWidget(s, "editor:folder-row:0") })
	app.screenshot("open-folder.png")
	app.click(app.widget(state, "editor:folder-row:0"))
	state = app.waitFor(func(s []fluidui.WidgetInfo) bool { return !hasWidget(s, "editor:folder-row:0") })
	app.click(app.widget(state, "editor:folder-choose"))
	app.waitFor(func(s []fluidui.WidgetInfo) bool {
		return strings.Contains(findConstructorWidget(s, "editor:start-note").Text, "web project")
	})
	app.screenshot("start-note.png")
	if entries, err := os.ReadDir(web); err != nil || len(entries) != 2 {
		t.Fatalf("the web project changed: %v, %v", entries, err)
	}
}
