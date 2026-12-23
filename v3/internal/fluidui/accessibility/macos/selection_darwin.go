//go:build darwin && !ios

package macos

import "github.com/wailsapp/wails/v3/pkg/fluidui"

func (n *nativeAdapter) postSelectedRows(changed map[fluidui.AccessibilityID]bool) {
	if len(changed) == 0 {
		return
	}
	for _, id := range n.order {
		if changed[id] {
			if e := n.elements[id]; e != nil && nativeRowContainer(e.node) {
				postNotification(e.object, nsString("AXSelectedRowsChanged"))
			}
		}
	}
}
