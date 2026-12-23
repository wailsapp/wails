package constructor

import (
	"errors"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func noticeTexts(e *Editor) []string {
	var texts []string
	for _, s := range e.notices.toaster.State() {
		texts = append(texts, s.Description)
	}
	return texts
}

// There is no status bar: what an action did is a toast, the next replacing it, a
// problem stays as long as it lasts, and hints say nothing.
func TestTheEditorSpeaksInToastsNotAStatusBar(t *testing.T) {
	e := editorFixture(t)
	layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})
	e.Tick()
	if got := noticeTexts(e); len(got) != 0 {
		t.Fatalf("the opening hint is a toast: %q", got)
	}
	e.Status = "Saved"
	e.Tick()
	if got := noticeTexts(e); len(got) != 1 || got[0] != "Saved" {
		t.Fatalf("after Saved the toasts are %q", got)
	}
	e.Status = "Undid Move"
	e.Tick()
	if got := noticeTexts(e); len(got) != 1 || got[0] != "Undid Move" {
		t.Fatalf("a second saying did not replace the first: %q", got)
	}
	e.Status = stageHint(stageCode)
	e.Tick()
	if got := noticeTexts(e); len(got) != 0 {
		t.Fatalf("a stage hint is a toast: %q", got)
	}
	e.canvasErr = errors.New("the canvas cannot draw")
	e.Tick()
	if got := noticeTexts(e); len(got) != 1 || got[0] != "the canvas cannot draw" {
		t.Fatalf("a problem is not shown: %q", got)
	}
	e.canvasErr = nil
	e.Tick()
	if got := noticeTexts(e); len(got) != 0 {
		t.Fatalf("a problem put right stays: %q", got)
	}
}

// A job that starts says so once: its own toast, which lasts as long as it runs, and
// not a second, brief one with the same words.
func TestAJobIsOneToast(t *testing.T) {
	e := editorFixture(t)
	layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})
	e.Tick()
	for _, kind := range []JobKind{PackageJob, BuildJob, RunJob} {
		e.StartJob(kind, &fakeJob{}, "wails3 task")
		e.Tick()
		if got := noticeTexts(e); len(got) != 1 {
			t.Fatalf("%v: the toasts are %q, want the job's alone", kind, got)
		}
		e.console.job = nil
		e.Status = "Done"
		e.Tick()
	}
}
