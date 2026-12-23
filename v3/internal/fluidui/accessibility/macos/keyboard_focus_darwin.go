//go:build darwin && !ios

package macos

import (
	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func nativeFocusAllowed(self objc.ID) bool {
	e := lookupElement(self)
	if e == nil || e.owner.closed.Load() {
		return false
	}
	state := e.state.Load()
	return state != nil && state.focusable
}

// Resolve focus after the complete native hierarchy has been installed.
func (n *nativeAdapter) updateKeyboardFocus(id fluidui.AccessibilityID) (previous, current fluidui.AccessibilityID) {
	var node, parent fluidui.AccessibilityNode
	if e := n.elements[id]; e != nil {
		node = e.node
		if p := n.elements[node.Parent]; p != nil {
			parent = p.node
		}
	}
	current = nativeKeyboardFocus(node, parent)
	previous = fluidui.AccessibilityID(n.owner.keyboardFocus.Swap(uint64(current)))
	return
}
