package fluidui

import (
	"fmt"
	"reflect"
	"testing"
)

func treeFixture(t *testing.T) (*UI, *TreeView) {
	t.Helper()
	ui := NewUI()
	tree, err := ui.AddTreeView(TreeViewOptions{ID: "tree", Bounds: Rect{W: 260, H: 100}, Nodes: []TreeNode{
		{ID: "src", Text: "Source"}, {ID: "a", Parent: "src", Text: "Alpha"}, {ID: "disabled", Parent: "src", Text: "Disabled", Disabled: true},
		{ID: "sub", Parent: "src", Text: "Subfolder"}, {ID: "b", Parent: "sub", Text: "Beta"}, {ID: "z", Text: "Zebra"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if err = ui.Layout(Rect{W: 400, H: 300}); err != nil {
		t.Fatal(err)
	}
	if err = ui.Focus("tree"); err != nil {
		t.Fatal(err)
	}
	return ui, tree
}

func TestTreeKeyboard(t *testing.T) {
	ui, tree := treeFixture(t)
	var selected, activated string
	tree.onSelect = func(id string) { selected = id }
	tree.onActivate = func(id string) { activated = id }
	checks := []struct {
		key   Key
		focus string
		rows  int
	}{
		{KeyRight, "src", 5}, {KeyRight, "a", 5}, {KeyDown, "sub", 5}, {KeyRight, "sub", 6},
		{KeyRight, "b", 6}, {KeyLeft, "sub", 6}, {KeyLeft, "sub", 5}, {KeyEnd, "z", 5},
		{KeyHome, "src", 5}, {KeyLeft, "src", 2}, {KeyDown, "z", 2},
	}
	for _, check := range checks {
		ui.KeyDown(check.key, false)
		if tree.focused != check.focus || len(tree.rows) != check.rows {
			t.Fatalf("%s: state=%+v rows=%d", check.key, tree.State(), len(tree.rows))
		}
	}
	ui.KeyDown(KeyEnter, false)
	if activated != "z" || selected != "z" {
		t.Fatalf("callbacks select=%s activate=%s", selected, activated)
	}
	if tree.Root().ScrollY != 0 {
		t.Fatal("collapse left stale scrolling")
	}
}

func TestTreeTypeaheadAndCallbacks(t *testing.T) {
	ui, tree := treeFixture(t)
	ui.TextInput("z")
	if tree.selected != "z" {
		t.Fatal(tree.State())
	}
	tree.search = typeaheadSearch{}
	ui.TextInputWithModifiers("s", Modifiers{Alt: true})
	if tree.selected != "z" {
		t.Fatal("Alt typeahead changed selection")
	}
	tree.onSelect = func(string) { _ = ui.Remove("tree") }
	ui.TextInput("ss")
	if tree.registered() {
		t.Fatal("callback did not remove tree")
	}
	if err := tree.SetNodes(nil); err == nil {
		t.Fatal("stale controller accepted nodes")
	}
}

func TestTreeReplacementIsAtomicAndDetached(t *testing.T) {
	_, tree := treeFixture(t)
	before := tree.State()
	for _, nodes := range [][]TreeNode{
		{{ID: "x", Parent: "x"}}, {{ID: "x", Parent: "y"}, {ID: "y", Parent: "x"}},
		{{ID: "x", Parent: "missing"}}, {{ID: "x"}, {ID: "x"}}, {{Text: "empty"}},
	} {
		if err := tree.SetNodes(nodes); err == nil {
			t.Fatal("invalid forest accepted", nodes)
		}
		if !reflect.DeepEqual(before, tree.State()) || len(tree.rows) != 2 {
			t.Fatal("failed replacement changed tree")
		}
	}
	nodes := []TreeNode{{ID: "new", Text: "Original"}}
	if err := tree.SetNodes(nodes); err != nil {
		t.Fatal(err)
	}
	nodes[0].Text = "Mutated"
	if tree.nodes["new"].Text != "Original" || tree.focused != "new" {
		t.Fatal("replacement borrowed data or lost focus")
	}
}

func TestTreeRevealCollapseAndLargeForest(t *testing.T) {
	ui, tree := treeFixture(t)
	if err := tree.Select("b"); err != nil {
		t.Fatal(err)
	}
	if !tree.expanded["src"] || !tree.expanded["sub"] || tree.Root().ScrollY <= 0 {
		t.Fatal("selection not revealed")
	}
	if err := tree.SetExpanded("src", false); err != nil {
		t.Fatal(err)
	}
	if tree.focused != "src" || tree.selected != "b" || tree.Root().ScrollY != 0 {
		t.Fatal(tree.State())
	}
	nodes := make([]TreeNode, 10000)
	for i := range nodes {
		nodes[i] = TreeNode{ID: fmt.Sprint(i)}
	}
	if err := tree.SetNodes(nodes); err != nil {
		t.Fatal(err)
	}
	if len(ui.widgets) != 2 {
		t.Fatalf("tree allocated %d retained widgets", len(ui.widgets))
	}
	ui.KeyDown(KeyEnd, false)
	if tree.selected != "9999" || tree.Root().ScrollY < 290000 {
		t.Fatal("last node not revealed")
	}
	ui.KeyDown(KeyHome, false)
	if tree.Root().ScrollY != 0 {
		t.Fatal("first node not revealed")
	}
}

func TestTreePointerUsesScrolledRowsAndScrollbar(t *testing.T) {
	ui, tree := treeFixture(t)
	_ = tree.SetExpanded("src", true)
	ui.PointerDown(55, 45)
	if tree.selected != "a" {
		t.Fatal(tree.State())
	}
	ui.PointerUp(55, 45)
	_ = ui.ScrollTo("tree", 0, 50)
	ui.PointerDown(55, 65) // subfolder at content y=115
	if tree.selected != "sub" {
		t.Fatal(tree.State())
	}
	ui.PointerUp(55, 65)
	before := tree.selected
	ui.PointerDown(255, 85)
	if tree.selected != before || ui.scrollDrag == nil {
		t.Fatal("scrollbar click selected a tree node")
	}
	ui.PointerUp(255, 85)
}

func TestTreeRespectsModalAndPointerFocusRemoval(t *testing.T) {
	ui, tree := treeFixture(t)
	if err := ui.AddTree(idDialog("modal", idInput("input")).Title("Dialog").Open()); err != nil {
		t.Fatal(err)
	}
	ui.KeyDown(KeyDown, false)
	if tree.selected != "" {
		t.Fatal("tree stole key through modal")
	}
	if err := ui.Remove("modal"); err != nil {
		t.Fatal(err)
	}
	ui.Blur()
	tree.root.OnEvent = func(e Event) {
		if e.Type == Focus {
			_ = ui.Remove("tree")
		}
	}
	ui.PointerDown(55, 10)
	if tree.selected != "" {
		t.Fatal("stale click selected after removal")
	}
}

func TestTreeFocusCallbackCannotClickReplacementNodes(t *testing.T) {
	ui, tree := treeFixture(t)
	ui.Blur()
	selected := false
	tree.onSelect = func(string) { selected = true }
	tree.root.OnEvent = func(e Event) {
		if e.Type == Focus {
			_ = tree.SetNodes([]TreeNode{{ID: "src", Text: "Replacement"}})
		}
	}
	ui.PointerDown(55, 10)
	if selected {
		t.Fatal("click targeted replacement forest")
	}
}

func TestTreeSelectionScrollCallbackCanRemoveTree(t *testing.T) {
	ui, tree := treeFixture(t)
	_ = tree.SetExpanded("src", true)
	selected := false
	tree.onSelect = func(string) { selected = true }
	tree.root.OnEvent = func(e Event) {
		if e.Type == Scroll {
			_ = ui.Remove("tree")
		}
	}
	ui.KeyDown(KeyEnd, false)
	if tree.registered() || selected {
		t.Fatal("old selection callback survived tree removal")
	}
}

func TestTreeFindsRowsByPoint(t *testing.T) {
	ui, tree := treeFixture(t)
	if err := tree.SetExpanded("src", true); err != nil {
		t.Fatal(err)
	}
	b, ok := tree.RowBounds("a")
	if !ok {
		t.Fatal("no row for an open child")
	}
	if id, ok := tree.RowAt(b.X+4, b.Y+b.H/2); !ok || id != "a" {
		t.Fatalf("RowAt %q %v", id, ok)
	}
	if _, ok := tree.RowBounds("b"); ok {
		t.Fatal("a row inside a closed branch has bounds")
	}
	if _, ok := tree.RowAt(b.X+4, 400); ok {
		t.Fatal("a row outside the tree")
	}
	_ = ui
}

func TestTreeSetTreeOpensWhatItIsToldAndNoMore(t *testing.T) {
	_, tree := treeFixture(t)
	nodes := []TreeNode{{ID: "p", Text: "P"}, {ID: "c", Parent: "p", Text: "C"}, {ID: "q", Text: "Q"}, {ID: "d", Parent: "q", Text: "D"}}
	reported := 0
	tree.onExpand = func(TreeExpansion) { reported++ }
	if err := tree.SetTree(nodes, []string{"p", "gone"}); err != nil {
		t.Fatal(err)
	}
	if _, ok := tree.RowBounds("c"); !ok {
		t.Fatal("an open branch is closed")
	}
	if _, ok := tree.RowBounds("d"); ok {
		t.Fatal("a branch not named is open")
	}
	if reported != 0 {
		t.Fatal("SetTree reported expansions")
	}
}

func TestTreeManualPressLeavesTheChoiceToTheOwner(t *testing.T) {
	ui := NewUI()
	chosen, pressed := "", ""
	tree, err := ui.AddTreeView(TreeViewOptions{ID: "tree", Bounds: Rect{W: 260, H: 200}, ManualPress: true, Expanded: []string{"p"},
		Nodes:    []TreeNode{{ID: "p", Text: "P"}, {ID: "c", Parent: "p", Text: "C"}},
		OnSelect: func(id string) { chosen = id }})
	if err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 400, H: 300}); err != nil {
		t.Fatal(err)
	}
	tree.Root().OnPointer = func(ev PointerEvent) bool {
		if ev.Phase == PointerPress {
			pressed, _ = tree.RowAt(ev.X, ev.Y)
		}
		return false
	}
	b, _ := tree.RowBounds("c")
	ui.PointerDown(b.X+120, b.Y+b.H/2)
	ui.PointerUp(b.X+120, b.Y+b.H/2)
	if chosen != "" || pressed != "c" {
		t.Fatalf("chosen %q, pressed %q", chosen, pressed)
	}
	// The arrow is still the tree's.
	p, _ := tree.RowBounds("p")
	ui.PointerDown(p.X+8, p.Y+p.H/2)
	ui.PointerUp(p.X+8, p.Y+p.H/2)
	if _, open := tree.RowBounds("c"); open {
		t.Fatal("the arrow did not close the branch")
	}
}

func TestTreeRowsSayTheirOwnTooltip(t *testing.T) {
	ui := NewUI()
	tree, err := ui.AddTreeView(TreeViewOptions{ID: "tree", Bounds: Rect{W: 260, H: 200}, Nodes: []TreeNode{{ID: "a", Text: "A"}, {ID: "b", Text: "B"}},
		RowTooltip: func(id string) string { return "row " + id }})
	if err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 400, H: 300}); err != nil {
		t.Fatal(err)
	}
	b, _ := tree.RowBounds("b")
	ui.PointerMove(b.X+20, b.Y+b.H/2)
	if got := tree.Root().Tooltip; got != "row b" {
		t.Fatalf("tooltip %q", got)
	}
}

