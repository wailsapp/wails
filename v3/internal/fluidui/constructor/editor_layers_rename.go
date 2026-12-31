package constructor

import (
	"cmp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A layer is renamed where it is: F2 on a row, or a second press on one, puts a field
// over the row with the name in it, selected. Enter or leaving the field keeps what was
// typed, as one Undo step, and Escape puts the name back. An empty name takes the name
// away, so the row goes by its component's type again.

const layerRenameField = "layers:rename"

// layerRename is a row being renamed, and the press a second one may pair with.
type layerRename struct {
	id       string // the row being renamed
	wanted   bool   // the field is to be put over it at the next build
	done     bool   // the field is to be taken away at the next build
	refocus  bool   // and the keyboard given back to the tree
	press    string // the row last pressed, and when
	pressAt  time.Time
	pressNow func() time.Time // the clock, which a test can set
}

func (r *layerRename) now() time.Time {
	if r.pressNow != nil {
		return r.pressNow()
	}
	return time.Now()
}

// layerRenameKey is a key the tree leaves: F2 renames the row with the keyboard on it.
func (e *Editor) layerRenameKey(key fluidui.Key, mods fluidui.Modifiers) bool {
	if key != fluidui.KeyF2 || mods != (fluidui.Modifiers{}) || e.layers.tree == nil {
		return false
	}
	id := cmp.Or(e.layers.tree.State().Focused, e.Document.Selected)
	if e.Document.Node(id) == nil {
		return false
	}
	e.startLayerRename(id)
	return true
}

// layerSecondPress reports whether this press on a row is the second of a pair, which
// renames it.
func (e *Editor) layerSecondPress(id string, mods fluidui.Modifiers) bool {
	r := &e.layers.rename
	now := r.now()
	second := mods == (fluidui.Modifiers{}) && r.press == id && now.Sub(r.pressAt) <= doublePressWindow
	r.press, r.pressAt = id, now
	if second {
		r.press = ""
		e.startLayerRename(id)
	}
	return second
}

func (e *Editor) startLayerRename(id string) {
	n := e.Document.Node(id)
	if n == nil || e.Preview {
		return
	}
	if e.Document.IsLocked(id) {
		e.Status = "Unlock " + cmp.Or(n.Name, n.Type) + " to rename it"
		return
	}
	if e.Document.Selected != id {
		e.selectNode(id)
	}
	r := &e.layers.rename
	r.id, r.wanted, r.done = id, true, false
	e.libraryDirty = true
}

// syncLayerRename puts the field over the row being renamed, or takes it away, as the
// Layers tab is built. Input callbacks cannot change the tree, so they ask for this.
func (e *Editor) syncLayerRename() {
	r := &e.layers.rename
	if r.done {
		r.done = false
		if _, ok := e.UI.Lookup(layerRenameField); ok {
			e.reportBuild(e.UI.Remove(layerRenameField))
		}
		if r.refocus {
			r.refocus = false
			e.UI.RestoreFocus(layersTree)
		}
	}
	if !r.wanted {
		e.placeLayerRename()
		return
	}
	r.wanted = false
	n := e.Document.Node(r.id)
	if _, ok := e.layerBounds(r.id); n == nil || !ok {
		r.id = "" // the row went, or a search hid it
		return
	}
	if _, ok := e.UI.Lookup(layerRenameField); ok {
		e.reportBuild(e.UI.Remove(layerRenameField))
	}
	id, original := n.ID, n.Name
	w := &fluidui.Widget{ID: layerRenameField, Parent: layersMenu, Kind: fluidui.InputKind, Text: original, Placeholder: n.Type, Size: 12,
		Tooltip: "Enter to keep, Escape to cancel", PaintFrame: e.paintInlineFrame, Accessibility: &fluidui.AccessibilityOptions{Label: ptr("Rename " + cmp.Or(n.Name, n.Type))}}
	w.OnEvent = func(ev fluidui.Event) {
		switch ev.Type {
		case fluidui.Commit:
			e.finishLayerRename(id, original, true, true)
		case fluidui.Blur:
			e.finishLayerRename(id, original, true, false)
		}
	}
	w.OnKey = func(key fluidui.Key, _ fluidui.Modifiers) bool {
		if key != fluidui.KeyEscape {
			return false
		}
		e.finishLayerRename(id, original, false, true)
		return true
	}
	e.placeLayerRenameWidget(w)
	if err := e.UI.Add(w); err != nil {
		e.report(err)
		r.id = ""
		return
	}
	e.UI.RestoreFocus(layerRenameField)
	e.reportBuild(e.UI.SetSelection(layerRenameField, 0, utf8.RuneCountInString(original)))
}

// placeLayerRename keeps the field over its row as the panel changes size.
func (e *Editor) placeLayerRename() {
	if w, ok := e.UI.Lookup(layerRenameField); ok && e.layers.rename.id != "" {
		e.placeLayerRenameWidget(w)
	}
}

func (e *Editor) placeLayerRenameWidget(w *fluidui.Widget) {
	row, ok := e.layerBounds(e.layers.rename.id)
	region, found := e.UI.Bounds(layersMenu)
	if !ok || !found {
		return
	}
	// The region places what is in it by bounds, as it does the tree.
	w.Bounds = fluidui.Rect{X: row.X - region.X, Y: row.Y - region.Y, W: row.W, H: row.H}
}

// finishLayerRename ends the rename now, and leaves taking the field away to the build.
// commit keeps what was typed; refocus gives the keyboard back to the tree, which a
// press elsewhere has already taken.
func (e *Editor) finishLayerRename(id, original string, commit, refocus bool) {
	r := &e.layers.rename
	if r.id != id {
		return
	}
	r.id, r.done, r.refocus = "", true, refocus
	e.libraryDirty = true
	w, ok := e.UI.Lookup(layerRenameField)
	if !ok {
		return
	}
	w.Hidden = true
	name := strings.TrimSpace(w.Text)
	n := e.Document.Node(id)
	if !commit || n == nil || name == original {
		return
	}
	label := "Rename " + cmp.Or(n.Name, n.Type)
	if name != "" {
		label += " to " + name
	}
	err := e.Document.Update(id, label, func(node *viewdoc.Node) { node.Name = name })
	e.report(err)
	if err == nil {
		e.inspectorDirty, e.sceneDirty = true, true
	}
}

func ptr[T any](v T) *T { return &v }
