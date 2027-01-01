package macos

import "github.com/wailsapp/wails/v3/pkg/fluidui"

// Names are the public AppKit notification string values. Changes are collected
// before publication and delivered after the entire new tree is installed.
func notificationNames(before, after fluidui.AccessibilityNode) []string {
	var names []string
	if before.ID == 0 || before.Parent != after.Parent || before.Role != after.Role || nativeRole(before) != nativeRole(after) || nativeSubrole(before) != nativeSubrole(after) || before.Bounds != after.Bounds || before.VisibleBounds != after.VisibleBounds || before.Disabled != after.Disabled || before.Offscreen != after.Offscreen {
		names = append(names, "AXLayoutChanged")
	}
	if before.ID != 0 && nativeRowContainer(after) && nativeRowCount(before) != nativeRowCount(after) {
		names = append(names, "AXRowCountChanged")
	}
	if before.Name != after.Name || before.Description != after.Description {
		names = append(names, "AXTitleChanged")
	}
	if before.Expanded != after.Expanded || before.Busy != after.Busy || before.ValueText != after.ValueText || before.Checked != after.Checked || before.Pressed != after.Pressed || !sameRange(before.Range, after.Range) || (after.Role == fluidui.AccessibilityText && before.Name != after.Name) || (after.Role == fluidui.AccessibilityHeading && before.Level != after.Level) {
		names = append(names, "AXValueChanged")
	}
	if before.Text != nil && after.Text != nil {
		if before.Text.Value != after.Text.Value || !before.Text.SameFormatting(*after.Text) {
			names = append(names, "AXValueChanged")
		}
		if before.Text.Anchor != after.Text.Anchor || before.Text.Caret != after.Text.Caret {
			names = append(names, "AXSelectedTextChanged")
		}
	}
	if before.Selected != after.Selected && !nativeRow(after) {
		names = append(names, "AXSelectedChildrenChanged")
	}
	if after.Focused && !before.Focused {
		names = append(names, "AXFocusedUIElementChanged")
	}
	return names
}
func sameRange(a, b *fluidui.AccessibilityRange) bool {
	if a == nil || b == nil {
		return a == b
	}
	return *a == *b
}

func nativeRow(n fluidui.AccessibilityNode) bool {
	return n.Role == fluidui.AccessibilityRow || n.Role == fluidui.AccessibilityListItem || n.Role == fluidui.AccessibilityTreeItem
}

func nativeRowContainer(n fluidui.AccessibilityNode) bool {
	return n.Role == fluidui.AccessibilityList || n.Role == fluidui.AccessibilityTree || n.Role == fluidui.AccessibilityTable || n.Role == fluidui.AccessibilityGrid
}

func nativeRowCount(n fluidui.AccessibilityNode) int {
	if n.Role == fluidui.AccessibilityList {
		return max(n.RowCount, n.SetSize, 0)
	}
	return max(n.RowCount, 0)
}

// Native rows expose selection through their direct list/table/outline parent.
// A selected row moving between containers invalidates both selections.
func rowSelectionParents(before, after fluidui.AccessibilityNode) [2]fluidui.AccessibilityID {
	wasSelected := nativeRow(before) && before.Selected == fluidui.AccessibilityTrue
	isSelected := nativeRow(after) && after.Selected == fluidui.AccessibilityTrue
	if wasSelected == isSelected && before.Parent == after.Parent {
		return [2]fluidui.AccessibilityID{}
	}
	var parents [2]fluidui.AccessibilityID
	if wasSelected {
		parents[0] = before.Parent
	}
	if isSelected && after.Parent != parents[0] {
		parents[1] = after.Parent
	}
	return parents
}
