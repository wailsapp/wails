package constructor

import (
	"slices"
	"strings"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// canvasKeysFixture has the canvas focused on id, as a click and the keys leave it.
func canvasKeysFixture(t *testing.T, id string) *Editor {
	t.Helper()
	e := clipFixture(t, id)
	if !e.UI.FocusWidget("design-hit:" + id) {
		t.Fatalf("%s has no hit on the canvas", id)
	}
	e.Tick()
	return e
}

func TestEnterGoesInAndEscapeComesOut(t *testing.T) {
	e := canvasKeysFixture(t, "preferences")
	plainKey(t, e, fluidui.KeyEnter, false)
	if e.Document.Selected != "display-name" || e.UI.Focused() != "design-hit:display-name" {
		t.Fatalf("Enter selected %q with focus on %q", e.Document.Selected, e.UI.Focused())
	}
	plainKey(t, e, fluidui.KeyEnter, true)
	if e.Document.Selected != "preferences" {
		t.Fatalf("Shift+Enter selected %q", e.Document.Selected)
	}
	plainKey(t, e, fluidui.KeyEscape, false)
	if e.Document.Selected != "page" || e.UI.Focused() != "design-hit:page" {
		t.Fatalf("Escape selected %q with focus on %q", e.Document.Selected, e.UI.Focused())
	}
	plainKey(t, e, fluidui.KeyEscape, false)
	if e.Document.Selected != "page" || e.UI.Focused() != "" {
		t.Fatalf("Escape at the window kept %q with focus on %q", e.Document.Selected, e.UI.Focused())
	}
	if !strings.Contains(e.Status, "Tab") {
		t.Fatalf("leaving the canvas says how to go on: %q", e.Status)
	}
}

func TestEnterOnAControlWithNothingInItDoesNothing(t *testing.T) {
	e := canvasKeysFixture(t, "save")
	plainKey(t, e, fluidui.KeyEnter, false)
	if e.Document.Selected != "save" {
		t.Fatalf("selected %q", e.Document.Selected)
	}
}

// Tab moves through the canvas in the order it always has, and selects what it reaches.
func TestTabSelectsWhatItReaches(t *testing.T) {
	e := canvasKeysFixture(t, "heading")
	stops := e.UI.TabStops()
	at := slices.Index(stops, "design-hit:heading")
	if at < 0 || at+1 >= len(stops) {
		t.Fatalf("the heading is not a tab stop with one after it: %v", stops)
	}
	next := stops[at+1]
	id, ok := hitNode(next)
	if !ok {
		t.Skipf("after the heading Tab leaves the canvas, for %s", next)
	}
	plainKey(t, e, fluidui.KeyTab, false)
	if e.UI.Focused() != next || e.Document.Selected != id {
		t.Fatalf("Tab focused %q and selected %q, not %q", e.UI.Focused(), e.Document.Selected, next)
	}
	plainKey(t, e, fluidui.KeyTab, true)
	if e.UI.Focused() != "design-hit:heading" || e.Document.Selected != "heading" {
		t.Fatalf("Shift+Tab focused %q and selected %q", e.UI.Focused(), e.Document.Selected)
	}
}

// Cmd+A, and the Edit menu's Select All, take the selection's neighbours too.
func TestSelectAllTakesTheNeighbours(t *testing.T) {
	e := canvasKeysFixture(t, "role")
	primaryKey(t, e, fluidui.KeyA, false)
	if got := e.Document.SelectedIDs(); !slices.Equal(got, []string{"display-name", "role", "notifications"}) || e.Document.Selected != "role" {
		t.Fatalf("Cmd+A selected %v, %q first", got, e.Document.Selected)
	}
	e.Document.Select("page", false)
	if e.MenuStates()["select-all"].Disabled {
		t.Fatal("Select All is disabled on the canvas")
	}
	e.RunMenuCommand("select-all")
	e.Tick()
	if got := e.Document.SelectedIDs(); !slices.Equal(got, []string{"heading", "intro", "preferences", "actions"}) {
		t.Fatalf("Select All with the window selected took %v", got)
	}
}

// Select All in a field is the field's.
func TestSelectAllInAFieldIsTheFields(t *testing.T) {
	e := canvasKeysFixture(t, "role")
	if !e.UI.FocusWidget("editor:search") {
		t.Fatal("no Library search")
	}
	e.UI.TextInput("but")
	primaryKey(t, e, fluidui.KeyA, false)
	if got := e.Document.SelectedIDs(); !slices.Equal(got, []string{"role"}) {
		t.Fatalf("Cmd+A in a field changed the selection to %v", got)
	}
}

// The bare arrows still move the control, as they did.
func TestBareArrowsStillMoveTheControl(t *testing.T) {
	e := canvasKeysFixture(t, "display-name")
	plainKey(t, e, fluidui.KeyDown, false)
	if got := childIDs(e.Document.Node("preferences")); !slices.Equal(got, []string{"role", "display-name", "notifications"}) {
		t.Fatalf("Down left the card as %v", got)
	}
}

func TestF2EditsTheTextWhereItIs(t *testing.T) {
	e := canvasKeysFixture(t, "heading")
	plainKey(t, e, fluidui.KeyF2, false)
	e.Tick()
	if e.inline == nil || e.inline.nodeID != "heading" {
		t.Fatalf("F2 opened no edit on the heading: %+v", e.inline)
	}
	if _, ok := e.UI.Lookup(inlineField); !ok {
		t.Fatal("the field is not on the canvas")
	}
}

func TestF2OnAControlWithoutTextSaysSo(t *testing.T) {
	e := canvasKeysFixture(t, "preferences")
	e.Document.Select("actions", false)
	plainKey(t, e, fluidui.KeyF2, false)
	e.Tick()
	if e.inline != nil || !strings.Contains(e.Status, "no text") {
		t.Fatalf("inline %+v, status %q", e.inline, e.Status)
	}
}