func TestTreeRowsCanBeDroppedOnEachOther(t *testing.T) {
	ui := NewUI()
	tree, err := ui.AddTreeView(TreeViewOptions{ID: "tree", Bounds: Rect{W: 260, H: 200}, ManualPress: true, Nodes: []TreeNode{{ID: "a", Text: "A"}, {ID: "b", Text: "B"}}})
	if err != nil {
		t.Fatal(err)
	}
	root := tree.Root()
	root.Draggable, root.DragType, root.DragData = true, "row", "a"
	root.DropTypes = []string{"row"}
	if err := ui.Layout(Rect{W: 400, H: 300}); err != nil {
		t.Fatal(err)
	}
	if ui.acceptsDrop(root, DragEvent{Source: "tree", DataType: "row"}) {
		t.Fatal("a widget took a drop on itself without asking to")
	}
	root.DropOnSelf = true
	if !ui.acceptsDrop(root, DragEvent{Source: "tree", DataType: "row"}) {
		t.Fatal("DropOnSelf was ignored")
	}
}

func TestAContextMenuCanDependOnWhereItOpens(t *testing.T) {
	ui := NewUI()
	at := 0.
	region := &Widget{ID: "region", Kind: ContextMenuKind, Bounds: Rect{W: 100, H: 100}, OptionsAt: func(x, y float64) []SelectOption {
		at = y
		return []SelectOption{{Value: "here", Label: "Here"}}
	}}
	if err := ui.Add(region); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 400, H: 300}); err != nil {
		t.Fatal(err)
	}
	if err := ui.OpenContextMenu("region", 10, 42); err != nil {
		t.Fatal(err)
	}
	if at != 42 || len(region.Options) != 1 {
		t.Fatalf("at %v, options %v", at, region.Options)
	}
}
