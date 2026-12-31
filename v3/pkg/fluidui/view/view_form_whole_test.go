package view

import (
	"reflect"
	"sync"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// stockCount is a record whose count is an int, as a data file's int field makes one.
type stockCount struct {
	ID    string
	Count int
}

// A field bound to an int takes no fraction. 1.5 used to wait in the field, unsaved
// and unexplained, while the record kept its old count: now the form says why, and a
// save waits for a whole number.
func TestAFormFieldOfAnIntRefusesAFractionAndSaysWhy(t *testing.T) {
	b := NewBindings()
	var mu sync.Mutex
	var saved []stockCount
	rows := fluidui.NewProperty[[]stockCount](nil)
	current := fluidui.NewProperty(stockCount{})
	BindSource(b, Source[stockCount]{Name: "counts", Kind: "stockCount", Shape: reflect.TypeFor[stockCount](), Rows: rows, Current: current,
		New: func() error { current.Set(stockCount{}); return nil },
		Save: func(record stockCount) error {
			mu.Lock()
			defer mu.Unlock()
			saved = append(saved, record)
			return nil
		},
		Delete: func(stockCount) error { return nil }})
	h := mountNodes(t, b, `{"id": "form", "type": "form", "events": {"submit": "counts.save"}, "children": [
	  {"id": "count", "type": "input", "props": {"label": "Count"}, "bindings": {"value": {"source": "counts.current.count", "mode": "twoWay"}}},
	  {"id": "save", "type": "button", "props": {"label": "Save", "buttonType": "submit"}}]}`)
	savedCount := func() int {
		mu.Lock()
		defer mu.Unlock()
		return len(saved)
	}

	h.typeInto("count", "1.5")
	h.press(viewdoc.WidgetID("save"))
	h.settle()
	if got := h.fieldError("count"); got != "Enter a whole number." {
		t.Fatalf("a fraction in an int's field says %q", got)
	}
	if savedCount() != 0 || current.Get().Count != 0 {
		t.Fatalf("a fraction reached the record: saved %v, current %v", saved, current.Get())
	}

	h.typeInto("count", "2")
	h.press(viewdoc.WidgetID("save"))
	h.until("the save", func() bool { return savedCount() == 1 })
	if got := h.fieldError("count"); got != "" {
		t.Fatalf("a whole number still shows %q", got)
	}
	if saved[0].Count != 2 {
		t.Fatalf("saved %v, want a count of 2", saved[0])
	}
}

// A field of a float64 takes a fraction as it always has.
func TestFieldRulesTellAWholeNumberFromAFraction(t *testing.T) {
	whole := fluidui.FieldRules{Whole: true}
	for text, want := range map[string]string{"": "", "3": "", "-4": "", "1.5": "Enter a whole number.", "two": "Enter a number."} {
		if got := whole.Problem(text); got != want {
			t.Errorf("whole number rules on %q say %q, want %q", text, got, want)
		}
	}
	if got := (fluidui.FieldRules{Number: true}).Problem("1.5"); got != "" {
		t.Errorf("a number field refuses 1.5: %q", got)
	}
}
