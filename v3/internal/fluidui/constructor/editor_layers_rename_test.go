package constructor

import (
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// pressLayerTwice presses a row twice within a double press, on a clock the test holds.
func pressLayerTwice(t *testing.T, e *Editor, id string) {
	t.Helper()
	at := time.Unix(1000, 0)
	e.layers.rename.pressNow = func() time.Time { return at }
	clickLayer(t, e, id)
	at = at.Add(doublePressWindow / 2)
	clickLayer(t, e, id)
}

// renameField is the field over the row being renamed, which must sit on that row.
func renameField(t *testing.T, e *Editor, id string) *fluidui.Widget {
	t.Helper()
	w, ok := e.UI.Lookup(layerRenameField)
	if !ok || w.Hidden {
		t.Fatalf("no rename field for %s; status %q", id, e.Status)
	}
	field, _ := e.UI.Bounds(layerRenameField)
	row, _ := e.layerBounds(id)
	if field.Y != row.Y || field.H != row.H {
		t.Fatalf("the field is at %+v, its row at %+v", field, row)
	}
	if e.UI.Focused() != layerRenameField {
		t.Fatalf("%q has the keyboard, not the field", e.UI.Focused())
	}
	return w
}

func keyLayers(t *testing.T, e *Editor, key fluidui.Key) {
	t.Helper()
	if err := e.UI.KeyDownWithModifiers(key, fluidui.Modifiers{}); err != nil {
		t.Fatal(err)
	}
	e.Tick()
}

func TestF2RenamesALayerWhereItIs(t *testing.T) {
	e := layersEditor(t)
	clickLayer(t, e, "two")
	if !e.UI.FocusWidget(layersTree) {
		t.Fatal("the tree takes no focus")
	}
	keyLayers(t, e, fluidui.KeyF2)
	w := renameField(t, e, "two")
	if w.Text != "Two" || w.Placeholder != "text" {
		t.Fatalf("the field holds %q, with %q in it when empty", w.Text, w.Placeholder)
	}
	typeInto(t, e, layerRenameField, "Subtitle")
	keyLayers(t, e, fluidui.KeyEnter)
	if got := e.Document.Node("two").Name; got != "Subtitle" {
		t.Fatalf("the layer is called %q", got)
	}
	if _, ok := e.UI.Lookup(layerRenameField); ok {
		t.Fatal("the field stayed after Enter")
	}
	if e.UI.Focused() != layersTree {
		t.Fatalf("after Enter %q has the keyboard, not the tree", e.UI.Focused())
	}
	if row := layerRowOf(t, e, "two"); row.Text != "Subtitle" {
		t.Fatalf("the row says %q", row.Text)
	}
	// The rename is one step to undo.
	if label := e.Document.UndoLabel(); label != "Rename Two to Subtitle" {
		t.Fatalf("Undo would undo %q", label)
	}
	e.Document.Undo()
	if got := e.Document.Node("two").Name; got != "Two" {
		t.Fatalf("after Undo the layer is called %q", got)
	}
}

func TestASecondPressRenamesALayer(t *testing.T) {
	e := layersEditor(t)
	pressLayerTwice(t, e, "one")
	renameField(t, e, "one")
	if e.Document.Selected != "one" {
		t.Fatalf("%q is selected", e.Document.Selected)
	}
	// Presses further apart than a double press only select.
	e = layersEditor(t)
	at := time.Unix(1000, 0)
	e.layers.rename.pressNow = func() time.Time { return at }
	clickLayer(t, e, "one")
	at = at.Add(2 * doublePressWindow)
	clickLayer(t, e, "one")
	if _, ok := e.UI.Lookup(layerRenameField); ok {
		t.Fatal("two slow presses renamed the layer")
	}
}

func TestEscapeKeepsALayersName(t *testing.T) {
	e := layersEditor(t)
	pressLayerTwice(t, e, "box")
	typeInto(t, e, layerRenameField, "Wrong")
	keyLayers(t, e, fluidui.KeyEscape)
	if got := e.Document.Node("box").Name; got != "Box" {
		t.Fatalf("Escape left the layer called %q", got)
	}
	if _, ok := e.UI.Lookup(layerRenameField); ok {
		t.Fatal("the field stayed after Escape")
	}
}

func TestAnEmptyNameGoesByTheType(t *testing.T) {
	e := layersEditor(t)
	pressLayerTwice(t, e, "last")
	typeInto(t, e, layerRenameField, "   ")
	keyLayers(t, e, fluidui.KeyEnter)
	if got := e.Document.Node("last").Name; got != "" {
		t.Fatalf("the layer is called %q", got)
	}
	if row := layerRowOf(t, e, "last"); row.Text != "button" {
		t.Fatalf("the row says %q", row.Text)
	}
}

func TestLeavingTheFieldKeepsTheName(t *testing.T) {
	e := layersEditor(t)
	pressLayerTwice(t, e, "one")
	typeInto(t, e, layerRenameField, "Lead")
	w, _ := e.UI.Lookup(layerRenameField)
	w.OnEvent(fluidui.Event{Type: fluidui.Blur, ID: layerRenameField})
	e.Tick()
	if got := e.Document.Node("one").Name; got != "Lead" {
		t.Fatalf("leaving the field left the layer called %q", got)
	}
	if _, ok := e.UI.Lookup(layerRenameField); ok {
		t.Fatal("the field stayed")
	}
}

func TestALockedLayerSaysHowToRenameIt(t *testing.T) {
	e := layersEditor(t)
	if err := e.Document.Update("two", "Lock", func(n *viewdoc.Node) { n.Locked = true }); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	clickLayer(t, e, "two")
	e.UI.FocusWidget(layersTree)
	keyLayers(t, e, fluidui.KeyF2)
	if _, ok := e.UI.Lookup(layerRenameField); ok {
		t.Fatal("a locked layer was renamed")
	}
	if e.Status != "Unlock Two to rename it" {
		t.Fatalf("the status says %q", e.Status)
	}
}
