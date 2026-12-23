package macos

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"testing"
)

func TestNativeOutlineKeyboardFocusPreservesRowSelectionSemantics(t *testing.T) {
	parent := fluidui.AccessibilityNode{ID: 1, Role: fluidui.AccessibilityTree, Actions: fluidui.AccessibilityFocus}
	row := fluidui.AccessibilityNode{ID: 2, Parent: 1, Role: fluidui.AccessibilityTreeItem, Focused: true, Selected: fluidui.AccessibilityTrue, Actions: fluidui.AccessibilityFocus | fluidui.AccessibilitySelect}
	if got := nativeKeyboardFocus(row, parent); got != parent.ID {
		t.Fatalf("outline keyboard focus=%d, want container%d", got, parent.ID)
	}
	if nativeFocusWritable(row, parent) || !nativeFocusWritable(parent, fluidui.AccessibilityNode{}) {
		t.Fatal("outline focus writability disagrees with keyboard focus ownership")
	}
	for _, tc := range []struct {
		name string
		edit func(*fluidui.AccessibilityNode, *fluidui.AccessibilityNode)
		want fluidui.AccessibilityID
	}{
		{"ordinary button", func(n, _ *fluidui.AccessibilityNode) { n.Role = fluidui.AccessibilityButton }, 2},
		{"list row", func(n, p *fluidui.AccessibilityNode) {
			n.Role = fluidui.AccessibilityListItem
			p.Role = fluidui.AccessibilityList
		}, 2},
		{"disabled row", func(n, _ *fluidui.AccessibilityNode) { n.Disabled = true }, 0},
		{"unfocused row", func(n, _ *fluidui.AccessibilityNode) { n.Focused = false }, 0},
		{"nonfocusable row", func(n, _ *fluidui.AccessibilityNode) { n.Actions = fluidui.AccessibilitySelect }, 0},
		{"nonfocusable parent", func(_, p *fluidui.AccessibilityNode) { p.Actions = 0 }, 2},
		{"disabled parent", func(_, p *fluidui.AccessibilityNode) { p.Disabled = true }, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			n, p := row, parent
			tc.edit(&n, &p)
			if got := nativeKeyboardFocus(n, p); got != tc.want {
				t.Fatalf("native keyboard focus=%d, want%d", got, tc.want)
			}
		})
	}
}
