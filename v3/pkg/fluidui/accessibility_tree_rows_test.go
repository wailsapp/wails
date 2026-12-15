package fluidui

import "testing"

func TestAccessibilityTreeRowsKeepGlobalAndSiblingPositions(t *testing.T) {
	app := NewUI()
	app.Viewport = Rect{W: 400, H: 400}
	tree, err := app.AddTreeView(TreeViewOptions{ID: "tree", Bounds: Rect{W: 300, H: 300}, Expanded: []string{"a", "b"}, Nodes: []TreeNode{
		{ID: "a"}, {ID: "b", Parent: "a"}, {ID: "c", Parent: "b"}, {ID: "d", Parent: "a"}, {ID: "e"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	checkRows := func(count int) {
		t.Helper()
		nodes := app.AccessibilityTree()
		if nodes[0].RowCount != count {
			t.Fatalf("outline count=%d want%d", nodes[0].RowCount, count)
		}
		index := 0
		for _, node := range nodes {
			if node.Role != AccessibilityTreeItem {
				continue
			}
			if node.RowIndex != index || node.RowCount != count {
				t.Fatalf("row %+v has wrong global position/count", node)
			}
			index++
		}
		if index != count {
			t.Fatalf("realized%d rows, want%d", index, count)
		}
	}
	checkRows(5)
	for _, n := range app.AccessibilityTree() {
		if n.Role == AccessibilityTreeItem && n.RowIndex == 2 && (n.PositionInSet != 1 || n.SetSize != 1 || n.Level != 3) {
			t.Fatalf("global index replaced sibling hierarchy: %+v", n)
		}
	}
	if err := tree.SetExpanded("b", false); err != nil {
		t.Fatal(err)
	}
	checkRows(4)
}
