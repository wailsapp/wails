package macos

import "github.com/wailsapp/wails/v3/pkg/fluidui"

func nativeKeyboardFocus(node, parent fluidui.AccessibilityNode) fluidui.AccessibilityID {
	if !node.Focused || node.Disabled || node.Actions&fluidui.AccessibilityFocus == 0 {
		return 0
	}
	return nativeFocusOwner(node, parent)
}

func nativeFocusOwner(node, parent fluidui.AccessibilityNode) fluidui.AccessibilityID {
	// AppKit outlines keep keyboard focus on the control while rows change
	// selection. Giving each row keyboard focus can make VoiceOver reselect its
	// previous cursor row after the application handles an arrow key.
	if node.Role == fluidui.AccessibilityTreeItem && parent.Role == fluidui.AccessibilityTree && !parent.Disabled && parent.Actions&fluidui.AccessibilityFocus != 0 {
		return parent.ID
	}
	return node.ID
}

func nativeFocusWritable(node, parent fluidui.AccessibilityNode) bool {
	return !node.Disabled && node.Actions&fluidui.AccessibilityFocus != 0 && nativeFocusOwner(node, parent) == node.ID
}
