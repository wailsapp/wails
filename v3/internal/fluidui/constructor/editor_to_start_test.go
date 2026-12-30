package constructor

import "testing"

// A project had no way back to the Start screen, though the tour's finish sends people
// to its Examples.
func TestStartScreenClosesTheProjectAsQuittingWould(t *testing.T) {
	f := tourFixture(t)
	e := f.e
	e.OnStartScreen = true
	if state := e.MenuStates()["start"]; state.Disabled {
		t.Fatal("File has no Start Screen")
	}
	e.RunMenuCommand("start")
	if start, examples := e.StartAfterClose(); !start || examples || !e.Closing() {
		t.Fatalf("start %v examples %v closing %v", start, examples, e.Closing())
	}
}

func TestStartScreenAsksAboutUnsavedWorkAndCancelStays(t *testing.T) {
	f := tourFixture(t)
	e := f.e
	e.OnStartScreen = true
	e.selectNode(e.design().CurrentWindow().Root.ID)
	e.insert("button")
	if !e.Unsaved() {
		t.Fatal("nothing unsaved")
	}
	e.GoToStart(false)
	if e.Closing() {
		t.Fatal("closed over unsaved work")
	}
	e.resolvePendingOpen("cancel")
	e.RequestClose() // a later quit, answered, is only a quit
	e.resolvePendingOpen("discard")
	if start, _ := e.StartAfterClose(); !e.Closing() || start {
		t.Fatalf("closing %v, start %v", e.Closing(), start)
	}
	// A quit while the Start screen's question is still open is only a quit too.
	e.closing = false
	e.GoToStart(false)
	e.RequestClose()
	e.resolvePendingOpen("discard")
	if start, _ := e.StartAfterClose(); !e.Closing() || start {
		t.Fatalf("closing %v, start %v", e.Closing(), start)
	}
}

func TestTheFinishOffersEveryTutorial(t *testing.T) {
	f := tourFixture(t)
	e := f.e
	e.OnStartScreen = true
	if err := e.ShowTourStep(tourFinish); err != nil {
		t.Fatal(err)
	}
	f.settle(t)
	if e.tour.view.secondary != "All tutorials" {
		t.Fatalf("the finish offers %q", e.tour.view.secondary)
	}
	f.press(t, tourSkip)
	// The practice project is saved on the way, so nothing stops to ask about it.
	if e.Document.Dirty() {
		t.Fatal("left the practice project unsaved")
	}
	if start, examples := e.StartAfterClose(); !start || examples {
		t.Fatalf("start %v examples %v", start, examples)
	}
}
