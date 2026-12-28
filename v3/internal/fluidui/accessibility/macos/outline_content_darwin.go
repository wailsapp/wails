//go:build darwin && !ios

package macos

import (
	"sync"

	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// AppKit outlines describe one text column through row-owned cells. Columns
// reference those same cells; they do not become a second accessibility parent.
// Only realised semantic rows get objects, preserving virtualisation bounds.
type outlineContent struct {
	columns map[fluidui.AccessibilityID]*outlineAux
	rows    map[fluidui.AccessibilityID]outlineCell
}
type outlineCell struct{ cell, text *outlineAux }
type outlineAux struct {
	object     objc.ID
	row        *element // nil for columns; immutable for the object's lifetime
	selectable bool
}

var outlineAuxClass objc.Class
var outlineAuxRegistration sync.Once
var outlineAuxRegistrationError error

func ensureOutlineContentClass() error {
	outlineAuxRegistration.Do(func() { outlineAuxRegistrationError = registerOutlineContentClass() })
	return outlineAuxRegistrationError
}

var outlineAuxObjects sync.Map

func registerOutlineContentClass() error {
	var err error
	outlineAuxClass, err = objc.RegisterClass("FluidUIOutlineContent", objc.GetClass("NSAccessibilityElement"), nil, nil, []objc.MethodDef{
		{Cmd: sel("isAccessibilitySelectorAllowed:"), Fn: outlineAuxSelectorAllowed},
		{Cmd: sel("accessibilityIsAttributeSettable:"), Fn: attributeSettable},
		{Cmd: sel("isAccessibilityElement"), Fn: func(self objc.ID, _ objc.SEL) bool { return lookupOutlineAux(self) != nil }},
		{Cmd: sel("isAccessibilitySelected"), Fn: func(self objc.ID, _ objc.SEL) bool {
			a := lookupOutlineAux(self)
			return a != nil && a.selectable && a.row != nil && a.row.alive.Load() && a.row.state.Load().node.Selected == fluidui.AccessibilityTrue
		}},
		{Cmd: sel("setAccessibilitySelected:"), Fn: func(self objc.ID, _ objc.SEL, selected bool) {
			if a := lookupOutlineAux(self); selected && a != nil && a.selectable && a.row != nil {
				enqueueNative(a.row.object, fluidui.AccessibilitySelect)
			}
		}},
	})
	return err
}

func lookupOutlineAux(self objc.ID) *outlineAux {
	value, ok := outlineAuxObjects.Load(self)
	if !ok {
		return nil
	}
	a := value.(*outlineAux)
	if a.row != nil && (!a.row.alive.Load() || a.row.owner.closed.Load()) {
		return nil
	}
	return a
}
func outlineAuxSelectorAllowed(self objc.ID, cmd, selector objc.SEL) bool {
	a := lookupOutlineAux(self)
	if a == nil {
		return false
	}
	switch selector {
	case sel("setAccessibilitySelected:"):
		return a.selectable && a.row != nil && a.row.state.Load().actions&fluidui.AccessibilitySelect != 0
	case sel("setAccessibilityExpanded:"), sel("setAccessibilityDisclosed:"), sel("setAccessibilityValue:"), sel("setAccessibilityFocused:"), sel("setAccessibilitySelectedRows:"), sel("setAccessibilitySelectedChildren:"), sel("setAccessibilitySelectedTextRange:"), sel("setAccessibilitySelectedText:"), sel("accessibilityPerformPress"):
		return false
	default:
		return objc.SendSuper[bool](self, cmd, selector)
	}
}
func newOutlineAux(row *element, selectable bool) *outlineAux {
	a := &outlineAux{object: objc.Send[objc.ID](objc.ID(outlineAuxClass), sel("new")), row: row, selectable: selectable}
	outlineAuxObjects.Store(a.object, a)
	return a
}
func (a *outlineAux) update(parent, window objc.ID, role string, bounds fluidui.Rect) {
	objc.Send[struct{}](a.object, sel("setAccessibilityRole:"), nsString(role))
	objc.Send[struct{}](a.object, sel("setAccessibilityParent:"), parent)
	objc.Send[struct{}](a.object, sel("setAccessibilityWindow:"), window)
	objc.Send[struct{}](a.object, sel("setAccessibilityTopLevelUIElement:"), window)
	objc.Send[struct{}](a.object, sel("setAccessibilityFrameInParentSpace:"), rect{point{0, 0}, size{bounds.W, bounds.H}})
	if a.row != nil {
		objc.Send[struct{}](a.object, sel("setAccessibilityEnabled:"), !a.row.node.Disabled)
	}
}
func (a *outlineAux) retire() {
	outlineAuxObjects.Delete(a.object)
	for _, selector := range []string{"setAccessibilityChildren:", "setAccessibilityRows:", "setAccessibilityVisibleRows:", "setAccessibilitySelectedRows:", "setAccessibilityParent:", "setAccessibilityWindow:", "setAccessibilityTopLevelUIElement:"} {
		objc.Send[struct{}](a.object, sel(selector), objc.ID(0))
	}
	objc.SendSuper[struct{}](a.object, sel("setAccessibilityValue:"), objc.ID(0))
	objc.Send[struct{}](a.object, sel("setAccessibilityFrameInParentSpace:"), rect{})
	objc.Send[struct{}](a.object, sel("release"))
}
func objectArray(objects []objc.ID) objc.ID {
	array := objc.Send[objc.ID](objc.ID(objc.GetClass("NSMutableArray")), sel("array"))
	for _, object := range objects {
		objc.Send[struct{}](array, sel("addObject:"), object)
	}
	return array
}

type outlineColumnRows struct{ cells, visible, selected []objc.ID }

func (n *nativeAdapter) updateOutlineContent(nodes []fluidui.AccessibilityNode) {
	if n.outline.rows == nil {
		n.outline.rows = make(map[fluidui.AccessibilityID]outlineCell)
		n.outline.columns = make(map[fluidui.AccessibilityID]*outlineAux)
	}
	window := objc.Send[objc.ID](n.view, sel("window"))
	liveRows := make(map[fluidui.AccessibilityID]bool)
	columns := make(map[fluidui.AccessibilityID]*outlineColumnRows)
	for _, node := range nodes {
		if node.Role == fluidui.AccessibilityTree {
			columns[node.ID] = &outlineColumnRows{}
		}
	}
	for _, node := range nodes {
		column := columns[node.Parent]
		if node.Role != fluidui.AccessibilityTreeItem || column == nil {
			continue
		}
		liveRows[node.ID] = true
		content := n.updateOutlineCell(node, window)
		column.cells = append(column.cells, content.cell.object)
		if !node.Offscreen {
			column.visible = append(column.visible, content.cell.object)
		}
		if node.Selected == fluidui.AccessibilityTrue {
			column.selected = append(column.selected, content.cell.object)
		}
	}
	n.updateOutlineColumns(columns, window)
	for id, content := range n.outline.rows {
		if !liveRows[id] {
			content.cell.retire()
			content.text.retire()
			delete(n.outline.rows, id)
		}
	}
}
func (n *nativeAdapter) updateOutlineColumns(columns map[fluidui.AccessibilityID]*outlineColumnRows, window objc.ID) {
	for id, rows := range columns {
		column := n.outline.columns[id]
		if column == nil {
			column = newOutlineAux(nil, false)
			n.outline.columns[id] = column
		}
		root := n.elements[id]
		column.update(root.object, window, "AXColumn", root.node.Bounds)
		objc.Send[struct{}](column.object, sel("setAccessibilityIndex:"), uintptr(0))
		objc.Send[struct{}](column.object, sel("setAccessibilityRows:"), objectArray(rows.cells))
		objc.Send[struct{}](column.object, sel("setAccessibilityVisibleRows:"), objectArray(rows.visible))
		objc.Send[struct{}](column.object, sel("setAccessibilitySelectedRows:"), objectArray(rows.selected))
		children := objc.Send[objc.ID](root.object, sel("accessibilityChildren"))
		objects := make([]objc.ID, 0, int(objc.Send[uintptr](children, sel("count")))+1)
		for i, count := uintptr(0), objc.Send[uintptr](children, sel("count")); i < count; i++ {
			objects = append(objects, objc.Send[objc.ID](children, sel("objectAtIndex:"), i))
		}
		setChildren(root.object, append(objects, column.object))
	}
	for id, column := range n.outline.columns {
		if columns[id] == nil {
			column.retire()
			delete(n.outline.columns, id)
		}
	}
}
func outlineColumns(self objc.ID) objc.ID {
	if !mainThread() {
		return 0
	}
	e := lookupElement(self)
	if e == nil || e.owner.closed.Load() {
		return 0
	}
	if column := e.owner.native.outline.columns[e.id]; column != nil {
		return objectArray([]objc.ID{column.object})
	}
	return 0
}

// Preserve semantic visibility filtering while including the native text cell.
func outlineRowChildren(self objc.ID) objc.ID {
	if !mainThread() {
		return 0
	}
	e := lookupElement(self)
	if e == nil || e.owner.closed.Load() {
		return 0
	}
	content, ok := e.owner.native.outline.rows[e.id]
	if !ok {
		return 0
	}
	objects := []objc.ID{content.cell.object}
	children := objc.Send[objc.ID](self, sel("accessibilityChildren"))
	for i, count := uintptr(0), objc.Send[uintptr](children, sel("count")); i < count; i++ {
		child := objc.Send[objc.ID](children, sel("objectAtIndex:"), i)
		if node, live := elementNode(child); live && !node.Offscreen {
			objects = append(objects, child)
		}
	}
	return objectArray(objects)
}

func (n *nativeAdapter) updateOutlineCell(node fluidui.AccessibilityNode, window objc.ID) outlineCell {
	row := n.elements[node.ID]
	content, exists := n.outline.rows[node.ID]
	if !exists {
		content = outlineCell{newOutlineAux(row, true), newOutlineAux(row, false)}
		n.outline.rows[node.ID] = content
	}
	content.cell.update(row.object, window, "AXGroup", node.Bounds)
	content.text.update(content.cell.object, window, "AXStaticText", node.Bounds)
	objc.SendSuper[struct{}](content.text.object, sel("setAccessibilityValue:"), nsString(node.Name))
	setChildren(content.cell.object, []objc.ID{content.text.object})
	// Keep any explicit semantic children; the text cell is additional native structure.
	children := objc.Send[objc.ID](row.object, sel("accessibilityChildren"))
	objects := []objc.ID{content.cell.object}
	for i, count := uintptr(0), objc.Send[uintptr](children, sel("count")); i < count; i++ {
		objects = append(objects, objc.Send[objc.ID](children, sel("objectAtIndex:"), i))
	}
	setChildren(row.object, objects)
	objc.Send[struct{}](row.object, sel("setAccessibilityLabel:"), objc.ID(0))
	return content
}
func outlineContentMethods() []objc.MethodDef {
	return []objc.MethodDef{
		{Cmd: sel("accessibilityColumns"), Fn: func(self objc.ID, _ objc.SEL) objc.ID { return outlineColumns(self) }},
		{Cmd: sel("accessibilityVisibleColumns"), Fn: func(self objc.ID, _ objc.SEL) objc.ID { return outlineColumns(self) }},
		{Cmd: sel("accessibilityVisibleRows"), Fn: func(self objc.ID, _ objc.SEL) objc.ID {
			return nativeChildren(self, func(n fluidui.AccessibilityNode) bool { return nativeRow(n) && !n.Offscreen }, false)
		}},
	}
}
