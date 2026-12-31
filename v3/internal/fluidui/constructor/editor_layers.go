package constructor

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/internal/fluidui/workspaces"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

const (
	layersMenu = "layers:menu"
	layersTree = "layers:tree"
	layersTop  = 90. // below the Library's tabs and search
	layerRow   = 28.
)

// layersState is the Layers panel: the toolkit's tree, the menu region around it, and
// what the rows do not hold themselves.
type layersState struct {
	tree      *fluidui.TreeView
	payload   *nodeDragPayload
	collapsed map[string]bool // by layerKey, kept between sessions by the stage record
	pressed   string          // the row a pointer went down on
	menu      string          // the row the context menu was opened for
	shown     string          // the selection last given to the tree
	rename    layerRename     // a row being renamed (editor_layers_rename.go)
}

// layerTooltipPlace keeps a row's tooltip off the rows around it. Above a row it covers
// the row above, and the tooltip's own hover then holds it there while the pointer moves
// on, so it reads as belonging to the wrong row.
var layerTooltipPlace = &fluidui.TooltipOptions{Side: fluidui.HoverRight, DisableHoverableContent: true}

func (e *Editor) mountLayers(parent string) error {
	if e.layers.tree != nil {
		return nil
	}
	if e.layers.collapsed == nil {
		e.layers.collapsed = map[string]bool{}
	}
	region := &fluidui.Widget{ID: layersMenu, Parent: parent, Kind: fluidui.ContextMenuKind, Hidden: true, Bounds: fluidui.Rect{Y: layersTop, W: 4, H: 4}, OptionsAt: e.layerMenuOptions}
	if err := e.add(region); err != nil {
		return err
	}
	tree, err := e.UI.AddTreeView(fluidui.TreeViewOptions{ID: layersTree, Parent: layersMenu, Bounds: fluidui.Rect{W: 4, H: 4}, RowHeight: layerRow, FixedRowHeight: true,
		Indent: 14, TextSize: 12, Guides: true, ManualPress: true, RowTooltip: e.layerTooltip,
		OnSelect: func(id string) {
			e.layers.shown = id // the tree already shows it
			e.selectNode(id)
		},
		OnExpand: func(change fluidui.TreeExpansion) {
			if change.Expanded {
				delete(e.layers.collapsed, e.layerKey(change.ID))
			} else {
				e.layers.collapsed[e.layerKey(change.ID)] = true
			}
			e.keepStages()
		},
	})
	if err != nil {
		return err
	}
	tree.Root().ScrollArea = workspaces.Firm()
	e.layers.tree = tree
	named(tree.Root(), "Layers") // a screen reader says what the tree is before its rows
	e.layers.payload = &nodeDragPayload{}
	root := tree.Root()
	root.Draggable, root.DragType, root.DragData = true, nodeDrag, e.layers.payload
	root.DropTypes, root.DropOnSelf = nodeDropTypes, true
	root.CanDrop = func(d fluidui.DragEvent) bool {
		id, over := e.layerDragTarget(d)
		return e.intent(id, over).valid
	}
	root.OnPointer = e.layerPointer
	root.OnKey = e.layerRenameKey
	root.DragPaint = e.paintLayerGhost
	root.TooltipOptions = layerTooltipPlace
	e.widgets[layersMenu] = region
	return nil
}

// layerKey names a row across views, whose IDs are their own.
func (e *Editor) layerKey(id string) string { return e.Path + "\x00" + id }

// layerPointer is a press or release on a row, with what the canvas does for one.
func (e *Editor) layerPointer(ev fluidui.PointerEvent) bool {
	state := &e.layers
	root := state.tree.Root()
	switch ev.Phase {
	case fluidui.PointerPress:
		b, _ := e.UI.Bounds(layersTree)
		id, ok := state.tree.RowAt(b.X+ev.X, b.Y+ev.Y)
		state.pressed = ""
		if !ok {
			return false
		}
		if e.layerSecondPress(id, ev.Modifiers) {
			return true
		}
		state.pressed = id
		e.selectNodeWithModifiers(id, ev.Modifiers)
		state.payload.ID, state.payload.IDs = id, e.selectionDragData(id)
		root.Draggable = e.Document.Parent(id) != nil
	case fluidui.PointerRelease:
		if id := state.pressed; id != "" {
			state.pressed = ""
			e.nodeClick(id, fluidui.Event{Type: fluidui.Click, ID: "layer:" + id})
		}
	}
	return false
}

// layerDragTarget is the row a drag is over, as the canvas's hits would report it.
// Below the last row is the page, as the empty part of the canvas is.
func (e *Editor) layerDragTarget(d fluidui.DragEvent) (string, fluidui.DragEvent) {
	id, ok := e.layers.tree.RowAt(d.X, d.Y)
	if !ok {
		id = e.Document.CurrentWindow().Root.ID
	}
	d.Target = "layer:" + id
	return id, d
}

// paintLayerGhost is what follows the pointer: the row, not the whole tree.
func (e *Editor) paintLayerGhost(r *fluidui.Renderer, b fluidui.Rect) {
	text := "Component"
	ids := e.layers.payload.IDs
	if len(ids) > 1 {
		text = fmt.Sprintf("%d components", len(ids))
	} else if n := e.Document.Node(e.layers.payload.ID); n != nil {
		text = cmp.Or(n.Name, n.Type)
	}
	r.Button(b, text, fluidui.Outline, fluidui.State{})
}

