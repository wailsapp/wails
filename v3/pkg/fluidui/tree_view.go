package fluidui

import (
	"fmt"
	"slices"
	"sort"

	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

// TreeNode uses stable IDs and parent IDs rather than pointers. Siblings retain
// input order. Branch permits an empty node to expand before children are loaded.
// Disabled nodes remain visible but cannot be selected or expanded by the user.
type TreeNode struct {
	ID, Parent, Text string
	Branch, Disabled bool
	Icon             lucide.Icon   // shown before the text
	Detail           string        // quieter text after it, cut first when a row is short
	Badges           []lucide.Icon // at the row's end, for what state a node is in
	Muted            bool          // drawn quietly, without being disabled
}

type TreeExpansion struct {
	ID       string
	Expanded bool
}

type TreeViewOptions struct {
	ID, Parent     string
	Bounds         Rect
	Flex           *FlexStyle
	Nodes          []TreeNode
	Selected       string
	Expanded       []string
	RowHeight      float64 // Defaults to 30 logical pixels, following text scale.
	FixedRowHeight bool    // keep an intentional fixed row height
	Indent         float64 // Each level's indent. Defaults to 18.
	TextSize       float64 // Defaults to 14.
	Guides         bool    // Draws lines connecting parents to their children.
	// ManualPress leaves selecting a pressed row to the owner, who has Widget.OnPointer
	// on Root, RowAt and SetMarked for selections of several rows or dragging them. The
	// disclosure arrows and the keyboard work as before.
	ManualPress bool
	RowTooltip  func(id string) string // what hovering a row says
	OnSelect    func(string)
	OnActivate  func(string)
	OnExpand    func(TreeExpansion)
}

type TreeViewState struct {
	Selected, Focused string
	Expanded          []string
}

// TreeDropPosition says where a drag would land relative to a row.
type TreeDropPosition int

const (
	TreeDropNone TreeDropPosition = iota
	TreeDropBefore
	TreeDropAfter
	TreeDropInside
)

// TreeDrop is the indicator for a drag over the tree. The owner works out what a drag
// means and says so here: the tree draws it, and scrolls nothing.
type TreeDrop struct {
	ID       string
	Position TreeDropPosition
}

type treeRow struct {
	id    string
	depth int
}

// TreeView is a single-select tree with one keyboard tab stop. It paints only
// viewport rows, independent of the number of nodes. All methods belong on the
// UI goroutine. Load children elsewhere and publish them with SetNodes.
type TreeView struct {
	ui                   *UI
	root, content        *Widget
	nodes                map[string]TreeNode
	children             map[string][]string
	expanded             map[string]bool
	rows                 []treeRow
	positions            map[string]int
	selected, focused    string
	marked               map[string]bool
	drop                 TreeDrop
	indent, textSize     float64
	guides, manualPress  bool
	baseRowHeight        float64
	fixedRowHeight       bool
	layoutScale          float64
	revision             uint64
	search               typeaheadSearch
	onSelect, onActivate func(string)
	onExpand             func(TreeExpansion)
	rowTooltip           func(string) string
	hovered              string
}

func (ui *UI) AddTreeView(options TreeViewOptions) (*TreeView, error) {
	return addMounted[*TreeView](ui, idNewTreeView(options.ID, options))
}

// NewTreeView is an expandable tree. Options.ID is replaced by id. Use Into to
// reach its *TreeView.
func NewTreeView(options TreeViewOptions) Element {
	return idNewTreeView(placeholderID(), options)
}

// idNewTreeView is NewTreeView with the ID it is given.
func idNewTreeView(id string, options TreeViewOptions) Element {
	height := options.RowHeight
	if height == 0 {
		height = 30
	}
	if !finite(height) || height < 20 {
		return failedElement(id, fmt.Errorf("tree row height must be finite and at least 20"))
	}
	if options.Indent == 0 {
		options.Indent = 18
	}
	if options.TextSize == 0 {
		options.TextSize = 14
	}
	if !finite(options.Indent) || options.Indent < 0 || !finite(options.TextSize) || options.TextSize <= 0 {
		return failedElement(id, fmt.Errorf("tree indent and text size must be finite"))
	}
	nodes, children, err := treeNodes(options.Nodes)
	if err != nil {
		return failedElement(id, err)
	}
	t := &TreeView{ui: unmounted, nodes: nodes, children: children, expanded: map[string]bool{}, marked: map[string]bool{}, indent: options.Indent, textSize: options.TextSize, guides: options.Guides, manualPress: options.ManualPress, baseRowHeight: height, fixedRowHeight: options.FixedRowHeight,
		onSelect: options.OnSelect, onActivate: options.OnActivate, onExpand: options.OnExpand, rowTooltip: options.RowTooltip}
	for _, branch := range options.Expanded {
		if !t.branch(branch) {
			return failedElement(id, fmt.Errorf("unknown tree branch %q", branch))
		}
		t.expanded[branch] = true
	}
	if options.Selected != "" {
		if node, ok := nodes[options.Selected]; !ok || node.Disabled {
			return failedElement(id, fmt.Errorf("unselectable tree node %q", options.Selected))
		}
		t.selected, t.focused = options.Selected, options.Selected
		t.expandAncestors(options.Selected)
	}
	content := idNewCustom(id+"::rows", t.paint)
	t.content = content.Widget
	root := idScrollArea(id, content)
	t.root = root.Widget
	t.root.StateProvider = t
	t.root.Parent = options.Parent
	if options.Bounds != (Rect{}) {
		t.root.Bounds = options.Bounds
	}
	if options.Flex != nil {
		root = root.WithFlex(*options.Flex)
	}
	t.root.component = &componentHooks{
		key: t.key, pointer: t.pointer, text: t.text, hover: t.hover,
		// A row, not the whole tree, is what a drag lands on: see SetDrop.
		dropPaint:   func(*Renderer, *Widget, DragEvent) {},
		afterLayout: func(*UI, *Widget) { t.layout() },
	}
	t.root.OnEvent = func(e Event) {
		if e.Type == Focus {
			t.restoreFocus()
			t.reveal()
		}
	}
	return mounted(root, t, func(ui *UI) {
		t.ui = ui
		t.layoutScale = t.rowScale()
		t.refresh()
	}, nil)
}

// treeNodes validates the entire forest before changing retained state. Iterative
// traversal also accepts deeply nested trees without recursing on the Go stack.
func treeNodes(input []TreeNode) (map[string]TreeNode, map[string][]string, error) {
	nodes := make(map[string]TreeNode, len(input))
	children := make(map[string][]string)
	for _, node := range input {
		if _, exists := nodes[node.ID]; node.ID == "" || exists {
			return nil, nil, fmt.Errorf("tree node IDs must be nonempty and unique: %q", node.ID)
		}
		if node.Text == "" {
			node.Text = node.ID
		}
		nodes[node.ID] = node
		children[node.Parent] = append(children[node.Parent], node.ID)
	}
	for _, node := range input {
		if _, exists := nodes[node.Parent]; node.Parent != "" && !exists {
			return nil, nil, fmt.Errorf("unknown tree parent %q", node.Parent)
		}
	}
	pending := slices.Clone(children[""])
	visited := 0
	for len(pending) > 0 {
		id := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		visited++
		pending = append(pending, children[id]...)
	}
	if visited != len(nodes) {
		return nil, nil, fmt.Errorf("tree parents contain a cycle")
	}
	return nodes, children, nil
}

func (t *TreeView) Root() *Widget { return t.root }

func (t *TreeView) State() TreeViewState {
	state := TreeViewState{Selected: t.selected, Focused: t.focused}
	for id := range t.expanded {
		state.Expanded = append(state.Expanded, id)
	}
	sort.Strings(state.Expanded)
	return state
}

func (t *TreeView) registered() bool { return t.ui.byID[t.root.ID] == t.root }

// SetNodes atomically replaces the forest, retaining selection and expansion by
// ID where possible. Invalid input leaves the current tree unchanged. It does
// not invoke action callbacks. The input is copied.
func (t *TreeView) SetNodes(input []TreeNode) error {
	if !t.registered() {
		return fmt.Errorf("tree is no longer registered")
	}
	nodes, children, err := treeNodes(input)
	if err != nil {
		return err
	}
	t.nodes, t.children = nodes, children
	for id := range t.expanded {
		if !t.branch(id) {
			delete(t.expanded, id)
		}
	}
	if node, exists := nodes[t.selected]; !exists || node.Disabled {
		t.selected = ""
	}
	t.refresh()
	t.layout()
	return nil
}

// SetTree replaces the nodes and which branches are open in one step, without
// invoking OnExpand. A branch not in expanded is closed.
func (t *TreeView) SetTree(input []TreeNode, expanded []string) error {
	if !t.registered() {
		return fmt.Errorf("tree is no longer registered")
	}
	nodes, children, err := treeNodes(input)
	if err != nil {
		return err
	}
	t.nodes, t.children = nodes, children
	t.expanded = map[string]bool{}
	for _, id := range expanded {
		if t.branch(id) {
			t.expanded[id] = true
		}
	}
	if node, exists := nodes[t.selected]; !exists || node.Disabled {
		t.selected = ""
	}
	t.refresh()
	t.layout()
	return nil
}

// SetMarked draws these rows as selected too, for a selection of several. The tree
// does not choose them: Selected remains the one the keyboard moves from.
func (t *TreeView) SetMarked(ids []string) {
	t.marked = make(map[string]bool, len(ids))
	for _, id := range ids {
		t.marked[id] = true
	}
}

// SetDrop shows where a drag would land. The zero value shows nothing.
func (t *TreeView) SetDrop(drop TreeDrop) { t.drop = drop }

// RowAt finds the row under a point in the UI's coordinates.
func (t *TreeView) RowAt(x, y float64) (string, bool) {
	if !t.registered() {
		return "", false
	}
	x, y = t.ui.inputPoint(t.root, x, y)
	view := t.ui.scrollViewport(t.root)
	if !view.Contains(x, y) {
		return "", false
	}
	index := int((y - view.Y + t.root.ScrollY) / t.rowHeight())
	if index < 0 || index >= len(t.rows) {
		return "", false
	}
	return t.rows[index].id, true
}

// RowBounds is where a row is, in the UI's coordinates, whether or not it is scrolled
// into view. It is false for a row inside a closed branch.
func (t *TreeView) RowBounds(id string) (Rect, bool) {
	index, ok := t.positions[id]
	if !ok || !t.registered() {
		return Rect{}, false
	}
	view := t.ui.scrollViewport(t.root)
	b := Rect{X: view.X, Y: view.Y + float64(index)*t.rowHeight() - t.root.ScrollY, W: view.W, H: t.rowHeight()}
	return transformedBounds(b, t.ui.widgetMatrix(t.root, nil)), true
}

// Select reveals a node and selects it without invoking OnSelect. Empty clears
// selection. Ancestors open silently; OnExpand only reports user actions.
func (t *TreeView) Select(id string) error {
	if !t.registered() {
		return fmt.Errorf("tree is no longer registered")
	}
	if node, ok := t.nodes[id]; id != "" && (!ok || node.Disabled) {
		return fmt.Errorf("unselectable tree node %q", id)
	}
	t.selected = id
	if id != "" {
		t.focused = id
		t.expandAncestors(id)
	}
	t.refresh()
	t.reveal()
	return nil
}

// SetExpanded changes a branch without invoking OnExpand. Collapsing preserves
// selection while moving hidden keyboard focus to the closest visible ancestor.
func (t *TreeView) SetExpanded(id string, expanded bool) error {
	if !t.registered() {
		return fmt.Errorf("tree is no longer registered")
	}
	if !t.branch(id) {
		return fmt.Errorf("unknown tree branch %q", id)
	}
	if expanded {
		t.expanded[id] = true
	} else {
		delete(t.expanded, id)
	}
	t.refresh()
	t.layout()
	t.reveal()
	return nil
}

func (t *TreeView) branch(id string) bool {
	node, ok := t.nodes[id]
	return ok && (node.Branch || len(t.children[id]) > 0)
}

func (t *TreeView) expandAncestors(id string) {
	for parent := t.nodes[id].Parent; parent != ""; parent = t.nodes[parent].Parent {
		t.expanded[parent] = true
	}
}

func (t *TreeView) refresh() {
	t.revision++
	t.rows = t.rows[:0]
	pending := make([]treeRow, 0, len(t.children[""]))
	for _, id := range slices.Backward(t.children[""]) {
		pending = append(pending, treeRow{id: id})
	}
	for len(pending) > 0 {
		row := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		t.rows = append(t.rows, row)
		if t.expanded[row.id] {
			for _, id := range slices.Backward(t.children[row.id]) {
				pending = append(pending, treeRow{id, row.depth + 1})
			}
		}
	}
	t.positions = make(map[string]int, len(t.rows))
	for i, row := range t.rows {
		t.positions[row.id] = i
	}
	t.content.Bounds.H = float64(len(t.rows)) * t.rowHeight()
	t.root.ContentHeight = t.content.Bounds.H
	t.restoreFocus()
}

func (t *TreeView) restoreFocus() {
	id := t.focused
	if id == "" {
		id = t.selected
	}
	for id != "" {
		if _, visible := t.positions[id]; visible && !t.nodes[id].Disabled {
			t.focused = id
			return
		}
		id = t.nodes[id].Parent
	}
	t.focused = ""
	for _, row := range t.rows {
		if !t.nodes[row.id].Disabled {
			t.focused = row.id
			return
		}
	}
}

func (t *TreeView) layout() {
	scale := t.rowScale()
	if t.layoutScale != 0 && t.layoutScale != scale {
		t.root.ScrollY *= scale / t.layoutScale
	}
	t.layoutScale = scale
	t.content.Bounds.H = float64(len(t.rows)) * t.rowHeight()
	t.root.ContentHeight = t.content.Bounds.H

	t.content.Bounds.W = max(0, t.ui.scrollViewport(t.root).W-10)
	// Clamp after collapse/removal so a shorter tree cannot leave a blank viewport.
	if t.registered() {
		t.ui.clampScroll(t.root)
	}
}

func (t *TreeView) reveal() {
	index, ok := t.positions[t.focused]
	if !ok || !t.registered() {
		return
	}
	top, height := float64(index)*t.rowHeight(), t.ui.scrollViewport(t.root).H
	offset := t.root.ScrollY
	if top < offset {
		offset = top
	}
	if top+t.rowHeight() > offset+height {
		offset = top + t.rowHeight() - height
	}
	_ = t.ui.ScrollTo(t.root.ID, 0, offset)
}

func (t *TreeView) rowScale() float64 {
	if t.fixedRowHeight {
		return 1
	}
	return t.ui.TextScale()
}
func (t *TreeView) rowHeight() float64 { return t.baseRowHeight * t.rowScale() }
