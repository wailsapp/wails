package constructor

import (
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestArrowsMoveAComponentAlongItsLayout(t *testing.T) {
	e := clipFixture(t, "save")
	none := fluidui.Modifiers{}
	// A Row runs across: Left and Right.
	pressKey(t, e, fluidui.KeyLeft, none)
	if got := childrenOf(e, "actions"); !slices.Equal(got, []string{"save", "cancel"}) {
		t.Fatalf("Left in a Row left %v", got)
	}
	steps := len(e.Document.undo)
	pressKey(t, e, fluidui.KeyLeft, none) // already first
	pressKey(t, e, fluidui.KeyUp, none)
	pressKey(t, e, fluidui.KeyDown, none)
	pressKey(t, e, fluidui.KeyRight, fluidui.Modifiers{Shift: true})
	if got := childrenOf(e, "actions"); !slices.Equal(got, []string{"save", "cancel"}) || len(e.Document.undo) != steps {
		t.Fatalf("keys that do nothing in a Row left %v", got)
	}
	pressKey(t, e, fluidui.KeyRight, none)
	if got := childrenOf(e, "actions"); !slices.Equal(got, []string{"cancel", "save"}) || e.Document.Selected != "save" {
		t.Fatalf("Right in a Row left %v, with %s selected", got, e.Document.Selected)
	}
	pressKey(t, e, fluidui.KeyZ, commandKey)
	if got := childrenOf(e, "actions"); !slices.Equal(got, []string{"save", "cancel"}) {
		t.Fatalf("Undo of an arrow left %v", got)
	}

	// A page runs down: Up and Down.
	e.Document.Select("intro", false)
	e.Tick()
	pressKey(t, e, fluidui.KeyUp, none)
	if got := childrenOf(e, "page"); got[0] != "intro" || got[1] != "heading" {
		t.Fatalf("Up in a page left %v", got)
	}
	steps = len(e.Document.undo)
	pressKey(t, e, fluidui.KeyLeft, none)
	pressKey(t, e, fluidui.KeyRight, none)
	if got := childrenOf(e, "page"); got[0] != "intro" || len(e.Document.undo) != steps {
		t.Fatalf("Left and Right in a page left %v", got)
	}
	pressKey(t, e, fluidui.KeyDown, none)
	if got := childrenOf(e, "page"); got[0] != "heading" || got[1] != "intro" {
		t.Fatalf("Down in a page left %v", got)
	}
	// Alt with the arrow is what it was.
	pressKey(t, e, fluidui.KeyDown, fluidui.Modifiers{Alt: true})
	pressKey(t, e, fluidui.KeyDown, fluidui.Modifiers{Alt: true})
	if got := childrenOf(e, "page"); got[3] != "intro" {
		t.Fatalf("Alt+Down twice left %v", got)
	}
	pressKey(t, e, fluidui.KeyUp, fluidui.Modifiers{Alt: true})
	if got := childrenOf(e, "page"); got[2] != "intro" {
		t.Fatalf("Alt+Up left %v", got)
	}
}

// A layout turned by its style is moved in the way it now runs.
func TestArrowsFollowALayoutsDirection(t *testing.T) {
	e := clipFixture(t, "save")
	turn := func(direction string) {
		t.Helper()
		if err := e.Document.Update("actions", "Turn", func(n *viewdoc.Node) { n.Style = map[string]string{"flex-direction": direction} }); err != nil {
			t.Fatal(err)
		}
		e.Tick()
	}
	turn("column")
	pressKey(t, e, fluidui.KeyLeft, fluidui.Modifiers{})
	if got := childrenOf(e, "actions"); got[0] != "cancel" {
		t.Fatalf("Left in a Row laid out as a column left %v", got)
	}
	pressKey(t, e, fluidui.KeyUp, fluidui.Modifiers{})
	if got := childrenOf(e, "actions"); got[0] != "save" {
		t.Fatalf("Up in a Row laid out as a column left %v", got)
	}
	turn("row-reverse") // save is first, and so drawn on the right
	pressKey(t, e, fluidui.KeyLeft, fluidui.Modifiers{})
	if got := childrenOf(e, "actions"); got[1] != "save" {
		t.Fatalf("Left in a reversed Row left %v", got)
	}
}

func TestArrowsDoNothingToTheWindowOrInPreview(t *testing.T) {
	e := clipFixture(t, "intro")
	e.Document.Select("page", false)
	e.Tick()
	for _, key := range []fluidui.Key{fluidui.KeyUp, fluidui.KeyDown, fluidui.KeyLeft, fluidui.KeyRight} {
		if e.key(key, fluidui.Modifiers{}) {
			t.Fatalf("%s was taken with the window selected", key)
		}
	}
	e.Document.Select("intro", false)
	e.Preview = true
	if e.key(fluidui.KeyUp, fluidui.Modifiers{}) || e.key(fluidui.KeyC, commandKey) || e.Document.CanUndo() || e.canPaste() {
		t.Fatal("keys moved or copied a component in Preview")
	}
	e.Preview = false
	e.stage = stageCode
	if e.key(fluidui.KeyUp, fluidui.Modifiers{}) || e.key(fluidui.KeyC, commandKey) || e.Document.CanUndo() || e.canPaste() {
		t.Fatal("keys moved or copied a component with Code showing")
	}
}

// Layers has the arrows for its rows: they choose, and move nothing.
func TestArrowsInLayersChooseARow(t *testing.T) {
	e := editorFixture(t)
	chooseLibraryView(t, e, "Layers")
	b, ok := e.layerBounds("heading")
	if !ok {
		t.Fatal("heading layer missing")
	}
	e.UI.PointerDown(b.X+b.W/2, b.Y+b.H/2)
	e.UI.PointerUp(b.X+b.W/2, b.Y+b.H/2)
	e.Tick()
	if !editorInfo(e, layersTree).Focused || e.Document.Selected != "heading" {
		t.Fatalf("the click left %q selected, and Layers focused: %v", e.Document.Selected, editorInfo(e, layersTree).Focused)
	}
	pressKey(t, e, fluidui.KeyDown, fluidui.Modifiers{})
	if e.Document.Selected != "intro" || e.Document.CanUndo() {
		t.Fatalf("Down in Layers left %q selected, and the document changed: %v", e.Document.Selected, e.Document.CanUndo())
	}
	pressKey(t, e, fluidui.KeyUp, fluidui.Modifiers{})
	if e.Document.Selected != "heading" || e.Document.CanUndo() {
		t.Fatalf("Up in Layers left %q selected", e.Document.Selected)
	}
	// The tree may leave an arrow alone, and the editor must then too.
	for _, key := range []fluidui.Key{fluidui.KeyUp, fluidui.KeyDown, fluidui.KeyLeft, fluidui.KeyRight} {
		if e.key(key, fluidui.Modifiers{}) {
			t.Fatalf("the editor took %s from Layers", key)
		}
	}
	// Copy and Paste are about the row's component, as on the canvas.
	pressKey(t, e, fluidui.KeyC, commandKey)
	pressKey(t, e, fluidui.KeyV, commandKey)
	if got := childrenOf(e, "page"); len(got) != 5 || e.Document.Node(got[1]).Type != "heading" {
		t.Fatalf("Copy and Paste in Layers left %v", got)
	}
	// And Alt with the arrow still moves it.
	pressKey(t, e, fluidui.KeyDown, fluidui.Modifiers{Alt: true})
	if got := childrenOf(e, "page"); e.Document.Node(got[2]).Type != "heading" {
		t.Fatalf("Alt+Down in Layers left %v", got)
	}
}

// An open menu has the arrows for its rows.
func TestArrowsInAnOpenMenuChooseARow(t *testing.T) {
	e := clipFixture(t, "intro")
	b, _ := e.UI.Bounds("design-hit:intro")
	openMenuRows(t, e, b)
	pressKey(t, e, fluidui.KeyDown, fluidui.Modifiers{})
	pressKey(t, e, fluidui.KeyUp, fluidui.Modifiers{})
	if got := childrenOf(e, "page"); got[1] != "intro" || e.Document.CanUndo() {
		t.Fatalf("arrows in an open menu left %v", got)
	}
}

func TestArrowsInAFieldMoveNoComponent(t *testing.T) {
	e := clipFixture(t, "intro")
	if err := e.UI.Focus("editor:search"); err != nil {
		t.Fatal(err)
	}
	e.UI.TextInput("but")
	for _, key := range []fluidui.Key{fluidui.KeyUp, fluidui.KeyDown, fluidui.KeyLeft, fluidui.KeyRight} {
		pressKey(t, e, key, fluidui.Modifiers{})
	}
	if e.Document.CanUndo() {
		t.Fatal("an arrow in a field moved a component")
	}
}
