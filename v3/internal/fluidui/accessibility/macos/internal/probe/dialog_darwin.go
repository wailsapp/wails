//go:build darwin && !ios

package main

import (
	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/internal/fluidui/accessibility/macos"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func checkEmbeddedDialog(window objc.ID) {
	view := objc.Send[objc.ID](window, sel("contentView"))
	adapter, err := macos.New(uintptr(view))
	must(err)
	defer adapter.Close()
	nodes := []fluidui.AccessibilityNode{
		{ID: 900, Role: fluidui.AccessibilityDialog, Name: "Confirm settings", Modal: true},
		{ID: 901, Parent: 900, Role: fluidui.AccessibilityButton, Name: "Confirm"},
	}
	must(adapter.Publish(nodes))
	dialog := child(view, 0)
	check(text(dialog, "accessibilityRole") == "AXGroup", "embedded dialog must remain a semantic group")
	check(text(dialog, "accessibilitySubrole") == "AXApplicationDialog", "embedded dialog subrole missing")
	check(objc.Send[bool](dialog, sel("isAccessibilityModal")), "dialog modal state missing")
	must(adapter.Publish(nodes))
	check(child(view, 0) == dialog, "unchanged dialog lost native identity")
	nodes[0].Role, nodes[0].Modal = fluidui.AccessibilityGroup, false
	must(adapter.Publish(nodes))
	check(text(dialog, "accessibilitySubrole") == "", "ordinary group retained stale dialog subrole")
	check(!objc.Send[bool](dialog, sel("isAccessibilityModal")), "ordinary group retained stale modal state")
}
