package fluidui

import (
	"strconv"
	"testing"
)

// Each clickable container reads its children for its name and role. A snapshot
// indexes the widgets once for all of them, not again for each.
func TestAccessibilityTreeIndexesChildrenOnce(t *testing.T) {
	ui := NewUI()
	for i := 0; i < 5; i++ {
		id := strconv.Itoa(i)
		row := FlexRow(Text("Backups " + id).ID("title" + id)).ID(id).OnClick(func() {})
		if err := ui.AddTree(row); err != nil {
			t.Fatal(err)
		}
	}
	for snapshot := range 2 {
		before := ui.kids.builds
		nodes := ui.AccessibilityTree()
		if got := ui.kids.builds - before; got != 1 {
			t.Fatalf("snapshot %d indexed the children %d times", snapshot, got)
		}
		if len(nodes) != 10 || nodes[8].Name != "Backups 4" || nodes[8].Role != AccessibilityButton {
			t.Fatalf("snapshot %d: %d nodes, %q %q", snapshot, len(nodes), nodes[8].Name, nodes[8].Role)
		}
	}
	// The index lasts only for the snapshot, so the next one sees what changed.
	ui.byID["title4"].Text = "Restores"
	ui.byID["title4"].Parent = "3"
	if nodes := ui.AccessibilityTree(); accessibleNode(t, ui, "3").Name != "Backups 3 Restores" {
		t.Fatalf("stale index: %+v", nodes)
	}
}
