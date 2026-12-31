package constructor

import (
	"slices"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Keyboard on the canvas. The selection moves through the design as a click would move
// it: the control comes into view, Layers shows it and the Inspector follows. The keys
// wails already gives the canvas stay as they are: a bare arrow, or Alt with Up or Down,
// moves the control earlier or later, and Delete, Cmd+D and the clipboard act on it.
// These are added to them:
//
//   - Enter selects the selected container's first control, Shift+Enter or Escape the
//     container around it. Escape at the window itself lets go of the canvas, so Tab
//     goes on through the editor.
//   - Tab and Shift+Tab move through the canvas in the order they always have, and
//     the control they reach is selected, so what has focus is what the keys change.
//   - Cmd+A (Ctrl+A elsewhere), and the Edit menu's Select All, select the selected
//     control and everything beside it, or everything in the window when the window
//     itself is selected, while the canvas or Layers has focus.
//   - F2 edits the selected control's text where it is, as a double click does.

// canvasTabKey is Tab arriving on the canvas: focus moves as Tab moves it, and the
// control it reaches is selected.
func (e *Editor) canvasTabKey(key fluidui.Key, mods fluidui.Modifiers) bool {
	if key != fluidui.KeyTab || mods.Alt || mods.Meta || mods.Control || !e.onCanvas() || e.Preview {
		return false
	}
	stops := e.UI.TabStops()
	if len(stops) == 0 {
		return false
	}
	step := 1
	if mods.Shift {
		step = -1
	}
	at := slices.Index(stops, e.UI.Focused())
	if at < 0 && step < 0 {
		at = 0
	}
	next := stops[(at+step+len(stops))%len(stops)]
	id, ok := hitNode(next)
	if !ok || e.Document.Node(id) == nil || !e.UI.NavigateFocus(next) {
		return false
	}
	e.selectNode(id)
	return true
}

// hitNode is the control a canvas hit stands for.
func hitNode(hit string) (string, bool) {
	id, ok := strings.CutPrefix(hit, "design-hit:")
	return strings.TrimSuffix(id, tabHeaderSuffix), ok && id != ""
}

// canvasNavigationKey is what the canvas's own keys do to the selection. focus is what
// has the keyboard: a hit on the canvas, Layers, or nothing.
func (e *Editor) canvasNavigationKey(key fluidui.Key, mods fluidui.Modifiers, focus string) bool {
	if mods.Alt {
		return false
	}
	primary := mods.Meta || mods.Control
	if primary {
		return key == fluidui.KeyA && !mods.Shift && e.canvasHasKeyboard() && e.selectSiblings()
	}
	if focus == layersTree {
		return false // the tree has its own Enter, Escape and arrows
	}
	switch key {
	case fluidui.KeyEnter:
		if mods.Shift {
			return e.selectAround()
		}
		return e.selectInside()
	case fluidui.KeyEscape:
		if mods.Shift {
			return false
		}
		if e.selectAround() {
			return true
		}
		if strings.HasPrefix(focus, "design-hit:") {
			e.UI.Blur()
			e.Status = "Left the canvas · Tab goes on through the editor"
			return true
		}
	case fluidui.KeyF2:
		return !mods.Shift && e.editInPlace()
	}
	return false
}

// navigationStart is the control the keys move from: the primary selection, or the
// window itself when nothing in it is selected.
func (e *Editor) navigationStart() *viewdoc.Node {
	window := e.Document.CurrentWindow()
	if window == nil || window.Root == nil {
		return nil
	}
	if ids := e.Document.SelectedIDs(); len(ids) > 0 {
		primary := e.Document.Selected
		if !slices.Contains(ids, primary) {
			primary = ids[0]
		}
		if n := e.Document.Node(primary); n != nil {
			return n
		}
	}
	return window.Root
}

// selectInside selects the first control in the selected container.
func (e *Editor) selectInside() bool {
	n := e.navigationStart()
	if n == nil || len(n.Children) == 0 {
		return false
	}
	e.navigateTo(n.Children[0].ID)
	return true
}

// selectAround selects the container the selection is in.
func (e *Editor) selectAround() bool {
	n := e.navigationStart()
	if n == nil {
		return false
	}
	parent := e.Document.Parent(n.ID)
	if parent == nil {
		return false
	}
	e.navigateTo(parent.ID)
	return true
}

// navigateTo selects one control as a click does, and the keyboard goes with it.
func (e *Editor) navigateTo(id string) {
	e.selectNode(id)
	e.followFocus(id)
}

// followFocus moves keyboard focus to a control's hit, when the canvas has the keyboard
// and the control is drawn there.
func (e *Editor) followFocus(id string) {
	focus := e.UI.Focused()
	if focus != "" && !strings.HasPrefix(focus, "design-hit:") {
		return
	}
	if target := "design-hit:" + id; focus != target {
		e.UI.NavigateFocus(target)
	}
}

// canvasHasKeyboard reports that a control on the canvas, or Layers, has focus: what the
// Edit menu's Select All is about there. With nothing focused it has nothing to edit.
func (e *Editor) canvasHasKeyboard() bool {
	focus := e.UI.Focused()
	return e.componentKeys() && (strings.HasPrefix(focus, "design-hit:") || focus == layersTree)
}

// canSelectSiblings reports that Select All has something to take on the canvas.
func (e *Editor) canSelectSiblings() bool {
	if !e.canvasHasKeyboard() {
		return false
	}
	n := e.navigationStart()
	if n == nil {
		return false
	}
	if parent := e.Document.Parent(n.ID); parent != nil {
		return len(parent.Children) > 0
	}
	return len(n.Children) > 0
}

// selectSiblings selects the primary selection and everything beside it, or everything
// in the window when the window itself is selected.
func (e *Editor) selectSiblings() bool {
	n := e.navigationStart()
	if n == nil {
		return false
	}
	group, primary := n.Children, ""
	if parent := e.Document.Parent(n.ID); parent != nil {
		group, primary = parent.Children, n.ID
	}
	if len(group) == 0 {
		return false
	}
	if primary == "" {
		primary = group[0].ID
	}
	ids := make([]string, 0, len(group))
	for _, child := range group {
		ids = append(ids, child.ID)
	}
	e.leaveProjectTab()
	e.Document.Selected, e.Document.Selection = primary, ids
	e.revealNode(primary)
	e.inspectorDirty = true
	e.Status = selectionCountStatus(len(ids))
	return true
}

func selectionCountStatus(n int) string {
	if n == 1 {
		return "1 control selected"
	}
	return strconv.Itoa(n) + " controls selected"
}

// editInPlace is F2: the selected control's text opens for typing on the canvas, as a
// double click opens it. The field appears on the next tick, as input cannot change the
// tree.
func (e *Editor) editInPlace() bool {
	ids := e.Document.SelectedIDs()
	if len(ids) != 1 || e.inline != nil {
		return false
	}
	node := e.Document.Node(ids[0])
	if node == nil {
		return false
	}
	if _, ok := contentSpec(e.offeredProps(node.Type)); !ok {
		e.Status = "This control has no text to edit on the canvas · its properties are in the Inspector"
		return true
	}
	if e.Document.IsLocked(node.ID) {
		e.Status = "This control is locked"
		return true
	}
	e.inlineWanted = "design-hit:" + node.ID
	return true
}
