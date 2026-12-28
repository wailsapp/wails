package fluidui

import (
	"fmt"
	"testing"
)

func gridFixture(t *testing.T, count int, o VirtualGridOptions) (*UI, *VirtualGrid, *[]string) {
	t.Helper()
	ui := NewUI()
	if err := ui.AddTree(idFlexColumn("host").Fluid().Height(Px(240))); err != nil {
		t.Fatal(err)
	}
	o.ID = "grid"
	o.Parent = "host"
	if o.Paint == nil {
		o.Paint = func(_ *Renderer, _ GridItem, _ int, _ Rect, _ GridItemState) {}
	}
	if o.Flex == nil {
		o.Flex = &FlexStyle{Grow: 1, Width: Percent(100), MinWidth: Px(0), MinHeight: Px(0)}
	}
	if o.MinItemWidth == 0 {
		o.MinItemWidth = 100
	}
	if o.ItemHeight == 0 {
		o.ItemHeight = 60
	}
	if o.Gap == 0 {
		o.Gap = 10
	}
	if o.Items == nil {
		o.Items = make([]GridItem, count)
		for i := range o.Items {
			o.Items[i] = GridItem{ID: fmt.Sprintf("item-%04d", i)}
		}
	}
	grid, err := ui.AddVirtualGrid(o)
	if err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 400, H: 300}); err != nil {
		t.Fatal(err)
	}
	return ui, grid, nil
}

func TestVirtualGridResponsiveLayoutAndIdentity(t *testing.T) {
	ui, grid, _ := gridFixture(t, 1000, VirtualGridOptions{})
	// 400px viewport, 10px scrollbar gutter, 10px gaps: three 123.33px cards.
	if grid.Columns() != 3 || grid.Count() != 1000 {
		t.Fatalf("columns %d count %d", grid.Columns(), grid.Count())
	}
	if b := grid.ItemBounds("item-0000"); b.X != 0 || b.Y != 0 || b.H != 60 || b.W < 123 || b.W > 124 {
		t.Fatalf("first card bounds %+v", b)
	}
	if b := grid.ItemBounds("item-0001"); b.X <= 120 || b.X >= 134 {
		t.Fatalf("second card is not in the next slot: %+v", b)
	}
	if b := grid.ItemBounds("item-0999"); b != (Rect{}) {
		t.Fatalf("offscreen card reported bounds %+v", b)
	}
	grid.Select("item-0900")
	if grid.Selected() != "item-0900" || grid.Root().ScrollY == 0 {
		t.Fatalf("selection %q scroll %v", grid.Selected(), grid.Root().ScrollY)
	}
	if b := grid.ItemBounds("item-0900"); b.H != 60 || b.Y < 0 || b.Y+b.H > 240 {
		t.Fatalf("selected card is not revealed: %+v", b)
	}

	// Reflow changes the column count but the selection follows the item ID.
	if err := ui.Layout(Rect{W: 800, H: 300}); err != nil {
		t.Fatal(err)
	}
	if grid.Columns() <= 3 {
		t.Fatalf("wide viewport kept %d columns", grid.Columns())
	}
	if grid.Selected() != "item-0900" {
		t.Fatalf("reflow changed the selected identity: %q", grid.Selected())
	}
	grid.Reveal("item-0900")
	if b := grid.ItemBounds("item-0900"); b.H != 60 || b.Y < 0 || b.Y+b.H > 240 {
		t.Fatalf("revealed card after reflow: %+v", b)
	}

	// Reordering and replacing the collection keep selection and focus by ID.
	reordered := make([]GridItem, 0, 1000)
	for i := 999; i >= 0; i-- {
		reordered = append(reordered, GridItem{ID: fmt.Sprintf("item-%04d", i), Data: i})
	}
	if err := grid.SetItems(reordered); err != nil {
		t.Fatal(err)
	}
	if grid.Selected() != "item-0900" || grid.Focused() != "item-0900" || grid.Count() != 1000 {
		t.Fatalf("reorder changed identity: selected %q focused %q count %d", grid.Selected(), grid.Focused(), grid.Count())
	}
	if err := grid.SetItems(reordered[:10]); err != nil {
		t.Fatal(err)
	}
	if grid.Selected() != "" || grid.Focused() != "" || grid.Count() != 10 {
		t.Fatalf("removed selection survived: %q %q %d", grid.Selected(), grid.Focused(), grid.Count())
	}
}

func TestVirtualGridKeyboardNavigation(t *testing.T) {
	ui, grid, _ := gridFixture(t, 20, VirtualGridOptions{})
	var selected, activated, keys []string
	grid.onSelect = func(id string) { selected = append(selected, id) }
	grid.onActivate = func(id string) { activated = append(activated, id) }
	grid.onKey = func(id string, key Key, _ Modifiers) bool {
		keys = append(keys, fmt.Sprintf("%s:%s", id, key))
		return key == KeyF2
	}
	if err := ui.Focus("grid"); err != nil {
		t.Fatal(err)
	}
	ui.KeyDown(KeyDown, false) // first arrow lands on the focused card
	ui.KeyDown(KeyDown, false)
	ui.KeyDown(KeyRight, false)
	ui.KeyDown(KeyUp, false)
	ui.KeyDown(KeyEnd, false)
	ui.KeyDown(KeyHome, false)
	ui.KeyDown(KeyPageDown, false)
	ui.KeyDown(KeyEnter, false)
	if got, want := fmt.Sprint(selected), "[item-0000 item-0003 item-0004 item-0001 item-0019 item-0000 item-0009]"; got != want {
		t.Fatalf("selected %s, want %s", got, want)
	}
	if fmt.Sprint(activated) != "[item-0009]" {
		t.Fatalf("activated %v", activated)
	}
	if len(keys) == 0 || keys[0] != "item-0000:down" {
		t.Fatalf("application key hook saw %v", keys)
	}
	// A key the application consumes never moves the selection.
	ui.KeyDown(KeyF2, false)
	if grid.Selected() != "item-0009" {
		t.Fatalf("consumed key moved selection to %q", grid.Selected())
	}
}

