package constructor

import (
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestLayerContextMenuSurvivesSelectionAndTick(t *testing.T) {
	e := editorFixture(t)
	chooseLibraryView(t, e, "Layers")
	if e.Document.Selected == "heading" {
		t.Fatal("fixture must start with an unselected layer")
	}
	b, ok := e.layerBounds("heading")
	if !ok {
		t.Fatal("heading layer missing")
	}
	e.UI.SecondaryPointerDown(b.X+b.W/2, b.Y+b.H/2)
	e.Tick()
	if e.Document.Selected != "heading" {
		t.Fatal("right-click did not select the layer")
	}
	before := len(e.Document.CurrentWindow().Root.Children)
	e.UI.KeyDown(fluidui.KeyDown, false) // Edit properties.
	// Cut and Copy. Paste is off, and passed over.
	for range 2 {
		e.UI.KeyDown(fluidui.KeyDown, false)
	}
	e.UI.KeyDown(fluidui.KeyDown, false) // Duplicate.
	e.UI.KeyDown(fluidui.KeyEnter, false)
	e.Tick()
	if len(e.Document.CurrentWindow().Root.Children) != before+1 || e.Document.Selected == "heading" {
		t.Fatal("layer menu was destroyed by the selection update before its Duplicate action")
	}
}

func TestUnselectedLayerDragSurvivesUpdateTicks(t *testing.T) {
	e := editorFixture(t)
	chooseLibraryView(t, e, "Layers")
	source, _ := e.layerBounds("heading")
	target, _ := e.layerBounds("intro")
	x, y := source.X+source.W/2, source.Y+source.H/2
	e.UI.PointerDown(x, y)
	e.Tick() // Selection can refresh the inspector, but must retain the source.
	if !editorInfo(e, layersTree).Focused {
		t.Fatal("selection replaced the focused layer")
	}
	e.UI.PointerMove(x+8, y)
	e.Tick()
	if _, active := e.UI.DragState(); !active {
		t.Fatal("selection rebuild cancelled the pending layer drag")
	}
	x, y = target.X+target.W/2, target.Y+target.H*.85
	e.UI.PointerMove(x, y)
	e.Tick()
	e.UI.PointerUp(x, y)
	e.Tick()
	if childIndex(e.Document.CurrentWindow().Root, "heading") != 1 {
		t.Fatal("dragging the first layer below the second did not reorder")
	}
}

func TestLayerReorderingUsesVerticalListEvenForRowChildren(t *testing.T) {
	e := editorFixture(t)
	chooseLibraryView(t, e, "Layers")
	source, _ := e.layerBounds("cancel")
	target, _ := e.layerBounds("save")
	e.UI.PointerDown(source.X+source.W/2, source.Y+source.H/2)
	e.Tick()
	x, y := target.X+target.W*.25, target.Y+target.H*.85
	e.UI.PointerMove(x, y)
	e.Tick()
	e.UI.PointerUp(x, y)
	e.Tick()
	row := e.Document.Node("actions")
	if row.Children[0].ID != "save" || row.Children[1].ID != "cancel" {
		t.Fatal("dropping below a layer used horizontal canvas geometry instead of vertical layer ordering")
	}
}

func TestUndoAcrossWindowsSynchronizesWindowSelector(t *testing.T) {
	p := viewdoc.NewProject()
	second := viewdoc.NewProject().Windows[0]
	second.ID, second.Title = "secondary", "Secondary"
	second.Root.Walk(func(n *viewdoc.Node) bool { n.ID = "secondary-" + n.ID; return true })
	p.Windows = append(p.Windows, second)
	d, err := NewDocument(p)
	if err != nil {
		t.Fatal(err)
	}
	e, err := NewEditor(d, fluidui.NeutralLight())
	if err != nil {
		t.Fatal(err)
	}
	if err = d.Update("heading", "Edit first window", func(n *viewdoc.Node) { n.Props["text"] = "Changed" }); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	editorClick(t, e, "editor:window")
	e.UI.KeyDown(fluidui.KeyEnd, false)
	e.UI.KeyDown(fluidui.KeyEnter, false)
	e.Tick()
	if d.WindowID != "secondary" {
		t.Fatal("window selector setup did not switch windows")
	}
	editorClick(t, e, "editor:undo")
	if d.WindowID != "main" || e.widgets["editor:window"].Choice != d.WindowID {
		t.Fatalf("undo restored window %q but selector shows %q", d.WindowID, e.widgets["editor:window"].Choice)
	}
}

// The frame is kept until Tick reports a change, so what Paint draws from the
// editor's state must count as one.
func TestTickReportsWhatPaintDraws(t *testing.T) {
	e := editorFixture(t)
	if e.Tick() {
		t.Fatal("a settled editor reported a change")
	}
	e.Status = "Reloaded theme"
	if !e.Tick() {
		t.Fatal("a new status was not repainted")
	}
	if e.Tick() {
		t.Fatal("an unchanged status keeps repainting")
	}
}

func TestNextTickBoundsTheFilePoll(t *testing.T) {
	e := editorFixture(t)
	if wait := e.NextTick(); wait >= 0 {
		t.Fatalf("an editor following nothing waits %v instead of for input", wait)
	}
	e.FollowFiles = true
	e.files.next = time.Now().Add(followInterval)
	if wait := e.NextTick(); wait <= 0 || wait > followInterval {
		t.Fatalf("next look at the files in %v", wait)
	}
	e.files.next = time.Now().Add(-time.Second)
	if wait := e.NextTick(); wait <= 0 {
		t.Fatalf("an overdue look must not mean continuous frames, got %v", wait)
	}
}
