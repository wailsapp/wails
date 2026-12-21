package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/automation"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

const liveCodeView = `{
  "version": 1,
  "name": "Notes",
  "theme": {"family": %q, "mode": %q},
  "windows": [{
    "id": "main", "name": "Notes", "title": "Notes", "width": 560, "height": 420,
    "root": {"id": "content", "type": "page", "props": {"padding": "32px", "gap": "16px"}, "children": [
      {"id": "save", "type": "button", "props": {"label": "Publish"}, "events": {"click": "notes.save"}}
    ]}
  }]
}`

const liveCodeModel = `package views

// Notes keeps the note being written.
type Notes struct{}

// Save writes the note.
func (m *Notes) Save() error {
	return nil
}
`

// liveCodeProject is a project that really compiles, against this checkout. Its
// views package is built once here: Check has seconds where a cold build has minutes.
func liveCodeProject(t *testing.T, family, mode string) (view, source string) {
	t.Helper()
	root := t.TempDir()
	directory := filepath.Join(root, "views")
	if err := os.Mkdir(directory, 0o755); err != nil {
		t.Fatal(err)
	}
	checkout, err := filepath.Abs(filepath.Join("..", "..", "..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	sum, err := os.ReadFile(filepath.Join(checkout, "go.sum"))
	if err != nil {
		t.Fatal(err)
	}
	modfile := "module example.com/notes\n\ngo 1.24\n\nrequire github.com/wailsapp/wails/v3 v3.0.0\n\n" +
		"replace github.com/wailsapp/wails/v3 => " + checkout + "\n"
	view, source = filepath.Join(directory, "notes.view.json"), filepath.Join(directory, "notes.go")
	for path, data := range map[string][]byte{
		filepath.Join(root, "go.mod"): []byte(modfile),
		filepath.Join(root, "go.sum"): sum,
		view:                          fmt.Appendf(nil, liveCodeView, family, mode),
		source:                        []byte(liveCodeModel),
	} {
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("GOFLAGS", "-mod=mod")
	sync := exec.Command(liveWails3Path(), "edit", "sync")
	sync.Dir = root
	if output, err := sync.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, output)
	}
	build := exec.Command("go", "build", "./views/")
	build.Dir, build.Env = root, append(os.Environ(), "CGO_ENABLED=1")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("%v\n%s", err, output)
	}
	return view, source
}

