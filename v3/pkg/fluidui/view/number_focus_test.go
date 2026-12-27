//go:build !production

package view

import (
	"testing"
	"testing/fstest"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type stockedItem struct {
	Count int
	Price float64
}

const stockedFields = `{"id": "count", "type": "input", "bindings": {"value": {"source": "item.count", "mode": "twoWay"}}},
  {"id": "price", "type": "input", "bindings": {"value": {"source": "item.price", "mode": "twoWay"}}},
  {"id": "note", "type": "input"}`

func stockedHarness(t *testing.T, item stockedItem) (*fluidui.Property[stockedItem], *fluidui.UI) {
	t.Helper()
	b := NewBindings()
	record := fluidui.NewProperty(item)
	BindStruct(b, "item", record)
	view, err := LoadView(fstest.MapFS{"a.view.json": {Data: []byte(wrap(stockedFields))}}, "a.view.json", b)
	if err != nil {
		t.Fatal(err)
	}
	native := mountedView(t, view)
	layOut(t, native)
	native.Update()
	layOut(t, native)
	return record, native.UI
}

// typeIntoField presses a field, as a person clicking into it does, and types text.
func typeIntoField(t *testing.T, ui *fluidui.UI, node, text string) string {
	t.Helper()
	control, ok := ui.Lookup(viewdoc.WidgetID(node) + "::control")
	if !ok {
		control, ok = ui.Lookup(viewdoc.WidgetID(node))
	}
	if !ok {
		t.Fatalf("no field %q", node)
	}
	bounds, _ := ui.Bounds(control.ID)
	ui.PointerDown(bounds.X+bounds.W/2, bounds.Y+bounds.H/2)
	ui.PointerUp(bounds.X+bounds.W/2, bounds.Y+bounds.H/2)
	if ui.Focused() != control.ID {
		t.Fatalf("pressing %q focused %q", node, ui.Focused())
	}
	ui.TextInput(text)
	return control.Text
}

// A new record's number fields show 0, and typing a number replaces it: 2 makes 2,
// not 02, in a whole-number field and a decimal one alike.
func TestTypingIntoANewNumberFieldReplacesItsZero(t *testing.T) {
	record, ui := stockedHarness(t, stockedItem{})
	if shown := typeIntoField(t, ui, "count", "2"); shown != "2" {
		t.Fatalf("typing 2 into the count shows %q", shown)
	}
	if shown := typeIntoField(t, ui, "price", "2"); shown != "2" {
		t.Fatalf("typing 2 into the price shows %q", shown)
	}
	if got := record.Get(); got.Count != 2 || got.Price != 2 {
		t.Fatalf("the record holds %+v", got)
	}
}

// Clicking into a number that is already there selects it, so that typing a new one
// replaces it, as a NumberInput does. A plain text field keeps its caret.
func TestClickingIntoANumberSelectsIt(t *testing.T) {
	record, ui := stockedHarness(t, stockedItem{Count: 4, Price: 15.25})
	if shown := typeIntoField(t, ui, "price", "9.5"); shown != "9.5" {
		t.Fatalf("typing 9.5 over 15.25 shows %q", shown)
	}
	if got := record.Get(); got.Price != 9.5 || got.Count != 4 {
		t.Fatalf("the record holds %+v", got)
	}
	if note, ok := ui.Lookup(viewdoc.WidgetID("note") + "::control"); ok && note.SelectOnFocus {
		t.Fatal("a field bound to no number selects on focus")
	}
}
