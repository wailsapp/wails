package constructor

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestInspectorColorPickerCommitsOneUndoableGestureAndResets(t *testing.T) {
	e := editorFixture(t)
	e.selectNode("heading")
	e.inspectorTab, e.inspectorDirty = "Style", true
	e.Tick()
	if !e.UI.FocusWidget("style:color:swatch") {
		t.Fatal("colour swatch missing")
	}
	e.UI.KeyDown(fluidui.KeyEnter, false)
	before := len(e.Document.undo)
	b, _ := e.UI.Bounds("style:color:sv")
	e.UI.PointerDown(b.X+b.W*.6, b.Y+b.H*.2)
	e.UI.PointerMove(b.X+b.W*.7, b.Y+b.H*.3)
	if len(e.Document.undo) != before {
		t.Fatal("colour preview created intermediate history entries")
	}
	e.UI.PointerUp(b.X+b.W*.7, b.Y+b.H*.3)
	e.Tick()
	if len(e.Document.undo) != before+1 || e.Document.Node("heading").Style["color"] == "" {
		t.Fatal("colour gesture did not commit exactly once")
	}
	e.UI.KeyDown(fluidui.KeyEscape, false)
	activateInspectorAction(t, e, "style:color:clear")
	if _, present := e.Document.Node("heading").Style["color"]; present {
		t.Fatal("colour reset did not remove the override")
	}
	if !e.Document.Undo() || e.Document.Node("heading").Style["color"] == "" {
		t.Fatal("colour reset could not be undone")
	}
}

func TestNativeColorPickerPreviewKeepsTheSavedValue(t *testing.T) {
	e := editorFixture(t)
	id, err := e.Document.Add("page", -1, "color-picker")
	if err != nil {
		t.Fatal(err)
	}
	e.Preview = true
	e.refresh()
	e.Tick()
	initial := e.Document.Node(id).Props["value"]
	field := viewdoc.WidgetID(id) + ":hue"
	if !e.UI.FocusWidget(field) {
		t.Fatal("preview did not mount a native colour picker", field)
	}
	e.UI.KeyDown(fluidui.KeyRight, false)
	if e.Document.Node(id).Props["value"] != initial {
		t.Fatal("preview colour interaction mutated the saved initial value")
	}
}

// A colour's picker floats over the panel, its right edge on the row's, and wholly in
// the window, however narrow the panel or near the window's edge it is.
func TestTheColourPickerOpensInViewRightAligned(t *testing.T) {
	for _, width := range []float64{1440, 1100} {
		e := editorFixture(t)
		layoutEditor(t, e, fluidui.Rect{W: width, H: 900})
		e.selectNode("heading")
		e.inspectorTab, e.inspectorDirty = "Style", true
		e.Tick()
		if !e.UI.FocusWidget("style:color:swatch") {
			t.Fatal("colour swatch missing")
		}
		e.UI.KeyDown(fluidui.KeyEnter, false)
		e.Tick()
		pop, _ := e.UI.Bounds("style:color:popover")
		row, _ := e.UI.Bounds("style:color")
		if pop.X < 0 || pop.Y < 0 || pop.X+pop.W > width || pop.Y+pop.H > 900 {
			t.Fatalf("at %v wide the picker %v is out of the window", width, pop)
		}
		if pop.X+pop.W != row.X+row.W {
			t.Fatalf("the picker %v is not right-aligned to its row %v", pop, row)
		}
		if pop.Y < row.Y+row.H && pop.Y+pop.H > row.Y {
			t.Fatalf("the picker %v covers its own row %v", pop, row)
		}
	}
}
