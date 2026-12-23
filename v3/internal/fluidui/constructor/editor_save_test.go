package constructor

import (
	"errors"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// unsavedBoth has text in the editor and a change to the design, both unsaved.
func unsavedBoth(t *testing.T) (*Editor, *fakeCode) {
	t.Helper()
	e, code, _ := quickFixture(t)
	openPanel(t, e, func() { e.openFile("notes", 0) })
	e.Tick()
	if err := e.UI.Focus(codeSource); err != nil {
		t.Fatal(err)
	}
	e.UI.TextInput("x")
	if err := e.Document.Update(e.Document.Selected, "Dirty", func(n *viewdoc.Node) { n.Name = "changed" }); err != nil {
		t.Fatal(err)
	}
	if !e.code.dirty() || !e.Document.Dirty() {
		t.Fatalf("code %v, design %v", e.code.dirty(), e.Document.Dirty())
	}
	return e, code
}

func navShows(e *Editor, id string) bool {
	for _, item := range e.navItems() {
		if item.id == id {
			return true
		}
	}
	return false
}

func TestSaveAllSavesDesignAndCodeTogether(t *testing.T) {
	e, code := unsavedBoth(t)
	e.saveAll()
	if e.Unsaved() {
		t.Fatalf("code %v, design %v", e.code.dirty(), e.Document.Dirty())
	}
	if code.written == "" {
		t.Fatal("the code was not written")
	}
	if !strings.Contains(e.Status, "Saved design and code") {
		t.Fatalf("status %q", e.Status)
	}
}

func TestSaveAllShowsWhereverAnythingIsUnsaved(t *testing.T) {
	skipSlow(t)
	for name, dirty := range map[string]func(*Editor){
		"code": func(e *Editor) {},
		"design": func(e *Editor) {
			e.code.panel.shown = e.widgets[codeSource].Text
		},
	} {
		for _, s := range []stage{stageDesign, stageCode, stageTest, stageDeploy} {
			e, _ := unsavedBoth(t)
			dirty(e)
			if name == "code" {
				if err := e.SaveProject(e.Path); err != nil {
					t.Fatal(err)
				}
			}
			e.ShowStage(s)
			e.Tick()
			if !navShows(e, "save") || e.widgets["editor:save"].Disabled {
				t.Fatalf("%s unsaved: no Save all on %s", name, s)
			}
		}
	}
	e, _ := unsavedBoth(t)
	e.saveAll()
	e.Tick()
	if !navShows(e, "save") || !e.widgets["editor:save"].Disabled {
		t.Fatal("Save all should be there, and off, with nothing to save")
	}
}

func TestPrimarySIsSaveAllEverywhere(t *testing.T) {
	for _, focus := range []string{codeSource, ""} {
		e, code := unsavedBoth(t)
		if focus == "" {
			if err := e.UI.Focus(""); err != nil {
				e.UI.FocusWidget("")
			}
		}
		if err := e.UI.KeyDownWithModifiers(fluidui.KeyS, fluidui.Modifiers{Meta: true}); err != nil {
			t.Fatal(err)
		}
		if e.Unsaved() || code.written == "" {
			t.Fatalf("focus %q: unsaved %v", focus, e.Unsaved())
		}
	}
}

func TestACodeFailureSaysSoAndTheDesignStillSaves(t *testing.T) {
	e, code := unsavedBoth(t)
	code.fail = errors.New("disk full")
	text := e.widgets[codeSource].Text
	e.saveAll()
	if e.Document.Dirty() {
		t.Fatal("the design was lost to the code's failure")
	}
	if !e.code.dirty() || e.widgets[codeSource].Text != text {
		t.Fatal("the unsaved text was lost")
	}
	if !strings.Contains(e.Status, "Code not saved: disk full") || !strings.Contains(e.Status, "Saved design") {
		t.Fatalf("status %q", e.Status)
	}
}

func TestADesignFailureSaysSoAndTheCodeStillSaves(t *testing.T) {
	e, code := unsavedBoth(t)
	e.Path = e.Path + "/not/a/folder/x.view.json"
	e.saveAll()
	if code.written == "" {
		t.Fatal("the code was lost to the design's failure")
	}
	if !e.Document.Dirty() {
		t.Fatal("the design reads as saved")
	}
	if !strings.Contains(e.Status, "Design not saved") || !strings.Contains(e.Status, "Saved code") {
		t.Fatalf("status %q", e.Status)
	}
}

func TestTheUnsavedDialogUsesTheSameSave(t *testing.T) {
	e, code := unsavedBoth(t)
	e.RequestClose()
	if label := e.widgets["editor:dirty-save"].Text; label != "Save all" {
		t.Fatalf("the dialog says %q", label)
	}
	e.resolvePendingOpen("save")
	if !e.Closing() || e.Unsaved() || code.written == "" {
		t.Fatalf("closing %v, unsaved %v", e.Closing(), e.Unsaved())
	}
}

func TestTheDialogStaysOpenAndNamesThePartThatFailed(t *testing.T) {
	e, code := unsavedBoth(t)
	e.RequestClose()
	code.fail = errors.New("disk full")
	e.resolvePendingOpen("save")
	if e.Closing() {
		t.Fatal("closed over unsaved text")
	}
	if content := e.widgets["editor:dirty-dialog"].Content; !strings.Contains(content, "Code not saved: disk full") {
		t.Fatalf("dialog %q", content)
	}
}

func TestDotsFollowWhatIsUnsaved(t *testing.T) {
	e, _ := unsavedBoth(t)
	if e.stageBadge(stageDesign).A == 0 || e.stageBadge(stageCode).A == 0 {
		t.Fatal("unsaved work with no dot")
	}
	e.saveAll()
	if e.stageBadge(stageDesign).A != 0 || e.stageBadge(stageCode).A != 0 {
		t.Fatal("a dot on saved work")
	}
}

func TestThereIsOneSave(t *testing.T) {
	e, _ := unsavedBoth(t)
	for _, w := range e.UI.Inspect() {
		if strings.HasPrefix(w.ID, "code:") && strings.Contains(w.ID, "save") {
			t.Fatalf("a second Save: %s", w.ID)
		}
	}
	if got := e.widgets["editor:save"].Text; got != "Save all" {
		t.Fatalf("navbar says %q", got)
	}
}

// Run, Build and Package run what is on screen, so they save what Save all saves.
func TestRunSavesBothFirst(t *testing.T) {
	e, code := unsavedBoth(t)
	ran := false
	e.startJob(func() { ran = true })
	if !ran || e.Unsaved() || code.written == "" {
		t.Fatalf("ran %v, unsaved %v", ran, e.Unsaved())
	}
}

func TestRunStopsAtWhatCouldNotBeSaved(t *testing.T) {
	e, code := unsavedBoth(t)
	code.fail = errors.New("disk full")
	ran := false
	e.startJob(func() { ran = true })
	if ran {
		t.Fatal("ran without the unsaved text")
	}
	if !strings.Contains(e.Status, "Code not saved") {
		t.Fatalf("status %q", e.Status)
	}
}