func TestVirtualGridPointerHoverAndPress(t *testing.T) {
	ui, grid, _ := gridFixture(t, 20, VirtualGridOptions{})
	var hovered, selected, activated []string
	grid.onHover = func(id string) { hovered = append(hovered, id) }
	grid.onSelect = func(id string) { selected = append(selected, id) }
	grid.onActivate = func(id string) { activated = append(activated, id) }

	ui.PointerMove(20, 20)
	if fmt.Sprint(hovered) != "[item-0000]" || grid.Hovered() != "item-0000" {
		t.Fatalf("hover %v / %q", hovered, grid.Hovered())
	}
	ui.PointerMove(128, 20) // the gap after a 123.33px card
	if fmt.Sprint(hovered) != "[item-0000 ]" || grid.Hovered() != "" {
		t.Fatalf("gap hover %v / %q", hovered, grid.Hovered())
	}
	ui.PointerMove(20, 80) // the second row
	if grid.IDAt(20, 80) != "item-0003" {
		t.Fatalf("IDAt second row = %q", grid.IDAt(20, 80))
	}
	ui.PointerDown(20, 80)
	ui.PointerUp(20, 80)
	if grid.Selected() != "item-0003" || fmt.Sprint(selected) != "[item-0003]" {
		t.Fatalf("pointer selected %q / %v", grid.Selected(), selected)
	}
	ui.PointerDown(20, 80)
	ui.PointerUp(20, 80)
	if fmt.Sprint(activated) != "[item-0003]" {
		t.Fatalf("double click activated %v", activated)
	}

	// An application press inside the card consumes selection entirely.
	grid.onPress = func(id string, x, y float64) bool {
		if id == "item-0004" && x > 0 && y > 0 {
			return true
		}
		return false
	}
	ui.PointerDown(150, 80)
	ui.PointerUp(150, 80)
	if grid.Selected() != "item-0003" {
		t.Fatalf("consumed press selected %q", grid.Selected())
	}
}

func TestVirtualGridEmptySmallAndInvalid(t *testing.T) {
	ui, grid, _ := gridFixture(t, 0, VirtualGridOptions{})
	if grid.Count() != 0 || grid.ItemBounds("missing") != (Rect{}) {
		t.Fatalf("empty grid: count %d", grid.Count())
	}
	if err := ui.Focus("grid"); err != nil {
		t.Fatal(err)
	}
	ui.KeyDown(KeyDown, false)
	ui.KeyDown(KeyEnd, false)
	if grid.Selected() != "" {
		t.Fatalf("empty grid selected %q", grid.Selected())
	}
	if grid.content.Bounds.H != 240 {
		t.Fatalf("empty grid sized its content to %v instead of the viewport", grid.content.Bounds.H)
	}

	// A collection smaller than one screen has no scrollable content.
	if err := grid.SetItems([]GridItem{{ID: "a"}, {ID: "b"}}); err != nil {
		t.Fatal(err)
	}
	if grid.Root().ScrollY != 0 || grid.content.Bounds.H != 240 {
		t.Fatalf("small grid scrolled or grew: offset %v height %v", grid.Root().ScrollY, grid.content.Bounds.H)
	}
	grid.Select("b")
	ui.KeyDown(KeyRight, false)
	ui.KeyDown(KeyDown, false)
	if grid.Selected() != "b" {
		t.Fatalf("small grid moved past its last card: %q", grid.Selected())
	}

	if err := grid.SetItems([]GridItem{{ID: "a"}, {ID: "a"}}); err == nil || grid.Count() != 2 {
		t.Fatalf("duplicate IDs were accepted: %v count %d", err, grid.Count())
	}
	if err := grid.SetItems([]GridItem{{ID: ""}}); err == nil {
		t.Fatal("empty ID was accepted")
	}
	if _, err := ui.AddVirtualGrid(VirtualGridOptions{ID: "bad"}); err == nil {
		t.Fatal("grid without a painter was accepted")
	}
}

func TestVirtualGridPaintsOnlyVisibleRows(t *testing.T) {
	painted := map[string]int{}
	ui, grid, _ := gridFixture(t, 1000, VirtualGridOptions{Paint: func(_ *Renderer, item GridItem, _ int, _ Rect, _ GridItemState) {
		painted[item.ID]++
	}})
	grid.Select("item-0900")
	painted = map[string]int{}
	r, err := newTestRenderer(400, 300, 1, NeutralLight())
	if err != nil {
		t.Skip(err)
	}
	ui.Draw(r)
	if len(painted) == 0 || len(painted) > 3*5 {
		t.Fatalf("painted %d cards for a 240px viewport", len(painted))
	}
	if painted["item-0900"] == 0 {
		t.Fatal("the selected card was not painted")
	}
	if painted["item-0000"] != 0 {
		t.Fatal("a card far outside the viewport was painted")
	}
}
