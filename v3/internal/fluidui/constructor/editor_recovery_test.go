package constructor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// stepRecovery runs the copy's clock on: the first look notices the work, and the copy
// is written once it has stayed unsaved for recoveryEvery.
func stepRecovery(e *Editor) {
	now := time.Now()
	e.tickRecovery(now)
	e.tickRecovery(now.Add(recoveryEvery + time.Millisecond))
}

func renameWindow(t *testing.T, e *Editor, title string) {
	t.Helper()
	if err := e.Document.SetWindowTitle(e.Document.Project.Windows[0].ID, title); err != nil {
		t.Fatal(err)
	}
}

// reopen is Constructor starting again on the same view, after it stopped.
func reopen(t *testing.T, view string, code GoCode) *Editor {
	t.Helper()
	doc, err := Load(view)
	if err != nil {
		t.Fatal(err)
	}
	e, err := NewEditor(doc, fluidui.NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	e.SetPath(view)
	if code != nil {
		e.SetCode(code)
	}
	layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})
	e.Tick()
	return e
}

// Unsaved design work is copied outside the project, and the copy goes once it is saved.
func TestUnsavedWorkIsCopiedUntilSaved(t *testing.T) {
	e, _, view := quickFixture(t)
	renameWindow(t, e, "Copied")
	stepRecovery(e)
	file := recoveryFile(view)
	data, err := os.ReadFile(file)
	if err != nil || !strings.Contains(string(data), "Copied") {
		t.Fatalf("no copy at %s: %v", file, err)
	}
	if strings.HasPrefix(file, filepath.Dir(view)) {
		t.Fatal("the copy went into the project")
	}
	if err := e.SaveProject(view); err != nil {
		t.Fatal(err)
	}
	stepRecovery(e)
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Fatalf("the copy outlived the save: %v", err)
	}
}

// Opening the view again offers the copy, and Restore brings the work back unsaved.
func TestRestoreBringsBackUnsavedDesign(t *testing.T) {
	e, _, view := quickFixture(t)
	renameWindow(t, e, "Before the crash")
	stepRecovery(e)
	again := reopen(t, view, nil)
	if again.recovery.offer == nil || again.recovery.toast == "" {
		t.Fatal("nothing offered the copy back")
	}
	again.restoreRecovery()
	if title := again.Document.Project.Windows[0].Title; title != "Before the crash" {
		t.Fatalf("the window is called %q", title)
	}
	if !again.Document.Dirty() {
		t.Fatal("restored work was saved without being asked")
	}
	if got := again.Document.UndoLabel(); got != "Restore unsaved work" {
		t.Fatalf("Undo would take back %q", got)
	}
	if _, err := os.Stat(recoveryFile(view)); !os.IsNotExist(err) {
		t.Fatal("the copy stayed after everything was restored")
	}
}

