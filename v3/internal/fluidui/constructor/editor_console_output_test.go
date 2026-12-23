package constructor

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestAFixedProblemLeavesTheConsole(t *testing.T) {
	e := consoleEditor(t)
	e.ConsolePrint("earlier output")
	e.ConsoleProblem("views/notes.go:7:3: expected ')', found '{'")
	e.console.compileFixed()
	if e.console.banner.kind != noBanner || slices.ContainsFunc(e.console.lines, func(line string) bool { return strings.Contains(line, "expected") }) {
		t.Fatalf("banner %+v, lines %q", e.console.banner, e.console.lines)
	}
	if !slices.Contains(e.console.lines, "earlier output") {
		t.Fatalf("took other output with it: %q", e.console.lines)
	}
}

func TestAReplacedProblemLeavesOneLine(t *testing.T) {
	e := consoleEditor(t)
	e.ConsoleProblem("views/notes.go:7:3: one")
	e.console.compileStillFails(errors.New("views/notes.go:9:1: two"))
	if slices.Contains(e.console.lines, "views/notes.go:7:3: one") || !slices.Contains(e.console.lines, "views/notes.go:9:1: two") {
		t.Fatalf("lines %q", e.console.lines)
	}
}

func TestACommandsErrorIsAnswered(t *testing.T) {
	e := consoleEditor(t)
	job := running(e, BuildJob, "views/notes.go:7:3: undefined: x")
	job.end(e, errors.New("exit status 1"))
	e.console.compileFixed()
	last := e.console.lines[len(e.console.lines)-1]
	if e.console.banner.kind != noBanner || !strings.HasPrefix(last, "Fixed: views/notes.go:7:3") {
		t.Fatalf("banner %+v, last line %q", e.console.banner, last)
	}
}

func TestToolkitNoiseIsKeptOutOfTheOutput(t *testing.T) {
	e := consoleEditor(t)
	theme := `(notes-dev:10950): Gtk-WARNING **: 15:11:30.203: Theme parser error: gtk.css:1934:42-61: No property named "-gtk-outline-radius"`
	running(e, RunJob, "task: [run] ./bin/x-dev", "", theme, "", "", theme, "", "the app said this", "", "and this",
		"(notes-dev:10950): Gtk-CRITICAL **: 15:11:30.203: gtk_widget_show: assertion failed",
		"(notes-dev:10950): Gtk-WARNING **: 15:11:30.203: cannot open display: :9",
		"(notes-dev:10950): GLib-GObject-WARNING **: 15:11:30.203: value out of range")
	layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})
	shown := strings.Join(e.console.lines, "\n")
	if strings.Contains(shown, "Theme parser") || strings.Contains(shown, "out of range") {
		t.Fatalf("noise shown:\n%s", shown)
	}
	for _, want := range []string{"the app said this\n\nand this", "Gtk-CRITICAL", "cannot open display"} {
		if !strings.Contains(shown, want) {
			t.Fatalf("lost %q:\n%s", want, shown)
		}
	}
	if strings.Contains(shown, "\n\n\n") || strings.Contains(shown, "x-dev\n\n") {
		t.Fatalf("the noise's blank lines stayed:\n%s", shown)
	}
	button := editorInfo(e, "editor:console-noise")
	if button.Hidden || button.Text != "Show 3 hidden" {
		t.Fatalf("button %+v", button)
	}
	editorClick(t, e, "editor:console-noise")
	if !strings.Contains(strings.Join(e.console.lines, "\n"), "Theme parser") {
		t.Fatal("show all did not")
	}
	layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})
	if !editorInfo(e, "editor:console-noise").Hidden {
		t.Fatal("the button stayed with nothing to show")
	}
}
