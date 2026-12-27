package constructor

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// navEditor is a short editor, so that the Inspector's pages scroll, with two cards and
// a heading on the page.
func navEditor(t *testing.T) *Editor {
	t.Helper()
	e := editorWith(t,
		&viewdoc.Node{ID: "first", Type: "card", Name: "First"},
		&viewdoc.Node{ID: "second", Type: "card", Name: "Second"},
		&viewdoc.Node{ID: "title", Type: "heading", Name: "Title"},
	)
	layoutEditor(t, e, fluidui.Rect{W: 1440, H: 520})
	return e
}

func inspectorOffset(e *Editor) float64 { return e.widgets[inspectorBody].ScrollY }

// scrollInspector scrolls the page as far as asked, or as far as it goes.
func scrollInspector(t *testing.T, e *Editor, y float64) float64 {
	t.Helper()
	if err := e.UI.ScrollTo(inspectorBody, 0, y); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	if inspectorOffset(e) == 0 {
		t.Fatal("the page does not scroll")
	}
	return inspectorOffset(e)
}

func TestAPressOnAnotherKindOfComponentShowsItsPageFromTheTop(t *testing.T) {
	e := navEditor(t)
	editorClick(t, e, "design-hit:first")
	scrolled := scrollInspector(t, e, 400)
	editorClick(t, e, "design-hit:title")
	if got := inspectorOffset(e); got != 0 {
		t.Fatalf("the heading's page opened %v down, after the card's at %v", got, scrolled)
	}
	// Back on the card, its page is as it was left.
	editorClick(t, e, "design-hit:first")
	if got := inspectorOffset(e); got != scrolled {
		t.Fatalf("the card's page came back at %v, and was left at %v", got, scrolled)
	}
}

func TestComponentsOfOneTypeKeepTheOffset(t *testing.T) {
	e := navEditor(t)
	editorClick(t, e, "design-hit:first")
	scrolled := scrollInspector(t, e, 400)
	editorClick(t, e, "design-hit:second")
	if got := inspectorOffset(e); got != scrolled {
		t.Fatalf("the second card's page is at %v, the first's was at %v", got, scrolled)
	}
}

func TestATabStartsAtItsTop(t *testing.T) {
	e := navEditor(t)
	editorClick(t, e, "design-hit:first")
	scrollInspector(t, e, 400)
	editorClick(t, e, "inspector:tab:Style")
	if got := inspectorOffset(e); got != 0 {
		t.Fatalf("the Style page opened %v down", got)
	}
}

func TestASelectionFromTheKeyboardKeepsTheOffset(t *testing.T) {
	e := navEditor(t)
	editorClick(t, e, "design-hit:first")
	scrolled := scrollInspector(t, e, 400)
	// Not a press: the way the keyboard and the canvas's own moves select.
	e.selectNode("title")
	e.Tick()
	if got := inspectorOffset(e); got == 0 && scrolled > 0 {
		t.Fatalf("a selection from the keyboard sent the page back to the top")
	}
}
