package constructor

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/wailsapp/wails/v3/internal/fluidui/viewdoc"
)

// componentClipboard is what Copy and Cut took. It is the editor's and not a
// document's, so that it is still here in the next view opened.
type componentClipboard struct {
	nodes []json.RawMessage
	// near are the components a paste goes after and not into, in the document at
	// place: the ones copied and the copies pasted since. Copy then Paste of a Row
	// leaves two Rows side by side, however many times Paste is pressed.
	near  []string
	place string
}

// clipPlace names the document on the canvas, whose IDs are its own.
func (e *Editor) clipPlace() string { return string(e.stage) + "\x00" + e.Path }

// componentKeys reports that Copy, Cut, Paste and the arrows are about components:
// the design is showing and the focus is on it or on Layers. A text field keeps
// them for its text.
func (e *Editor) componentKeys() bool {
	if e.start != nil || e.Preview || !e.onCanvas() {
		return false
	}
	focus := e.UI.Focused()
	if _, there := e.UI.Lookup(focus); !there {
		focus = "" // what had it has gone, which is no focus to the keys either
	}
	return focus == "" || strings.HasPrefix(focus, "design-hit:") || focus == layersTree
}

// canCopy reports a selection that Copy takes: anything but a window itself.
func (e *Editor) canCopy() bool {
	ids := e.Document.SelectedIDs()
	return len(ids) > 0 && !slices.ContainsFunc(ids, func(id string) bool {
		n, parent := e.Document.activeNode(id)
		return n == nil || parent == nil
	})
}

// canCut reports a selection that can also be taken out.
func (e *Editor) canCut() bool {
	return e.canCopy() && !slices.ContainsFunc(e.Document.SelectedIDs(), func(id string) bool {
		return e.Document.IsLocked(id) || hasLockedNode(e.Document.Node(id))
	})
}

func (e *Editor) canPaste() bool { return len(e.clip.nodes) > 0 }

func (e *Editor) copyComponents() {
	clip, err := e.Document.Clip(e.Document.SelectedIDs())
	if err != nil {
		e.Status = err.Error()
		return
	}
	e.clip = componentClipboard{nodes: clip, near: e.Document.SelectedIDs(), place: e.clipPlace()}
	e.clipped("Copied")
}

func (e *Editor) cutComponents() {
	clip, err := e.Document.Cut(e.Document.SelectedIDs())
	if err != nil {
		e.Status = err.Error()
		return
	}
	e.clip = componentClipboard{nodes: clip}
	e.revealed = ""
	e.inspectorDirty = true
	e.clipped("Cut")
}

// clipped says what was taken, and offers it to other applications as its JSON.
func (e *Editor) clipped(verb string) {
	e.Status = fmt.Sprintf("%s %s", verb, e.clipLabel())
	if e.UI.Clipboard == nil {
		return
	}
	var text []byte
	var err error
	if len(e.clip.nodes) == 1 {
		text, err = json.MarshalIndent(e.clip.nodes[0], "", "  ")
	} else {
		text, err = json.MarshalIndent(e.clip.nodes, "", "  ")
	}
	if err == nil {
		err = e.UI.Clipboard.WriteText(string(text))
	}
	if err != nil {
		e.Status += " · not on the system clipboard: " + err.Error()
	}
}

func (e *Editor) clipLabel() string {
	if len(e.clip.nodes) != 1 {
		return fmt.Sprintf("%d components", len(e.clip.nodes))
	}
	var n viewdoc.Node
	if json.Unmarshal(e.clip.nodes[0], &n) != nil {
		return "1 component"
	}
	if n.Name != "" {
		return n.Name
	}
	return n.Type
}

// pasteComponents puts the clipboard by the selection: into a selected container that
// can hold it, and after anything else. Cut then Paste so lands back in the layout it
// was cut from, which Cut leaves selected. With nothing selected it goes at the end
// of the window.
func (e *Editor) pasteComponents() {
	if !e.canPaste() {
		e.Status = "Nothing to paste"
		return
	}
	target := e.pasteTarget()
	added, err := e.Document.Paste(e.clip.nodes, target.ID, e.pasteInside(target))
	if err != nil {
		e.Status = err.Error()
		return
	}
	if e.clip.place != e.clipPlace() {
		e.clip.near, e.clip.place = nil, e.clipPlace()
	}
	e.clip.near = append(e.clip.near, added...)
	e.revealNode(added[len(added)-1])
	e.inspectorDirty = true
	e.Status = "Pasted " + e.clipLabel()
	// The wires come as written, and what was wired in another view may not fit here.
	if broken := e.brokenWires(added); broken > 0 {
		e.Status += fmt.Sprintf(" · %d of its bindings and events have a problem here: see Logic", broken)
	}
}

// pasteTarget is the selected component that comes last in the window, leaving out
// what is inside another selected one, or the window's root with none.
func (e *Editor) pasteTarget() *viewdoc.Node {
	if nodes, err := e.Document.clipNodes(e.Document.SelectedIDs()); err == nil {
		return nodes[len(nodes)-1]
	}
	return e.Document.CurrentWindow().Root
}

func (e *Editor) pasteInside(target *viewdoc.Node) bool {
	if e.clip.place == e.clipPlace() && slices.Contains(e.clip.near, target.ID) {
		return false
	}
	for _, data := range e.clip.nodes {
		var n viewdoc.Node
		if json.Unmarshal(data, &n) != nil || e.Document.accepts(target, n.Type) != nil {
			return false
		}
	}
	return true
}

// brokenWires counts the problems with the bindings and events of pasted components,
// which Logic and the wires then mark.
func (e *Editor) brokenWires(ids []string) int {
	if e.manifest == nil {
		return 0
	}
	broken, views := 0, e.viewNames()
	for _, id := range ids {
		n := e.Document.Node(id)
		if n == nil {
			continue
		}
		n.Walk(func(n *viewdoc.Node) bool {
			broken += len(bindingIssues(n, e.manifest, views, e.rowList(n.ID) != nil || n.Type == "list"))
			return true
		})
	}
	return broken
}