// failingEditors puts launchers on PATH that all fail, so that nothing opens on the
// desktop of whoever runs this.
func failingEditors(t *testing.T) {
	t.Helper()
	bin := t.TempDir()
	for _, name := range []string{"open", "xdg-open", "code", "cursor", "zed", "subl", "goland"} {
		file, script := name, "#!/bin/sh\nexit 1\n"
		if runtime.GOOS == "windows" {
			file, script = name+".bat", "@exit /b 1\r\n"
		}
		if err := os.WriteFile(filepath.Join(bin, file), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if runtime.GOOS == "windows" {
		// Windows opens a file through cmd's start, which with nothing set for .go
		// shows the system's "Select an app" dialog over everything after it. This cmd
		// fails start and hands anything else to the real one.
		stub := "@if /i \"%~1\"==\"/c\" if /i \"%~2\"==\"start\" exit /b 1\r\n@\"%ComSpec%\" %*\r\n@exit /b %errorlevel%\r\n"
		if err := os.WriteFile(filepath.Join(bin, "cmd.bat"), []byte(stub), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("VISUAL", "")
	t.Setenv("EDITOR", "")
}

func (a *constructorLive) waitLong(test func([]fluidui.WidgetInfo) bool) []fluidui.WidgetInfo {
	a.t.Helper()
	deadline := time.Now().Add(90 * time.Second)
	for {
		if state := a.inspect(); test(state) {
			return state
		}
		if time.Now().After(deadline) {
			state := a.inspect()
			focused := ""
			for _, w := range state {
				if w.Focused {
					focused = w.ID
				}
			}
			a.t.Fatalf("the native editor did not get there in time: message %q, focus %q, source %q", message(state), focused, panelText(state))
		}
		time.Sleep(100 * time.Millisecond)
	}
}

func message(s []fluidui.WidgetInfo) string { return findConstructorWidget(s, "code:message").Text }

func panelText(s []fluidui.WidgetInfo) string { return findConstructorWidget(s, "code:source").Text }

func (a *constructorLive) openMethod() []fluidui.WidgetInfo {
	a.t.Helper()
	a.showStage("design")
	x, y := a.rightClick("design-hit:save")
	a.menuRow(x, y, 4, 3) // Edit code follows On click and three bindings, in groups
	state := a.waitFor(func(s []fluidui.WidgetInfo) bool { return panelText(s) != "" })
	a.settled()
	return state
}

func (a *constructorLive) save() {
	a.t.Helper()
	a.input(automation.InputEvent{Type: "key", Key: "s", Meta: true})
}

func (a *constructorLive) typeText(text string) {
	a.t.Helper()
	a.input(automation.InputEvent{Type: "text", Text: text})
}

// TestLiveCodePanel takes a project through what a first-time tester could not do
// without a terminal, in each skin, with the real wails3 and a real compile. Set
// FLUIDUI_CONSTRUCTOR_LIVE and FLUIDUI_CONSTRUCTOR_WAILS3 to built binaries. Nothing opens on
// the desktop: every editor launcher on PATH is replaced by one that fails.
func TestLiveCodePanel(t *testing.T) {
	// The first compile on a slow machine can take most of a default session.
	liveLimit = 3 * buildLimit
	t.Cleanup(func() { liveLimit = 45 * time.Second })
	wails3 := liveWails3Path()
	if wails3 == "" {
		t.Skip("set FLUIDUI_CONSTRUCTOR_WAILS3 to an absolute wails3 binary path")
	}
	t.Setenv("PATH", filepath.Dir(wails3)+string(os.PathListSeparator)+os.Getenv("PATH"))
	failingEditors(t)
	for _, tc := range []struct {
		family, mode  string
		width, height int
	}{
		{"borealis", "light", 1440, 900},
		{"australis", "dark", 1100, 700},
	} {
		name := fmt.Sprintf("%s-%s", tc.family, tc.mode)
		t.Run(name, func(t *testing.T) {
			view, source := liveCodeProject(t, tc.family, tc.mode)
			app := launchProject(t, view, "--width="+strconv.Itoa(tc.width), "--height="+strconv.Itoa(tc.height))
			app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "design-hit:save").ID != "" })
			app.settled()

			// One method, with the file's line numbers, and imports it did not have.
			state := app.openMethod()
			if got := panelText(state); !strings.Contains(got, "func (m *Notes) Save() error {") || strings.Contains(got, "package views") {
				t.Fatalf("panel shows %q", got)
			}
			app.screenshot(name + "-method.png")
			app.typeText(`_, err := os.ReadFile(filepath.Join("a", "b"))` + "\n_ = err\n")
			app.save()
			waitForText(t, source, "\"os\"\n", "\"path/filepath\"\n")
			app.waitLong(func(s []fluidui.WidgetInfo) bool { return message(s) == "" })

			// The compiler's line is the panel's line, one click away.
			app.typeText("undefinedName()\n")
			app.save()
			state = app.waitLong(func(s []fluidui.WidgetInfo) bool { return strings.Contains(message(s), "Does not compile") })
			app.settled()
			app.screenshot(name + "-compile-error.png")
			wanted := lineOf(t, source, "undefinedName()")
			if !strings.Contains(message(state), "notes.go:"+strconv.Itoa(wanted)+":") {
				t.Fatalf("line %d, message %q", wanted, message(state))
			}
			app.click(app.widget(state, "code:message"))
			app.settled()
			app.typeText("// ")
			if !strings.Contains(panelText(app.inspect()), "// undefinedName()") {
				t.Fatalf("the click did not reach the line:\n%s", panelText(app.inspect()))
			}
			app.save()
			app.waitLong(func(s []fluidui.WidgetInfo) bool { return message(s) == "" })

			// The whole file, in the same field.
			app.click(app.widget(app.inspect(), "code:file"))
			state = app.waitFor(func(s []fluidui.WidgetInfo) bool { return strings.HasPrefix(panelText(s), "package views") })
			if !findConstructorWidget(state, "code:file").Hidden {
				t.Fatal("Edit file stayed on offer in the file")
			}
			app.settled()
			app.screenshot(name + "-file.png")

			// A syntax error can be saved, mid-fix, and says what it is.
			app.typeText("\nif {\n") // the caret is still in the comment typed above
			app.save()
			waitForText(t, source, "if {\n")
			state = app.waitFor(func(s []fluidui.WidgetInfo) bool { return strings.Contains(message(s), "does not parse") })
			app.settled()
			app.screenshot(name + "-saved-broken.png")
			if !strings.Contains(message(state), "notes.go:") {
				t.Fatalf("message %q names no line", message(state))
			}

			// Going back to the method finds the file broken, and shows the problem.
			app.openMethod()
			state = app.waitFor(func(s []fluidui.WidgetInfo) bool { return strings.HasPrefix(panelText(s), "package views") })
			if !strings.Contains(message(state), "notes.go:") {
				t.Fatalf("a broken file opened with message %q", message(state))
			}
			app.settled()
			app.screenshot(name + "-opened-broken.png")

			// Fixed in another editor: the text follows, and the error goes.
			fixed := strings.Replace(liveCodeModel, "return nil", "return nil // fixed elsewhere", 1)
			if err := os.WriteFile(source, []byte(fixed), 0o644); err != nil {
				t.Fatal(err)
			}
			app.waitLong(func(s []fluidui.WidgetInfo) bool {
				return strings.Contains(panelText(s), "fixed elsewhere") && message(s) == ""
			})

			// Changed underneath unsaved text: the view editor's choice, not a refusal.
			app.typeText("mine()\n")
			theirs := strings.Replace(liveCodeModel, "return nil", "return nil // theirs", 1)
			if err := os.WriteFile(source, []byte(theirs), 0o644); err != nil {
				t.Fatal(err)
			}
			app.waitLong(func(s []fluidui.WidgetInfo) bool { return strings.Contains(message(s), "changed on disk") })
			app.save()
			state = app.waitFor(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "editor:disk-dialog").Open })
			app.settled()
			app.screenshot(name + "-conflict.png")
			app.click(app.widget(state, "editor:disk-load"))
			app.waitFor(func(s []fluidui.WidgetInfo) bool {
				return !findConstructorWidget(s, "editor:disk-dialog").Open && strings.Contains(panelText(s), "theirs") && !strings.Contains(panelText(s), "mine()")
			})

			// No editor on this machine, and it says so.
			app.click(app.widget(app.inspect(), "code:open"))
			if runtime.GOOS == "windows" {
				// Windows answers for itself, by asking which program to use.
				waitProcess(t, "OpenWith")
				stopProcess("OpenWith")
			} else {
				app.waitLong(func(s []fluidui.WidgetInfo) bool { return strings.Contains(message(s), "No editor is registered") })
			}
			app.settled()
			app.screenshot(name + "-no-editor.png")
			app.showStage("design")

			// A quick bind adds Go, and Undo takes it away again.
			x, y := app.rightClick("design-hit:save")
			app.menuRow(x, y, 1, 1) // Bind label
			app.waitQuickOpen()
			app.input(automation.InputEvent{Type: "text", Text: "headline"})
			app.settled()
			app.input(automation.InputEvent{Type: "key", Key: "enter"})
			app.waitQuickClosed()
			waitForText(t, source, "Headline fluidui.Property[string]")
			waitForText(t, view, `"source": "notes.headline"`)
			undo := app.widget(app.inspect(), "editor:undo")
			app.click(undo)
			waitForGone(t, source, "Headline")
			waitForGone(t, filepath.Join(filepath.Dir(source), "views.manifest.json"), "headline")
			waitForGone(t, view, "notes.headline")
			app.click(app.widget(app.inspect(), "editor:redo"))
			waitForText(t, source, "Headline fluidui.Property[string]")
			waitForText(t, view, `"source": "notes.headline"`)
			app.click(undo)
			waitForGone(t, source, "Headline")

			// Save in the Unsaved changes dialog means the panel too.
			app.settled()
			app.openMethod()
			app.typeText("if {")
			state = app.askToClose()
			app.click(app.widget(state, "editor:dirty-save"))
			app.stillRunning()
			app.settled()
			app.screenshot(name + "-save-refused.png")
			if !findConstructorWidget(app.inspect(), "editor:dirty-dialog").Open {
				t.Fatal("a save that failed closed the dialog")
			}
			app.click(app.widget(app.inspect(), "editor:dirty-cancel"))
			app.waitFor(func(s []fluidui.WidgetInfo) bool { return !findConstructorWidget(s, "editor:dirty-dialog").Open })
			for range len("if {") {
				app.input(automation.InputEvent{Type: "key", Key: "backspace"})
			}
			app.typeText("println(\"kept\")\n")
			state = app.askToClose()
			app.click(app.widget(state, "editor:dirty-save"))
			app.waitForExit()
			waitForText(t, source, `println("kept")`)
		})
	}
}