// layerEvent routes what the one tree widget hears to the row it is about.
func (e *Editor) layerEvent(ev fluidui.Event) {
	if d, ok := ev.Value.(fluidui.DragEvent); ok {
		id, over := e.layerDragTarget(d)
		ev.Value = over
		e.nodeEvent(id, ev)
		e.showLayerDrop()
		return
	}
	switch ev.Type {
	case fluidui.DragStart:
		e.pointerSelectionDragging = true
	case fluidui.DragLeave, fluidui.DragEnd:
		e.nodeDragEnd(ev)
		e.showLayerDrop()
	}
}

// showLayerDrop has the tree draw where the drag would land.
func (e *Editor) showLayerDrop() {
	drop := e.drop
	if !drop.valid {
		e.layers.tree.SetDrop(fluidui.TreeDrop{})
		return
	}
	mark := fluidui.TreeDrop{ID: drop.over, Position: fluidui.TreeDropInside}
	if !drop.inside {
		mark.Position = fluidui.TreeDropAfter
		if b, ok := e.layers.tree.RowBounds(drop.over); ok && drop.bounds.Y < b.Y+b.H/2 {
			mark.Position = fluidui.TreeDropBefore
		}
	}
	e.layers.tree.SetDrop(mark)
}

func (e *Editor) layerMenuOptions(x, y float64) []fluidui.SelectOption {
	id, ok := e.layers.tree.RowAt(x, y)
	if !ok {
		id = e.layers.tree.State().Focused
	}
	if e.Document.Node(id) == nil {
		id = e.Document.CurrentWindow().Root.ID
	}
	e.layers.menu = id
	e.nodeMenuOpen(id, fluidui.Event{Value: true})
	return e.contextOptions(id)
}

// layerNode is a row: the name first, so a short row loses what it shows before it
// loses which control this is.
func (e *Editor) layerNode(n *viewdoc.Node, parent string) fluidui.TreeNode {
	name := cmp.Or(n.Name, n.Type)
	node := fluidui.TreeNode{ID: n.ID, Parent: parent, Text: name, Muted: n.Hidden}
	if content := e.nodeContent(n); content != "" && content != name {
		node.Detail = content
	}
	if spec, ok := viewdoc.Component(n.Type); ok {
		node.Icon, _ = lucide.Lookup(spec.Icon)
	}
	if node.Icon == 0 {
		node.Icon = lucide.Box
	}
	if n.Hidden {
		node.Badges = append(node.Badges, lucide.EyeOff)
	}
	if n.Locked {
		node.Badges = append(node.Badges, lucide.Lock)
	}
	return node
}

// layerTooltip gives a row cut to fit a way to its whole text.
func (e *Editor) layerTooltip(id string) string {
	n := e.Document.Node(id)
	if n == nil {
		return ""
	}
	row := e.layerNode(n, "")
	if row.Detail != "" {
		return row.Text + " · " + row.Detail + " (" + n.Type + ")"
	}
	return row.Text + " (" + n.Type + ")"
}

// layerNodes is the tree. While searching it holds what matches and the way down to
// it, all open, so a match deep in the tree is found where it is.
func (e *Editor) layerNodes() ([]fluidui.TreeNode, []string) {
	searching := strings.TrimSpace(e.filter) != ""
	var nodes []fluidui.TreeNode
	var expanded []string
	var visit func(n *viewdoc.Node, parent string) bool
	visit = func(n *viewdoc.Node, parent string) bool {
		at := len(nodes)
		nodes = append(nodes, e.layerNode(n, parent))
		matched := e.matchesFilter(n.Name + " " + n.Type + " " + e.nodeContent(n))
		branch := false
		for _, child := range n.Children {
			branch = visit(child, n.ID) || branch
		}
		if !matched && !branch {
			nodes = nodes[:at]
			return false
		}
		if len(nodes) > at+1 && (searching || !e.layers.collapsed[e.layerKey(n.ID)]) {
			expanded = append(expanded, n.ID)
		}
		return true
	}
	visit(e.Document.CurrentWindow().Root, "")
	return nodes, expanded
}

// syncLayers gives the tree the document as it stands.
func (e *Editor) syncLayers() {
	tree := e.layers.tree
	nodes, expanded := e.layerNodes()
	e.reportBuild(tree.SetTree(nodes, expanded))
	e.layers.shown = "\x00"
	e.syncLayerSelection()
	e.syncLayerRename()
}

// syncLayerSelection follows the canvas, and brings the selection into view, opening
// what it is inside.
func (e *Editor) syncLayerSelection() {
	tree := e.layers.tree
	if tree == nil {
		return
	}
	ids := e.Document.SelectedIDs()
	key := strings.Join(ids, "\x00")
	if key == e.layers.shown {
		tree.SetMarked(ids)
		return
	}
	e.layers.shown = key
	tree.SetMarked(ids)
	if slices.Contains(ids, e.Document.Selected) {
		_ = tree.Select(e.Document.Selected) // one a search has hidden has no row to show
	}
}

// layerBounds is where a row is, for what must sit beside it or hit-test it.
func (e *Editor) layerBounds(id string) (fluidui.Rect, bool) {
	if e.layers.tree == nil {
		return fluidui.Rect{}, false
	}
	return e.layers.tree.RowBounds(id)
}

// layoutLayers fills the part of the Library panel under its tabs.
func (e *Editor) layoutLayers(width, height float64) {
	region := e.widgets[layersMenu]
	if region == nil {
		return
	}
	region.Hidden = e.libraryTab != "Layers"
	tall := max(4, height-(layersTop-40+e.libraryShift()))
	region.Bounds = fluidui.Rect{Y: layersTop - 40 + e.libraryShift(), W: width, H: tall}
	e.layers.tree.Root().Bounds = fluidui.Rect{X: 6, W: max(4, width-12), H: tall}
	e.placeLayerRename()
}
