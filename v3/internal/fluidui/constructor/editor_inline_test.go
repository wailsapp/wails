package constructor

import (
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func press(e *Editor, x, y float64) {
	e.UI.PointerDown(x, y)
	e.UI.PointerUp(x, y)
	e.Tick()
}

func doubleClick(t *testing.T, e *Editor, id string) {
	t.Helper()
	b, ok := e.UI.Bounds(id)
	if !ok || b.W <= 0 || b.H <= 0 {
		t.Fatalf("%s cannot be clicked: %+v", id, b)
	}
	press(e, b.X+b.W/2, b.Y+b.H/2)
	press(e, b.X+b.W/2, b.Y+b.H/2)
}

func editing(e *Editor) bool {
	w, ok := e.UI.Lookup(inlineField)
	return ok && !w.Hidden && e.UI.Focused() == inlineField
}

func TestDoubleClickEditsALabelOnTheCanvasInOneUndoStep(t *testing.T) {
	e := editorFixture(t)
	steps := e.Document.History().Total
	doubleClick(t, e, "design-hit:heading")
	if !editing(e) {
		t.Fatalf("no field on the canvas; status %q", e.Status)
	}
	e.UI.TextInput("Ty")
	e.UI.TextInput("ped")
	e.Tick()
	if got := e.Document.Node("heading").Props["text"]; got == "Typed" {
		t.Fatal("the document changed before Enter")
	}
	e.UI.KeyDown(fluidui.KeyEnter, false)
	e.Tick()
	if got := e.Document.Node("heading").Props["text"]; got != "Typed" {
		t.Fatalf("heading says %v", got)
	}
	if got := e.Document.History().Total; got != steps+1 {
		t.Fatalf("the edit took %d Undo steps", got-steps)
	}
	if _, ok := e.UI.Lookup(inlineField); ok {
		t.Fatal("the field stayed after Enter")
	}
	if e.UI.Focused() != "design-hit:heading" {
		t.Fatalf("focus went to %q", e.UI.Focused())
	}
	if !strings.Contains(editorInfo(e, "design:heading").Text, "Typed") {
		t.Fatal("the canvas does not show the new text")
	}
	editorClick(t, e, "editor:undo")
	if got := e.Document.Node("heading").Props["text"]; got != "Make yourself at home" {
		t.Fatalf("one Undo left %v", got)
	}
}

// A translucent field would show the control's own text through what is typed.
func TestInlineFieldHidesTheTextUnderIt(t *testing.T) {
	e := editorFixture(t)
	doubleClick(t, e, "design-hit:heading")
	w, ok := e.UI.Lookup(inlineField)
	if !ok || w.PaintFrame == nil {
		t.Fatal("the field has no frame of its own")
	}
	gpu := &textRecorder{drawn: map[string]fluidui.Rect{}, mid: map[string]bool{}}
	r, err := fluidui.NewGPURenderer(uihost.Key{}, 400, 300, 1, e.Theme, gpu)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if !w.PaintFrame(r, w, fluidui.ControlState{}) {
		t.Fatal("the frame was not claimed, so the skin's would draw too")
	}
	if len(gpu.fills) == 0 {
		t.Fatal("the frame has no fill")
	}
	if _, _, _, alpha := gpu.fills[0].RGBA(); alpha != 0xffff {
		t.Fatalf("the frame's fill is translucent: %v", gpu.fills[0])
	}
}

func TestEscapeCancelsAnInlineEdit(t *testing.T) {
	e := editorFixture(t)
	steps := e.Document.History().Total
	doubleClick(t, e, "design-hit:heading")
	e.UI.TextInput("Discarded")
	e.UI.KeyDown(fluidui.KeyEscape, false)
	e.Tick()
	if got := e.Document.Node("heading").Props["text"]; got != "Make yourself at home" {
		t.Fatalf("Escape kept %v", got)
	}
	if e.Document.History().Total != steps {
		t.Fatal("cancelling left an Undo step")
	}
	if _, ok := e.UI.Lookup(inlineField); ok {
		t.Fatal("the field stayed after Escape")
	}
	if e.UI.Focused() != "design-hit:heading" {
		t.Fatalf("focus went to %q", e.UI.Focused())
	}
}

func TestClickingAwayKeepsAnInlineEdit(t *testing.T) {
	e := editorFixture(t)
	doubleClick(t, e, "design-hit:heading")
	e.UI.TextInput("Kept")
	editorClick(t, e, "design-hit:intro")
	if got := e.Document.Node("heading").Props["text"]; got != "Kept" {
		t.Fatalf("clicking away left %v", got)
	}
	if e.Document.Selected != "intro" {
		t.Fatalf("selected %s", e.Document.Selected)
	}
	if _, ok := e.UI.Lookup(inlineField); ok {
		t.Fatal("the field stayed")
	}
}

func TestAnUnchangedInlineEditLeavesNoUndoStep(t *testing.T) {
	e := editorFixture(t)
	steps := e.Document.History().Total
	doubleClick(t, e, "design-hit:heading")
	e.UI.KeyDown(fluidui.KeyEnter, false)
	e.Tick()
	if e.Document.History().Total != steps {
		t.Fatal("Enter on unchanged text made an Undo step")
	}
}

func TestInlineEditReachesLabelledControls(t *testing.T) {
	skipSlow(t)
	for _, tc := range []struct{ typeName, key string }{
		{"button", "label"}, {"checkbox", "label"}, {"label", "text"}, {"text", "text"}, {"heading", "text"}, {"link", "text"}, {"badge", "text"},
	} {
		t.Run(tc.typeName, func(t *testing.T) {
			node, err := viewdoc.NewNode(tc.typeName, "it")
			if err != nil {
				t.Fatal(err)
			}
			e := editorWith(t, node)
			e.UI.MeasureWidget = measureFixed
			layoutEditor(t, e, fluidui.Rect{W: 1440, H: 900})
			e.refresh()
			e.Tick()
			doubleClick(t, e, "design-hit:it")
			if !editing(e) {
				t.Fatalf("no field; status %q", e.Status)
			}
			e.UI.TextInput("New words")
			e.UI.KeyDown(fluidui.KeyEnter, false)
			e.Tick()
			if got := e.Document.Node("it").Props[tc.key]; got != "New words" {
				t.Fatalf("%s = %v", tc.key, got)
			}
		})
	}
}

func TestTwoSlowOrDistantClicksDoNotEdit(t *testing.T) {
	e := editorFixture(t)
	b, _ := e.UI.Bounds("design-hit:heading")
	press(e, b.X+b.W/2, b.Y+b.H/2)
	press(e, b.X+b.W/2+40, b.Y+b.H/2)
	if editing(e) {
		t.Fatal("clicks far apart opened the field")
	}
	press(e, b.X+b.W/2, b.Y+b.H/2)
	time.Sleep(doublePressWindow + 20*time.Millisecond)
	press(e, b.X+b.W/2, b.Y+b.H/2)
	if editing(e) {
		t.Fatal("slow clicks opened the field")
	}
	e.UI.PointerDownWithModifiers(b.X+b.W/2, b.Y+b.H/2, fluidui.Modifiers{Meta: true})
	e.UI.PointerUp(b.X+b.W/2, b.Y+b.H/2)
	e.Tick()
	e.UI.PointerDownWithModifiers(b.X+b.W/2, b.Y+b.H/2, fluidui.Modifiers{Meta: true})
	e.UI.PointerUp(b.X+b.W/2, b.Y+b.H/2)
	e.Tick()
	if editing(e) {
		t.Fatal("modifier clicks, which change the selection, opened the field")
	}
}

// A locked node has no hit, so the press belongs to the page, which has no label.
func TestALockedLabelDoesNotOpen(t *testing.T) {
	e := editorFixture(t)
	b, _ := e.UI.Bounds("design-hit:heading")
	if err := e.Document.Update("heading", "Lock", func(n *viewdoc.Node) { n.Locked = true }); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	press(e, b.X+b.W/2, b.Y+b.H/2)
	press(e, b.X+b.W/2, b.Y+b.H/2)
	if editing(e) {
		t.Fatal("a locked label opened")
	}
}

func TestSeveralLinesEditInTheInspector(t *testing.T) {
	e := editorFixture(t)
	if err := e.Document.Update("intro", "Set", func(n *viewdoc.Node) { n.Props["text"] = "one\ntwo" }); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	doubleClick(t, e, "design-hit:intro")
	e.Tick()
	if editing(e) {
		t.Fatal("one line cannot hold this text")
	}
	if e.UI.Focused() != "property:text" {
		t.Fatalf("focus %q", e.UI.Focused())
	}
}

func TestInlineEditWarnsWhenABindingOwnsTheText(t *testing.T) {
	e, _, _ := quickFixture(t)
	if err := e.Document.SetBinding("wired", "label", "notes.caption", viewdoc.BindingOneWay); err != nil {
		t.Fatal(err)
	}
	e.UI.MeasureWidget = measureFixed
	e.refresh()
	e.Tick()
	doubleClick(t, e, "design-hit:wired")
	if !editing(e) || !strings.Contains(e.Status, "notes.caption") {
		t.Fatalf("editing %v, status %q", editing(e), e.Status)
	}
}

func TestContentPropertyLeadsTheInspector(t *testing.T) {
	e, _, _ := quickFixture(t)
	e.UI.MeasureWidget = measureFixed
	e.refresh()
	e.Tick()
	editorClick(t, e, "design-hit:save")
	label, ok := e.UI.Bounds("property:label")
	if !ok {
		t.Fatal("no Label field")
	}
	for _, id := range []string{"inspector:binding:label", "inspector:event:click", "property:$name", "property:$tooltip"} {
		other, ok := e.UI.Bounds(id)
		if !ok {
			t.Fatalf("missing %s", id)
		}
		if other.Y <= label.Y {
			t.Fatalf("%s at %v is above Label at %v", id, other.Y, label.Y)
		}
	}
	count := 0
	for _, w := range e.UI.Inspect() {
		if w.ID == "property:label" {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("Label appears %d times", count)
	}
	editorClick(t, e, "property:label")
	e.UI.KeyDownWithModifiers(fluidui.KeyA, fluidui.Modifiers{Meta: true})
	e.UI.TextInput("Publish")
	e.Tick()
	if e.Document.Node("save").Props["label"] != "Publish" {
		t.Fatal("the moved field no longer edits")
	}
}
