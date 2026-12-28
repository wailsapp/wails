package fluidui

import (
	"fmt"
	"testing"
)

func listFixture(t *testing.T, count int) (*UI, *VirtualList, *[]int) {
	t.Helper()
	ui := NewUI()
	var painted []int
	list, err := ui.AddVirtualList(VirtualListOptions{ID: "list", Bounds: Rect{W: 200, H: 100}, RowHeight: 20, Count: count,
		Paint: func(r *Renderer, index int, b Rect, s VirtualRowState) { painted = append(painted, index) }})
	if err != nil {
		t.Fatal(err)
	}
	if err = ui.Layout(Rect{W: 400, H: 300}); err != nil {
		t.Fatal(err)
	}
	return ui, list, &painted
}

func TestVirtualListKeyboardAndCallbacks(t *testing.T) {
	ui, list, _ := listFixture(t, 50)
	var selected, activated, hovered []int
	list.onSelect = func(i int) { selected = append(selected, i) }
	list.onActivate = func(i int) { activated = append(activated, i) }
	list.onHover = func(i int) { hovered = append(hovered, i) }
	if err := ui.Focus("list"); err != nil {
		t.Fatal(err)
	}
	ui.KeyDown(KeyDown, false)
	ui.KeyDown(KeyDown, false)
	ui.KeyDown(KeyEnd, false)
	ui.KeyDown(KeyPageUp, false)
	ui.KeyDown(KeyHome, false)
	ui.KeyDown(KeyEnter, false)
	want := []int{0, 1, 49, 44, 0}
	if fmt.Sprint(selected) != fmt.Sprint(want) || fmt.Sprint(activated) != "[0]" {
		t.Fatalf("selected %v activated %v", selected, activated)
	}
	if list.Root().ScrollY != 0 {
		t.Fatalf("home did not scroll back: %v", list.Root().ScrollY)
	}
	// The pointer selects the row under it and reports hover changes once.
	ui.PointerMove(50, 50)
	ui.PointerMove(60, 55)
	ui.PointerDown(50, 50)
	ui.PointerUp(50, 50)
	if fmt.Sprint(hovered) != "[2]" || list.Selected() != 2 {
		t.Fatalf("hover %v selected %d", hovered, list.Selected())
	}
	ui.PointerMove(300, 50)
	if fmt.Sprint(hovered) != "[2 -1]" {
		t.Fatalf("leaving the rows did not clear the hover: %v", hovered)
	}
	// A key the application handles first never moves the selection.
	list.onKey = func(index int, key Key, mods Modifiers) bool { return key == KeyDown }
	ui.KeyDown(KeyDown, false)
	if list.Selected() != 2 {
		t.Fatalf("consumed key moved the selection to %d", list.Selected())
	}
}

func TestVirtualListCountAndReveal(t *testing.T) {
	ui, list, painted := listFixture(t, 50)
	list.Select(40)
	if list.Root().ScrollY == 0 {
		t.Fatal("selecting a far row did not scroll")
	}
	if b := list.RowBounds(40); b.H != 20 || b.Y < 0 || b.Y+b.H > 100 {
		t.Fatalf("selected row is not in the viewport: %+v", b)
	}
	list.SetCount(10)
	if list.Selected() != -1 || list.Root().ScrollY > 100 {
		t.Fatalf("shrinking kept a removed selection (%d) or a stale offset (%v)", list.Selected(), list.Root().ScrollY)
	}
	*painted = (*painted)[:0]
	r, err := newTestRenderer(400, 300, 1, NeutralLight())
	if err != nil {
		t.Skip(err)
	}
	ui.Draw(r)
	if len(*painted) == 0 || len(*painted) > 6 {
		t.Fatalf("painted %d rows of a 100px viewport", len(*painted))
	}
}
