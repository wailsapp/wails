package fluidui

import (
	"fmt"
	"testing"
)

func TestVirtualCollectionTextScaleKeepsGeometryAndAnchors(t *testing.T) {
	t.Run("list", func(t *testing.T) {
		app := NewUI()
		list, err := app.AddVirtualList(VirtualListOptions{ID: "list", Bounds: Rect{W: 240, H: 120}, Count: 100, Paint: func(*Renderer, int, Rect, VirtualRowState) {}})
		if err != nil {
			t.Fatal(err)
		}
		_ = app.Layout(Rect{W: 300, H: 200})
		_ = app.ScrollTo("list", 0, 220)
		_ = app.SetTextScale(2)
		_ = app.Layout(Rect{W: 300, H: 200})
		if list.root.ScrollY != 440 || list.rowHeight() != 44 || list.root.ContentHeight != 4400 {
			t.Fatalf("scaled list lost anchor: %v/%v/%v", list.root.ScrollY, list.rowHeight(), list.root.ContentHeight)
		}
		bounds := list.RowBounds(11)
		app.PointerDown(bounds.X+10, bounds.Y+bounds.H/2)
		app.PointerUp(bounds.X+10, bounds.Y+bounds.H/2)
		if list.Selected() != 11 {
			t.Fatal("scaled list hit wrong row", list.Selected())
		}
	})
	t.Run("tree", func(t *testing.T) {
		app := NewUI()
		nodes := make([]TreeNode, 100)
		for i := range nodes {
			nodes[i] = TreeNode{ID: fmt.Sprint(i), Text: fmt.Sprint("Row ", i)}
		}
		tree, err := app.AddTreeView(TreeViewOptions{ID: "tree", Bounds: Rect{W: 240, H: 120}, Nodes: nodes})
		if err != nil {
			t.Fatal(err)
		}
		_ = app.Layout(Rect{W: 300, H: 200})
		_ = app.ScrollTo("tree", 0, 300)
		_ = app.SetTextScale(1.5)
		_ = app.Layout(Rect{W: 300, H: 200})
		if tree.root.ScrollY != 450 || tree.rowHeight() != 45 || tree.root.ContentHeight != 4500 {
			t.Fatal("tree scale lost anchor")
		}
		found := false
		for _, node := range app.AccessibilityTree() {
			if node.WidgetID == "tree::a11y:node:11" {
				found = true
				if node.Bounds.H != 45 {
					t.Fatal("semantic row differs from paint")
				}
			}
		}
		if !found {
			t.Fatal("scaled visible row missing from semantic tree")
		}
	})
	t.Run("grid", func(t *testing.T) {
		app := NewUI()
		items := make([]GridItem, 100)
		for i := range items {
			items[i] = GridItem{ID: fmt.Sprint(i)}
		}
		grid, err := app.AddVirtualGrid(VirtualGridOptions{ID: "grid", Bounds: Rect{W: 420, H: 200}, MinItemWidth: 100, ItemHeight: 60, Items: items, Paint: func(*Renderer, GridItem, int, Rect, GridItemState) {}})
		if err != nil {
			t.Fatal(err)
		}
		_ = app.Layout(Rect{W: 440, H: 220})
		oldColumns := grid.columns
		_ = app.ScrollTo("grid", 0, 144)
		_ = app.SetTextScale(2)
		_ = app.Layout(Rect{W: 440, H: 220})
		expected := float64((2*oldColumns)/grid.columns) * 132
		if grid.root.ScrollY != expected || grid.itemHeight() != 120 || grid.minWidth() != 200 {
			t.Fatalf("grid reflow lost item anchor: %v want%v", grid.root.ScrollY, expected)
		}
	})
}

func TestVirtualCollectionFixedSizeOptOut(t *testing.T) {
	app := NewUI()
	_ = app.SetTextScale(2)
	list, err := app.AddVirtualList(VirtualListOptions{ID: "fixed", Count: 2, RowHeight: 24, FixedRowHeight: true, Paint: func(*Renderer, int, Rect, VirtualRowState) {}})
	if err != nil {
		t.Fatal(err)
	}
	if list.rowHeight() != 24 {
		t.Fatal("fixed row opt out ignored")
	}
	grid, err := app.AddVirtualGrid(VirtualGridOptions{ID: "fixed-grid", Items: []GridItem{{ID: "a"}}, MinItemWidth: 60, ItemHeight: 40, FixedItemSize: true, Paint: func(*Renderer, GridItem, int, Rect, GridItemState) {}})
	if err != nil {
		t.Fatal(err)
	}
	if grid.itemHeight() != 40 || grid.minWidth() != 60 {
		t.Fatal("fixed image-card size changed")
	}
}
