package constructor

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// The guards count allocations, not time, so that a loaded machine cannot fail them.
// Each limit is about twice what the editor needs now, and a fraction of what it
// needed before (history/constructor-port-editor-performance.md).

func guardEditor(t *testing.T) *Editor {
	t.Helper()
	skipSlow(t)
	verifyDocumentEncoding = false // it encodes at every use, which is what is measured
	t.Cleanup(func() { verifyDocumentEncoding = true })
	return perfEditor(t, 10, 300)
}

// An idle frame encodes nothing: Dirty, asked twice in every frame, compares the
// encoding kept from the last edit. It took 279,000 allocations at this size.
func TestAnIdleFrameAtTenPagesOfThreeHundredEncodesNothing(t *testing.T) {
	e := guardEditor(t)
	if got := testing.AllocsPerRun(5, func() { e.Tick() }); got > 2000 {
		t.Fatalf("an idle frame makes %.0f allocations", got)
	}
}

// A property edit copies the project directly and encodes it once. The document's share
// took 387,000 allocations at this size, and the whole frame 828,000.
func TestAPropertyEditAtTenPagesOfThreeHundredStaysInBounds(t *testing.T) {
	e := guardEditor(t)
	id := perfTarget(e)
	e.Document.Select(id, false)
	perfSettle(e)
	i := 0
	edit := func() {
		i++
		if err := e.Document.Update(id, "Set Text", func(n *viewdoc.Node) { n.Props["text"] = strings.Repeat("x", i%7+1) }); err != nil {
			t.Fatal(err)
		}
	}
	if got := testing.AllocsPerRun(5, edit); got > 200_000 {
		t.Fatalf("the document's share of a property edit makes %.0f allocations", got)
	}
	if got := testing.AllocsPerRun(5, func() { edit(); e.Tick() }); got > 500_000 {
		t.Fatalf("a property edit and its frame make %.0f allocations", got)
	}
}

// What the document keeps of its encoding follows the project however it changes,
// through an edit or in place, so Dirty and the undo step are always of what is there.
func TestTheKeptEncodingFollowsTheProject(t *testing.T) {
	d := copyDocument(t)
	if d.Dirty() {
		t.Fatal("a new document is unsaved")
	}
	saved, _ := json.Marshal(d.Project)
	d.saved = saved
	d.Node("intro").Props["text"] = "Changed in place"
	if !d.Dirty() {
		t.Fatal("a change made in place is not seen")
	}
	if err := d.Update("heading", "Set Text", func(n *viewdoc.Node) { n.Props["text"] = "Edited" }); err != nil {
		t.Fatal(err)
	}
	if !d.Undo() || d.Node("intro").Props["text"] != "Changed in place" || d.Node("heading").Props["text"] == "Edited" {
		t.Fatal("undo did not go back to what was there before the edit")
	}
	d.Node("intro").Props["text"] = "A product manager's summary"
	now, _ := json.Marshal(d.Project)
	if kept, _ := d.encoding(); string(kept) != string(now) {
		t.Fatal("the kept encoding is not of the project")
	}
}

// On a large window the Problems count waits while edits come one after another, and
// counts once they pause; on a small one it counts at every edit.
func TestTheProblemsCountWaitsForEditsToPauseOnALargeWindow(t *testing.T) {
	skipSlow(t)
	clock := time.Now() // stands still until the test moves it, however slow the machine
	problemsClock = func() time.Time { return clock }
	t.Cleanup(func() { problemsClock = time.Now })
	e := perfEditor(t, 1, problemsSettleSize+50)
	id := perfTarget(e)
	count := func() int { n, _ := e.problemsCount(); return n }
	before := count()
	// A button with nothing on it is a problem.
	button, err := e.Document.Add(e.Document.Parent(id).ID, -1, "button")
	if err != nil {
		t.Fatal(err)
	}
	if err := e.Document.Update(button, "Set Text", func(n *viewdoc.Node) { n.Props["label"] = ""; n.Props["text"] = "" }); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	// The first edit after a pause was counted; these came straight after it.
	held := count()
	if wait := e.NextTick(); wait < 0 || wait > problemsSettle {
		t.Fatalf("the editor waits %v for the count put off", wait)
	}
	clock = clock.Add(problemsSettle) // the edits have paused
	e.Tick()
	if held != before {
		t.Fatalf("an edit straight after a count was counted at once: %d, then %d", before, held)
	}
	if after := count(); after <= before {
		t.Fatalf("the count stayed %d after the edits paused", after)
	}
	if e.problemsWait(clock) >= 0 {
		t.Fatal("a count is still due after counting")
	}

	small := editorFixture(t)
	small.Document.Select("save", false)
	small.Tick()
	n0, _ := small.problemsCount()
	if err := small.Document.Update("save", "Set Label", func(n *viewdoc.Node) { n.Props["label"] = "" }); err != nil {
		t.Fatal(err)
	}
	if err := small.Document.Update("cancel", "Set Label", func(n *viewdoc.Node) { n.Props["label"] = "" }); err != nil {
		t.Fatal(err)
	}
	small.Tick()
	if n1, _ := small.problemsCount(); n1 == n0 || small.problemsWait(clock) >= 0 {
		t.Fatalf("on a small window the count went from %d to %d, or was put off", n0, n1)
	}
}

// An edit to the design leaves the Library's components as they are: they are not
// built again unless what they offer changes.
func TestAnEditLeavesTheLibrarysComponentsAsTheyAre(t *testing.T) {
	e := editorFixture(t)
	if e.libraryTab == "Layers" {
		t.Skip("the Library opens on Layers")
	}
	e.Tick()
	card, ok := e.UI.Lookup("editor:library")
	if !ok {
		t.Fatal("the Library has no components")
	}
	if err := e.Document.Update("heading", "Set Text", func(n *viewdoc.Node) { n.Props["text"] = "Another" }); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	if again, _ := e.UI.Lookup("editor:library"); again != card {
		t.Fatal("an edit built the Library's components again")
	}
	e.filter, e.libraryDirty = "but", true
	e.Tick()
	if again, _ := e.UI.Lookup("editor:library"); again == card {
		t.Fatal("a search did not build the Library again")
	}
}

// A property value that refers to itself cannot be encoded. An edit of a project that
// holds one is refused, as it always was, and nothing loops.
func TestAValueThatRefersToItselfIsRefusedNotFollowed(t *testing.T) {
	d := copyDocument(t)
	loop := map[string]any{}
	loop["self"] = loop
	list := []any{nil}
	list[0] = list
	d.Node("intro").Props["loop"] = loop
	d.Node("heading").Props["list"] = list
	if err := d.Update("save", "Set Label", func(n *viewdoc.Node) { n.Props["label"] = "Keep" }); err == nil {
		t.Fatal("an edit of a project that cannot be encoded was kept")
	}
	if !d.Dirty() {
		t.Fatal("a project that cannot be encoded reads as saved")
	}
}
