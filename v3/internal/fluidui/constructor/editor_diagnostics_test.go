package constructor

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// fakeDiagnoser is a language server that is told text and says what it finds.
type fakeDiagnoser struct {
	*fakeCode
	mu      sync.Mutex
	synced  map[string]string
	dropped []string
	stamp   uint64
	found   []Diagnostic
}

func (f *fakeDiagnoser) SyncText(_, file, text string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.synced[file] = text
	return nil
}

func (f *fakeDiagnoser) DropText(_, file string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.dropped = append(f.dropped, file)
	return nil
}

func (f *fakeDiagnoser) Diagnostics(_ string, since uint64) (uint64, []Diagnostic, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.stamp == since {
		return since, nil, false
	}
	return f.stamp, append([]Diagnostic(nil), f.found...), true
}

func (f *fakeDiagnoser) report(found ...Diagnostic) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.stamp++
	f.found = found
}

func (f *fakeDiagnoser) text(file string) (string, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	text, ok := f.synced[file]
	return text, ok
}

func diagnosticsEditor(t *testing.T) (*Editor, *fakeDiagnoser, string) {
	t.Helper()
	e, code, view := quickFixture(t)
	dir := filepath.Dir(view)
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	d := &fakeDiagnoser{fakeCode: code, synced: map[string]string{}}
	e.SetCode(d)
	openPanel(t, e, func() { e.openFile("notes", 0) })
	e.ShowStage(stageCode)
	e.Tick()
	return e, d, dir
}

func tickFor(t *testing.T, e *Editor, what string, ready func() bool) {
	t.Helper()
	deadline := time.Now().Add(3 * time.Second)
	for !ready() {
		if time.Now().After(deadline) {
			t.Fatalf("%s never happened; status %q", what, e.Status)
		}
		time.Sleep(5 * time.Millisecond)
		e.Tick()
	}
}

// Text is checked as it is typed, unsaved, and what the server finds is a problem
// that opens at its line like a compile error.
func TestProblemsFollowTheCodeAsItIsTyped(t *testing.T) {
	e, d, dir := diagnosticsEditor(t)
	file := e.code.panel.method.File
	typeInto(t, e, codeSource, wholeFile+"\nfunc broken() { z }\n")
	tickFor(t, e, "the text reaching the server", func() bool {
		text, ok := d.text(file)
		return ok && strings.Contains(text, "func broken()")
	})
	d.report(Diagnostic{File: filepath.Join(dir, "notes.go"), Line: 9, Message: "undefined: z"})
	tickFor(t, e, "the problem showing", func() bool {
		w, ok := e.UI.Lookup("problems:row:0")
		return ok && w.Text == "notes.go:9  undefined: z"
	})
	// A table, not a centred label: named columns, and each row drawn in them.
	if _, ok := e.UI.Lookup("problems:head"); !ok {
		t.Error("the problems have no header naming the columns")
	}
	if row, _ := e.UI.Lookup("problems:row:0"); row.PaintControl == nil {
		t.Error("a problem is drawn as a button's centred label, not as a row of columns")
	}
	d.report()
	tickFor(t, e, "the problem going once fixed", func() bool {
		_, ok := e.UI.Lookup("problems:row:0")
		return !ok
	})
	if _, ok := e.UI.Lookup("problems:head"); ok {
		t.Error("the header stays when there are no problems")
	}
}

// Typing that keeps on is given to the server once it pauses, not for every key.
func TestTextWaitsForTypingToPause(t *testing.T) {
	e, d, _ := diagnosticsEditor(t)
	file := e.code.panel.method.File
	tickFor(t, e, "the opened text reaching the server", func() bool {
		_, ok := d.text(file)
		return ok
	})
	typeInto(t, e, codeSource, wholeFile+"// a")
	typeInto(t, e, codeSource, wholeFile+"// ab")
	if text, _ := d.text(file); strings.Contains(text, "// a") {
		t.Fatal("sent before typing paused")
	}
	tickFor(t, e, "the last text", func() bool {
		text, _ := d.text(file)
		return strings.HasSuffix(text, "// ab")
	})
}

// Closing the file hands it back, so that text never saved stops being checked.
func TestClosingCodeHandsTheFileBack(t *testing.T) {
	e, d, _ := diagnosticsEditor(t)
	file := e.code.panel.method.File
	tickFor(t, e, "the text reaching the server", func() bool {
		_, ok := d.text(file)
		return ok
	})
	e.code.closeAll()
	tickFor(t, e, "the file being handed back", func() bool {
		d.mu.Lock()
		defer d.mu.Unlock()
		return len(d.dropped) == 1 && d.dropped[0] == file
	})
}

// A compile error and the server saying the same line are one problem; warnings say
// what they are, and files outside the project are not its problems.
func TestProblemsJoinCompileErrorsAndDiagnostics(t *testing.T) {
	e, _, dir := diagnosticsEditor(t)
	e.console.issues = []compileIssue{{file: "main.go", line: 4, message: "undefined: y"}}
	e.code.diagnostics.found = []Diagnostic{
		{File: filepath.Join(dir, "main.go"), Line: 4, Message: "undefined: y (gopls)"},
		{File: filepath.Join(dir, "notes.go"), Line: 2, Message: "x declared and not used", Warning: true},
		{File: filepath.Join(filepath.Dir(dir), "elsewhere.go"), Line: 1, Message: "not ours"},
	}
	got := e.problems()
	if len(got) != 2 {
		t.Fatalf("problems: %+v", got)
	}
	if got[0].message != "undefined: y" || got[1].file != "notes.go" || got[1].message != "warning: x declared and not used" {
		t.Fatalf("problems: %+v", got)
	}
}

// Typing that has paused, and a server still checking, ask for the Tick that acts on
// them, so that nothing waits for the next key or move of the mouse.
func TestDiagnosticsWakeTheWindow(t *testing.T) {
	e, d, _ := diagnosticsEditor(t)
	file := e.code.panel.method.File
	typeInto(t, e, codeSource, wholeFile+"// pause here")
	if wait := e.code.diagnosticsWait(time.Now()); wait < 0 || wait > diagnoseWait {
		t.Fatalf("waiting to send: %v", wait)
	}
	tickFor(t, e, "the text reaching the server", func() bool {
		text, _ := d.text(file)
		return strings.HasSuffix(text, "// pause here")
	})
	if wait := e.code.diagnosticsWait(time.Now()); wait != consolePoll {
		t.Fatalf("following the server: %v", wait)
	}
	if next := e.NextTick(); next < 0 || next > consolePoll {
		t.Fatalf("NextTick %v", next)
	}
}
