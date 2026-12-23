package viewdoc

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestANewRowStartsItsChildrenAtTheTop(t *testing.T) {
	row, err := NewNode("row", "row_1")
	if err != nil {
		t.Fatal(err)
	}
	if row.Props["align"] != "start" {
		t.Fatalf("a new row has %v", row.Props["align"])
	}
	spec, _ := Component("row")
	for _, property := range spec.Props {
		if property.Key == "align" && property.Default != "center" {
			t.Fatalf("a row with no align still centres, but the Inspector says %v", property.Default)
		}
	}
}

func TestARowInAnExistingFileKeepsItsMeaning(t *testing.T) {
	window := &Window{ID: "w", Title: "w", Width: 400, Height: 300, Root: &Node{ID: "root", Type: "page", Children: []*Node{
		{ID: "old", Type: "row", Props: map[string]any{}},
		{ID: "new", Type: "row", Props: map[string]any{"align": "start"}},
	}}}
	defs, _, err := BuildWidgets(window, "", false)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]fluidui.FlexAlign{WidgetID("old"): fluidui.AlignCenter, WidgetID("new"): fluidui.AlignStart}
	found := 0
	for _, w := range defs {
		if align, ok := want[w.ID]; ok {
			found++
			if w.Flex.AlignItems != align {
				t.Errorf("%s aligns %v, want %v", w.ID, w.Flex.AlignItems, align)
			}
		}
	}
	if found != len(want) {
		t.Fatalf("found %d of the rows", found)
	}
}
