package constructor

import (
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// liveReorder is a control being dragged within its layout, whose neighbours move out of
// its way as it goes. The document is not touched until it is dropped.
type liveReorder struct {
	*fluidui.Reorder
	id     string // the control
	parent string // its layout
}

// followReorder keeps the canvas's arrangement up with a drag: starting a reorder when a
// control is first dragged within its layout, and putting the layout back when the
// pointer leaves it.
func (e *Editor) followReorder(targetID string, d fluidui.DragEvent) {
	id, parent := e.reorderable(d)
	if parent == nil {
		e.restoreReorder()
		return
	}
	bounds, ok := e.UI.Bounds(viewdoc.WidgetID(parent.ID))
	if !ok || !bounds.Contains(d.X, d.Y) {
		e.restoreReorder()
		return
	}
	if e.reorder == nil && !e.beginReorder(id, parent) {
		return
	}
	// Deeper in, the pointer is choosing a place inside a neighbour, and a drop beside
	// another control makes a new Row: neither is a change of order.
	inLayout := targetID == parent.ID
	if target := e.Document.Parent(targetID); target != nil && target.ID == parent.ID {
		inLayout = true
	}
	if inLayout && e.drop.beside == "" {
		e.reorder.Over(d.X, d.Y)
	}
	if e.drop.parent == parent.ID && e.drop.beside == "" {
		e.drop.live = true
	}
}

// reorderable finds the control a drag could reorder and the layout it is in. Several
// selected controls keep the drop line, as do drags in Layers, which is its own list.
func (e *Editor) reorderable(d fluidui.DragEvent) (string, *viewdoc.Node) {
	if d.DataType != nodeDrag || e.Preview || strings.HasPrefix(d.Target, "layer:") {
		return "", nil
	}
	ids := draggedNodeIDs(d.Data)
	if len(ids) != 1 {
		return "", nil
	}
	parent := e.Document.Parent(ids[0])
	if parent == nil || e.Document.IsLocked(parent.ID) || e.Document.IsLocked(ids[0]) {
		return "", nil
	}
	return ids[0], parent
}

func (e *Editor) beginReorder(id string, parent *viewdoc.Node) bool {
	dragged := e.Document.Node(id)
	var items []string
	nodes := map[string]*viewdoc.Node{}
	for _, child := range parent.Children {
		widget := viewdoc.WidgetID(child.ID)
		// Only children on show can make way: a Tabs' hidden pages keep the drop line.
		if b, ok := e.UI.Bounds(widget); !ok || b.W <= 0 || b.H <= 0 {
			return false
		}
		items = append(items, widget)
		nodes[widget] = child
	}
	reorder, err := e.UI.BeginReorder(viewdoc.WidgetID(id), items, fluidui.ReorderOptions{
		PassThrough: func(widget string) bool {
			return nodes[widget] != nil && canHold(nodes[widget], dragged.Type)
		},
	})
	if err != nil {
		e.Status = err.Error()
		return false
	}
	e.reorder = &liveReorder{Reorder: reorder, id: id, parent: parent.ID}
	return true
}

func (e *Editor) restoreReorder() {
	if e.reorder != nil {
		e.reorder.Restore()
	}
}

func (e *Editor) endReorder() {
	if e.reorder != nil {
		e.reorder.End()
		e.reorder = nil
	}
}

// reordered reports a reorder that has changed something.
func (e *Editor) reordered() bool { return e.reorder != nil && e.reorder.Moved() }

// liveDrop is the drop that a reorder has shown: wherever in the layout the pointer is,
// what is showing is what happens. Document.Move counts from before it takes the
// control out.
func (e *Editor) liveDrop() dropIntent {
	index := e.reorder.Index()
	if parent := e.Document.Node(e.reorder.parent); parent != nil && index > childIndex(parent, e.reorder.id) {
		index++
	}
	return dropIntent{parent: e.reorder.parent, index: index, valid: true, live: true}
}
