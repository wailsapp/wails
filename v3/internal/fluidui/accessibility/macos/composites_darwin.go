//go:build darwin && !ios

package macos

import (
	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func elementNode(self objc.ID) (fluidui.AccessibilityNode, bool) {
	e := lookupElement(self)
	if e == nil || e.owner.closed.Load() {
		return fluidui.AccessibilityNode{}, false
	}
	state := e.state.Load()
	if state == nil {
		return fluidui.AccessibilityNode{}, false
	}
	return state.node, true
}

// childrenVisiting are the elements nativeChildren is reading the children of. An
// element whose children have been cleared leaves accessibilityChildren to AppKit, which
// for a table or a list builds them from accessibilityRows: nativeChildren again, for
// the same element, until the stack runs out. Only the main thread reads it.
var childrenVisiting = map[objc.ID]bool{}

func nativeChildren(self objc.ID, predicate func(fluidui.AccessibilityNode) bool, recursive bool) objc.ID {
	array := objc.Send[objc.ID](objc.ID(objc.GetClass("NSMutableArray")), sel("array"))
	if !mainThread() {
		return array
	}
	var visit func(objc.ID)
	visit = func(parent objc.ID) {
		if childrenVisiting[parent] {
			return
		}
		childrenVisiting[parent] = true
		defer delete(childrenVisiting, parent)
		children := objc.Send[objc.ID](parent, sel("accessibilityChildren"))
		for i, count := uintptr(0), objc.Send[uintptr](children, sel("count")); i < count; i++ {
			object := objc.Send[objc.ID](children, sel("objectAtIndex:"), i)
			n, ok := elementNode(object)
			if !ok {
				continue
			}
			if predicate(n) {
				objc.Send[struct{}](array, sel("addObject:"), object)
			} else if recursive {
				visit(object)
			}
		}
	}
	visit(self)
	return array
}
func compositeMethods() []objc.MethodDef {
	return append(append([]objc.MethodDef{
		{Cmd: sel("accessibilityRows"), Fn: func(self objc.ID, _ objc.SEL) objc.ID {
			return nativeChildren(self, func(n fluidui.AccessibilityNode) bool {
				return nativeRow(n)
			}, false)
		}},
		{Cmd: sel("accessibilitySelectedRows"), Fn: func(self objc.ID, _ objc.SEL) objc.ID {
			return nativeChildren(self, func(n fluidui.AccessibilityNode) bool {
				return nativeRow(n) && n.Selected == fluidui.AccessibilityTrue
			}, false)
		}},
		{Cmd: sel("accessibilitySelectedChildren"), Fn: func(self objc.ID, _ objc.SEL) objc.ID {
			return nativeChildren(self, func(n fluidui.AccessibilityNode) bool { return n.Selected == fluidui.AccessibilityTrue }, true)
		}},
		{Cmd: sel("accessibilityVisibleChildren"), Fn: func(self objc.ID, _ objc.SEL) objc.ID {
			if children := outlineRowChildren(self); children != 0 {
				return children
			}

			return nativeChildren(self, func(n fluidui.AccessibilityNode) bool { return !n.Offscreen }, false)
		}},
		{Cmd: sel("accessibilityTabs"), Fn: func(self objc.ID, _ objc.SEL) objc.ID {
			return nativeChildren(self, func(n fluidui.AccessibilityNode) bool { return n.Role == fluidui.AccessibilityTab }, false)
		}},
		{Cmd: sel("accessibilityRowCount"), Fn: func(self objc.ID, _ objc.SEL) uintptr {
			n, _ := elementNode(self)
			return uintptr(nativeRowCount(n))
		}},
		{Cmd: sel("accessibilityColumnCount"), Fn: func(self objc.ID, _ objc.SEL) uintptr {
			n, _ := elementNode(self)
			if n.Role == fluidui.AccessibilityTree {
				return 1
			}
			return uintptr(max(n.ColumnCount, 0))
		}},
		{Cmd: sel("accessibilityIndex"), Fn: func(self objc.ID, _ objc.SEL) uintptr {
			n, _ := elementNode(self)
			if n.Role == fluidui.AccessibilityTreeItem {
				return uintptr(max(n.RowIndex, 0))
			}
			if n.PositionInSet > 0 {
				return uintptr(n.PositionInSet - 1)
			}
			return uintptr(max(n.RowIndex, 0))
		}},
		{Cmd: sel("accessibilityDisclosureLevel"), Fn: func(self objc.ID, _ objc.SEL) uintptr { n, _ := elementNode(self); return uintptr(max(n.Level-1, 0)) }},
		{Cmd: sel("isAccessibilityModal"), Fn: func(self objc.ID, _ objc.SEL) bool { n, _ := elementNode(self); return n.Modal }},
		{Cmd: sel("accessibilityCellForColumn:row:"), Fn: func(self objc.ID, _ objc.SEL, column, row uintptr) objc.ID {
			children := nativeChildren(self, func(n fluidui.AccessibilityNode) bool {
				return n.Role == fluidui.AccessibilityCell && n.RowIndex == int(row) && n.ColumnIndex == int(column)
			}, true)
			if objc.Send[uintptr](children, sel("count")) > 0 {
				return objc.Send[objc.ID](children, sel("objectAtIndex:"), uintptr(0))
			}
			return 0
		}},
	}, outlineMethods()...), outlineContentMethods()...)
}
