package atspi

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"testing"
)

func textTestNode() fluidui.AccessibilityNode {
	return fluidui.AccessibilityNode{ID: 1, Role: fluidui.AccessibilityTextArea, Bounds: fluidui.Rect{W: 200, H: 100}, VisibleBounds: fluidui.Rect{W: 200, H: 100}, Actions: fluidui.AccessibilitySetSelection | fluidui.AccessibilitySetText | fluidui.AccessibilityReplaceText, Text: &fluidui.AccessibilityTextSnapshot{Value: "A😀B\nCD", Anchor: 1, Caret: 2, Multiline: true, Boxes: []fluidui.AccessibilityTextBox{{Start: 0, End: 1, Bounds: fluidui.Rect{W: 10, H: 20}}, {Start: 1, End: 2, Bounds: fluidui.Rect{X: 10, W: 20, H: 20}}, {Start: 2, End: 3, Bounds: fluidui.Rect{Y: 20, W: 10, H: 20}}}, Runs: []fluidui.AccessibilityTextRun{{Start: 0, End: 3, Attributes: map[string]string{"weight": "700"}}}}}
}
func TestTextUnicodeGeometrySelectionAndEdits(t *testing.T) {
	n := textTestNode()
	a := testAdapter(t, []fluidui.AccessibilityNode{n})
	o := &textObject{a, nodePath(1)}
	if value, err := o.GetText(1, 2); err != nil || value != "😀" {
		t.Fatal(value, err)
	}
	if value, start, end, err := o.GetStringAtOffset(2, 3); err != nil || value != "B" || start != 2 || end != 3 {
		t.Fatal("wrapped line", value, start, end, err)
	}
	if start, end, err := o.GetSelection(0); err != nil || start != 1 || end != 2 {
		t.Fatal("selection", start, end, err)
	}
	if x, y, w, h, err := o.GetCharacterExtents(1, 0); err != nil || x != 120 || y != 200 || w != 40 || h != 40 {
		t.Fatal("geometry", x, y, w, h, err)
	}
	edit := &editableTextObject{a, nodePath(1)}
	if ok, err := edit.InsertText(1, "é", 2); err != nil || !ok {
		t.Fatal("insert rejected", err)
	}
	r := <-a.pending
	if r.command == nil || r.command.Start != 1 || r.command.End != 1 || r.command.Text != "é" {
		t.Fatal(r.command)
	}
	if ok, _ := edit.InsertText(1, "é", 1); ok {
		t.Fatal("split UTF8 accepted")
	}
	if ok, _ := o.SetSelection(0, 0, 20); ok {
		t.Fatal("out-of-bounds selection accepted")
	}
	n.Text.Protected = true
	a = testAdapter(t, []fluidui.AccessibilityNode{n})
	o = &textObject{a, nodePath(1)}
	if value, err := o.GetText(0, -1); err != nil || value != "" {
		t.Fatal("password value", value, err)
	}
	if role, _ := (&accessible{a, nodePath(1)}).GetRole(); role != 40 {
		t.Fatal("password role", role)
	}
}

func TestCompositeTableIndexAndTextStates(t *testing.T) {
	n := textTestNode()
	flags := states(n)
	if flags[0]&(1<<17) == 0 || flags[0]&(1<<16) != 0 {
		t.Fatal("multi-line text was misreported as modal", flags)
	}
	nodes := []fluidui.AccessibilityNode{{ID: 1, Role: fluidui.AccessibilityTable, RowCount: 1, ColumnCount: 2}, {ID: 2, Parent: 1, Role: fluidui.AccessibilityRow}, {ID: 3, Parent: 2, Role: fluidui.AccessibilityCell, RowIndex: 0, ColumnIndex: 0}, {ID: 4, Parent: 2, Role: fluidui.AccessibilityCell, RowIndex: 0, ColumnIndex: 1}}
	a := testAdapter(t, nodes)
	table := &tableObject{a, nodePath(1)}
	index, err := table.GetIndexAt(0, 1)
	if err != nil || index != 1 {
		t.Fatal(index, err)
	}
	if column, err := table.GetColumnAtIndex(index); err != nil || column != 1 {
		t.Fatal(column, err)
	}
	if ref, err := table.GetAccessibleAt(0, 1); err != nil || ref.Path != nodePath(4) {
		t.Fatal(ref, err)
	}
}

func TestLegacyBoundariesClipboardAndWake(t *testing.T) {
	n := textTestNode()
	n.Text = &fluidui.AccessibilityTextSnapshot{Value: "one two. Next!", Caret: 0}
	n.Actions |= fluidui.AccessibilityCopyText | fluidui.AccessibilityCutText | fluidui.AccessibilityPasteText
	a := testAdapter(t, []fluidui.AccessibilityNode{n})
	o := &textObject{a, nodePath(1)}
	for _, test := range []struct {
		offset     int32
		boundary   uint32
		direction  int
		want       string
		start, end int32
	}{{1, 1, 0, "one ", 0, 4}, {4, 2, 0, " two", 3, 7}, {1, 1, 1, "two. ", 4, 9}, {9, 3, -1, "one two. ", 0, 9}, {14, 0, -1, "!", 13, 14}} {
		value, start, end, err := o.legacyText(test.offset, test.boundary, test.direction)
		if err != nil || value != test.want || start != test.start || end != test.end {
			t.Fatal(test, value, start, end, err)
		}
	}
	wake := 0
	a.SetWake(func() { a.mu.Lock(); defer a.mu.Unlock(); wake++ })
	edit := &editableTextObject{a, nodePath(1)}
	if err := edit.CopyText(0, 3); err != nil {
		t.Fatal(err)
	}
	if wake != 1 {
		t.Fatal("request did not wake host")
	}
	r := <-a.pending
	if r.command.Action != fluidui.AccessibilityCopyText || r.command.End != 3 {
		t.Fatal(r)
	}
	a.SetWake(nil)
	if accepted, err := edit.PasteText(4); err != nil || !accepted {
		t.Fatal(err)
	}
	if wake != 1 {
		t.Fatal("cleared wake callback called")
	}
}

func TestSparseTableQueries(t *testing.T) {
	a := testAdapter(t, []fluidui.AccessibilityNode{
		{ID: 1, Role: fluidui.AccessibilityTable, RowCount: 1, ColumnCount: 1},
		{ID: 2, Role: fluidui.AccessibilityCell},
	})
	table := &tableObject{a, nodePath(1)}
	if name, err := table.GetColumnDescription(0); err != nil || name != "" {
		t.Fatalf("missing header = %q, %v", name, err)
	}
	if name, err := table.GetColumnDescription(-1); err == nil || name != "" {
		t.Fatalf("invalid column = %q, %v", name, err)
	}
	if selected, err := table.IsSelected(0, 0); err != nil || selected {
		t.Fatalf("missing cell = %v, %v", selected, err)
	}
	if selected, err := table.IsSelected(-1, 0); err == nil || selected {
		t.Fatalf("invalid row = %v, %v", selected, err)
	}
	if headers, err := (&tableCellObject{a, nodePath(2)}).GetColumnHeaderCells(); err != nil || len(headers) != 0 {
		t.Fatalf("cell outside table headers = %v, %v", headers, err)
	}
}