// A view saved by something else since is not replaced, and the copy is kept aside.
func TestRestoreLeavesAViewChangedSince(t *testing.T) {
	e, _, view := quickFixture(t)
	renameWindow(t, e, "Lost?")
	stepRecovery(e)
	data, err := os.ReadFile(view)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(view, append(data, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
	again := reopen(t, view, nil)
	again.restoreRecovery()
	if title := again.Document.Project.Windows[0].Title; title == "Lost?" {
		t.Fatal("the newer view was replaced")
	}
	if !strings.Contains(again.Status, "kept at") {
		t.Fatalf("status %q", again.Status)
	}
	kept, _ := filepath.Glob(filepath.Join(filepath.Dir(recoveryFile(view)), "*-kept-*.json"))
	if len(kept) == 0 {
		t.Fatal("the copy was not kept")
	}
}

// Closing the offer discards the copy.
func TestClosingTheOfferDiscardsTheCopy(t *testing.T) {
	e, _, view := quickFixture(t)
	renameWindow(t, e, "Unwanted")
	stepRecovery(e)
	again := reopen(t, view, nil)
	again.discardRecovery()
	if _, err := os.Stat(recoveryFile(view)); !os.IsNotExist(err) {
		t.Fatal("the copy stayed")
	}
	if again.Document.Project.Windows[0].Title == "Unwanted" {
		t.Fatal("discarded work came back")
	}
}

// Unsaved Go comes back as unsaved text in its tab.
func TestRestoreBringsBackUnsavedCode(t *testing.T) {
	e, code, view := quickFixture(t)
	if err := os.WriteFile(filepath.Join(filepath.Dir(view), "go.mod"), []byte("module x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	openPanel(t, e, func() { e.openFile("notes", 0) })
	typed := e.code.panel.shown + "\n// not saved yet\n"
	typeInto(t, e, codeSource, typed)
	stepRecovery(e)
	again := reopen(t, view, code)
	if again.recovery.offer == nil || len(again.recovery.offer.Code) != 1 {
		t.Fatalf("offer %+v", again.recovery.offer)
	}
	again.restoreRecovery()
	if !again.code.dirty() || again.widgets[codeSource].Text != typed {
		t.Fatalf("the text is %q; status %q", again.widgets[codeSource].Text, again.Status)
	}
	if !viewdoc.IsViewFile(view) {
		t.Fatal("fixture")
	}
}

func pressToast(t *testing.T, e *Editor, id string) {
	t.Helper()
	w, ok := e.UI.Lookup(id)
	if !ok || w.OnEvent == nil {
		t.Fatalf("no %s", id)
	}
	w.OnEvent(fluidui.Event{Type: fluidui.Click, ID: id})
	e.Tick()
}

// The toast's own Restore button restores: the toaster takes the toast down before it
// runs the action, which must not count as closing it.
func TestTheToastsRestoreButtonRestores(t *testing.T) {
	e, _, view := quickFixture(t)
	renameWindow(t, e, "From the toast")
	stepRecovery(e)
	again := reopen(t, view, nil)
	pressToast(t, again, again.recovery.toast+"::action")
	if title := again.Document.Project.Windows[0].Title; title != "From the toast" {
		t.Fatalf("the window is called %q; status %q", title, again.Status)
	}
}

// Its Dismiss button discards the copy.
func TestTheToastsDismissButtonDiscards(t *testing.T) {
	e, _, view := quickFixture(t)
	renameWindow(t, e, "Dismissed")
	stepRecovery(e)
	again := reopen(t, view, nil)
	pressToast(t, again, again.recovery.toast+"::close")
	again.Tick()
	if _, err := os.Stat(recoveryFile(view)); !os.IsNotExist(err) {
		t.Fatal("the copy stayed")
	}
}

// More toasts than show at once queue behind the offer, and take nothing from it.
func TestOtherToastsLeaveTheOffer(t *testing.T) {
	e, _, view := quickFixture(t)
	renameWindow(t, e, "Still offered")
	stepRecovery(e)
	again := reopen(t, view, nil)
	for i := 0; i < 4; i++ {
		if _, err := again.notices.toaster.Add(fluidui.ToastOptions{Description: "other", Persistent: true}); err != nil {
			t.Fatal(err)
		}
	}
	again.Tick()
	if again.recovery.offer == nil {
		t.Fatal("the offer went")
	}
	if _, err := os.Stat(recoveryFile(view)); err != nil {
		t.Fatal("the copy went")
	}
}

// Unsaved work, and typing that has paused, ask for the Tick that acts on them.
func TestPendingWorkWakesTheWindow(t *testing.T) {
	e, _, _ := quickFixture(t)
	renameWindow(t, e, "Pending")
	e.Tick()
	if wait := e.recoveryWait(time.Now()); wait < 0 || wait > recoveryEvery {
		t.Fatalf("recovery waits %v", wait)
	}
	if next := e.NextTick(); next < 0 || next > recoveryEvery {
		t.Fatalf("NextTick %v", next)
	}
}

// A tab that showed one method comes back as that method's edit inside its file.
func TestRestoreBringsBackAnUnsavedMethod(t *testing.T) {
	e, code, view := quickFixture(t)
	if err := os.WriteFile(filepath.Join(filepath.Dir(view), "go.mod"), []byte("module x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	openPanel(t, e, func() { e.openCode("notes.publish") })
	if e.code.panel.file {
		t.Fatal("fixture: not a method panel")
	}
	typed := strings.Replace(e.code.panel.shown, "return nil", "return errors.New(\"later\")", 1)
	typeInto(t, e, codeSource, typed)
	stepRecovery(e)
	again := reopen(t, view, code)
	again.restoreRecovery()
	text := again.widgets[codeSource].Text
	if !again.code.dirty() || !strings.Contains(text, `errors.New("later")`) || !strings.Contains(text, "type Notes struct") {
		t.Fatalf("the text is %q; status %q", text, again.Status)
	}
}