func lineOf(t *testing.T, path, text string) int {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	before, _, found := strings.Cut(string(data), text)
	if !found {
		t.Fatalf("%s lacks %q", path, text)
	}
	return strings.Count(before, "\n") + 1
}

// TestLiveConsoleProblem opens a project the way wails3 edit does when its Go does
// not parse, with the error in the Console. Set FLUIDUI_CONSTRUCTOR_LIVE and
// FLUIDUI_CONSTRUCTOR_WAILS3 to built binaries.
func TestLiveConsoleProblem(t *testing.T) {
	wails3 := liveWails3Path()
	if wails3 == "" {
		t.Skip("set FLUIDUI_CONSTRUCTOR_WAILS3 to an absolute wails3 binary path")
	}
	t.Setenv("PATH", filepath.Dir(wails3)+string(os.PathListSeparator)+os.Getenv("PATH"))
	failingEditors(t)
	view, source := liveCodeProject(t, "borealis", "light")
	broken := strings.Replace(liveCodeModel, "return nil\n}", "return nil", 1)
	if err := os.WriteFile(source, []byte(broken), 0o644); err != nil {
		t.Fatal(err)
	}
	app := launchProject(t, view, "--width=1440", "--height=900", "--problem=views/notes.go:9:12: expected '}', found 'EOF'")
	app.showStage("test")
	state := app.waitFor(func(s []fluidui.WidgetInfo) bool { return !findConstructorWidget(s, "editor:console-banner").Hidden })
	app.settled()
	app.screenshot("console-problem.png")

	// Open file goes to the panel, which needs no editor, even for a file that does not parse.
	app.click(app.widget(state, "editor:console-action"))
	app.waitLong(func(s []fluidui.WidgetInfo) bool { return strings.HasPrefix(panelText(s), "package views") })
	app.settled()
	app.screenshot("console-no-editor.png")

	// Fixed in another editor, the Console's error goes too.
	if err := os.WriteFile(source, []byte(liveCodeModel), 0o644); err != nil {
		t.Fatal(err)
	}
	app.waitLong(func(s []fluidui.WidgetInfo) bool { return findConstructorWidget(s, "editor:console-banner").Hidden })
	app.settled()
	app.screenshot("console-fixed.png")
}

func waitForGone(t *testing.T, path, text string) {
	t.Helper()
	deadline := time.Now().Add(6 * time.Second)
	for {
		data, _ := os.ReadFile(path)
		if !strings.Contains(string(data), text) {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("%s still has %q:\n%s", path, text, data)
		}
		time.Sleep(30 * time.Millisecond)
	}
}
