//go:build darwin && !ios

package macos

import (
	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func nativeOutlineRows(self objc.ID) (rows []fluidui.AccessibilityNode, objects []objc.ID, index int) {
	index = -1
	if !mainThread() {
		return
	}
	node, ok := elementNode(self)
	if !ok || node.Role != fluidui.AccessibilityTreeItem {
		return
	}
	parent := objc.Send[objc.ID](self, sel("accessibilityParent"))
	array := objc.Send[objc.ID](parent, sel("accessibilityChildren"))
	for i, count := uintptr(0), objc.Send[uintptr](array, sel("count")); i < count; i++ {
		object := objc.Send[objc.ID](array, sel("objectAtIndex:"), i)
		if row, live := elementNode(object); live && row.Role == fluidui.AccessibilityTreeItem {
			if object == self {
				index = len(rows)
			}
			rows = append(rows, row)
			objects = append(objects, object)
		}
	}
	return
}

func outlineMethods() []objc.MethodDef {
	return []objc.MethodDef{
		{Cmd: sel("setAccessibilityDisclosed:"), Fn: func(self objc.ID, _ objc.SEL, disclosed bool) {
			n, ok := elementNode(self)
			if !ok || n.Role != fluidui.AccessibilityTreeItem {
				return
			}
			action := fluidui.AccessibilityCollapse
			if disclosed {
				action = fluidui.AccessibilityExpand
			}
			enqueueNative(self, action)
		}},
		{Cmd: sel("isAccessibilityDisclosed"), Fn: func(self objc.ID, _ objc.SEL) bool {
			n, ok := elementNode(self)
			return ok && n.Role == fluidui.AccessibilityTreeItem && n.Expanded == fluidui.AccessibilityTrue
		}},
		{Cmd: sel("accessibilityDisclosedByRow"), Fn: func(self objc.ID, _ objc.SEL) objc.ID {
			rows, objects, index := nativeOutlineRows(self)
			parent, _ := outlineRelations(rows, index)
			if parent >= 0 {
				return objects[parent]
			}
			return 0
		}},
		{Cmd: sel("accessibilityDisclosedRows"), Fn: func(self objc.ID, _ objc.SEL) objc.ID {
			rows, objects, index := nativeOutlineRows(self)
			_, children := outlineRelations(rows, index)
			array := objc.Send[objc.ID](objc.ID(objc.GetClass("NSMutableArray")), sel("array"))
			for _, child := range children {
				objc.Send[struct{}](array, sel("addObject:"), objects[child])
			}
			return array
		}},
	}
}
