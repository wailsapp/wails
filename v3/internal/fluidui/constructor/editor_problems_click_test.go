package constructor

import (
	"os"
	"path/filepath"
	"testing"
)

// Pressing a problem with its file already open in the panel puts the caret on its line,
// which is how a person mid-fix comes back to the error.
func TestPressingAProblemGoesToItsLine(t *testing.T) {
	e, code, view := quickFixture(t)
	if err := os.WriteFile(filepath.Join(filepath.Dir(view), "go.mod"), []byte("module x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	mainFile(e, code)
	e.console.banner = consoleBanner{kind: compileBanner, action: "Open file", file: "main.go", line: 3}
	e.bannerAction()
	e.Tick()
	if e.code.panel == nil {
		t.Fatalf("no panel: %s", e.Status)
	}
	e.console.issues = []compileIssue{{file: "main.go", line: 4, message: "undefined: y"}}
	e.problemsShown = ""
	e.ShowStage(stageCode)
	e.Tick()
	e.Tick()
	editorClick(t, e, "problems:row:0")
	e.Tick()
	if got := caretLine(e); got != 4 {
		t.Fatalf("caret on line %d; status %q", got, e.Status)
	}
}
