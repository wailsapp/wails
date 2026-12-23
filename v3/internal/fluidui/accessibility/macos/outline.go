package macos

import "github.com/wailsapp/wails/v3/pkg/fluidui"

// Outline rows are siblings in the native tree. Their indentation describes
// the disclosure relationships, independently of their sibling-set positions.
func outlineRelations(rows []fluidui.AccessibilityNode, index int) (parent int, children []int) {
	parent = -1
	if index < 0 || index >= len(rows) || rows[index].Role != fluidui.AccessibilityTreeItem {
		return
	}
	level := max(rows[index].Level, 1)
	for i := index - 1; i >= 0; i-- {
		if rows[i].Role == fluidui.AccessibilityTreeItem && max(rows[i].Level, 1) < level {
			parent = i
			break
		}
	}
	if rows[index].Expanded != fluidui.AccessibilityTrue {
		return
	}
	for i := index + 1; i < len(rows); i++ {
		if rows[i].Role != fluidui.AccessibilityTreeItem {
			continue
		}
		nextLevel := max(rows[i].Level, 1)
		if nextLevel <= level {
			break
		}
		if nextLevel == level+1 {
			children = append(children, i)
		}
	}
	return
}
