package constructor

import (
	"math"
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestTheInspectorsTabsStayWhenItsFieldsScroll(t *testing.T) {
	e := editorFixture(t)
	editorClick(t, e, "design-hit:heading")
	editorClick(t, e, "inspector:tab:Style")
	tab := editorBounds(t, e, "inspector:tab:Style")
	view := editorBounds(t, e, inspectorBody)
	if view.Y < tab.Y+tab.H {
		t.Fatalf("the fields start at %v, under the tabs at %v", view.Y, tab.Y+tab.H)
	}
	if err := e.UI.ScrollTo(inspectorBody, 0, 90); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	if err := e.UI.Layout(e.bounds); err != nil {
		t.Fatal(err)
	}
	if got := editorBounds(t, e, "inspector:tab:Style"); got.Y != tab.Y {
		t.Fatalf("the tab moved from %v to %v", tab.Y, got.Y)
	}
	if e.widgets[inspectorBody].ScrollY == 0 {
		t.Fatal("the fields did not scroll")
	}
}

func TestChoosingAControlLeavesTheProjectTab(t *testing.T) {
	e := editorFixture(t)
	editorClick(t, e, "design-hit:heading")
	editorClick(t, e, "inspector:tab:Project")
	if e.inspectorTab != "Project" {
		t.Fatalf("tab %q", e.inspectorTab)
	}
	editorClick(t, e, "design-hit:heading")
	if e.inspectorTab != "Properties" {
		t.Fatalf("still on %q", e.inspectorTab)
	}
}

func TestEditPropertiesStartsAtTheTop(t *testing.T) {
	e := editorFixture(t)
	editorClick(t, e, "design-hit:heading")
	if err := e.UI.ScrollTo(inspectorBody, 0, 200); err != nil {
		t.Fatal(err)
	}
	e.contextAction("heading", "properties")
	e.Tick()
	if got := editorInfo(e, inspectorBody); e.widgets[inspectorBody].ScrollY != 0 {
		t.Fatalf("scrolled to %v: %+v", e.widgets[inspectorBody].ScrollY, got)
	}
}

func TestTheProjectTabNamesTheWindow(t *testing.T) {
	e := editorFixture(t)
	e.inspectorTab = "Project"
	e.inspectorDirty = true
	e.Tick()
	field, ok := e.UI.Lookup("settings:window-title")
	if !ok || field.Text != e.Document.CurrentWindow().Title {
		t.Fatalf("field %+v", field)
	}
	if err := e.Document.SetWindowTitle(e.Document.CurrentWindow().ID, "notes"); err != nil {
		t.Fatal(err)
	}
	if e.Document.CurrentWindow().Title != "notes" || !e.Document.Dirty() {
		t.Fatalf("title %q", e.Document.CurrentWindow().Title)
	}
	e.Document.Undo()
	if e.Document.CurrentWindow().Title == "notes" {
		t.Fatal("it cannot be undone")
	}
}

func TestWhatEveryUseOfAControlTouchesComesFirst(t *testing.T) {
	led := inspectorLeads([]viewdoc.PropertySpec{{Key: "placeholder"}, {Key: "max"}, {Key: "required"}, {Key: "variant"}})
	keys := make([]string, len(led))
	for i, field := range led {
		keys[i] = field.Key
	}
	if !slices.Equal(keys, []string{"variant", "required"}) {
		t.Fatalf("led by %v", keys)
	}
}

func TestTheProjectTabKeepsToItsPanel(t *testing.T) {
	e := editorFixture(t)
	e.SetPath("main" + viewdoc.ViewFileSuffix) // where the sentence about Deploy is
	layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})
	e.inspectorTab, e.inspectorDirty = "Project", true
	e.Tick()
	if err := e.UI.Layout(e.bounds); err != nil {
		t.Fatal(err)
	}
	row := editorBounds(t, e, "settings:window-dimensions")
	width, height := editorBounds(t, e, "settings:window-width"), editorBounds(t, e, "settings:window-height")
	if gap := height.X - (width.X + width.W); gap < 6 {
		t.Fatalf("Width and Height are %v apart", gap)
	}
	if width.W != height.W || width.X != row.X || height.X+height.W != row.X+row.W {
		t.Fatalf("Width %+v and Height %+v do not share the row %+v", width, height, row)
	}
	// The sentence has the lines to wrap in, short of the panel's edge.
	note, _ := e.UI.Lookup("settings:identity-moved")
	box := editorBounds(t, e, note.ID)
	panel, _ := e.Workspace.ContentBounds("inspector")
	measure := e.wireMeasure(note.Size, note.Weight, fluidui.SansFont)
	if lines := math.Ceil(measure(note.Text) / box.W); box.X+box.W > panel.X+panel.W-inspectorInset || box.H < lines*fluidui.TextLineHeight(note.Size) {
		t.Fatalf("%v lines in %+v, in the panel %+v", lines, box, panel)
	}
}
