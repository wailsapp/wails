//go:build darwin && !ios

package macos

import (
	"fmt"
	"slices"
	"sync"
	"sync/atomic"

	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type point struct{ X, Y float64 }
type size struct{ W, H float64 }
type rect struct {
	Origin point
	Size   size
}

var nativeViews sync.Map
var nativeElements sync.Map
var registerOnce sync.Once
var elementClass objc.Class
var registerError error

type elementState struct {
	actions    fluidui.AccessibilityAction
	focusable  bool
	expandable bool
	node       fluidui.AccessibilityNode
}
type element struct {
	object         objc.ID
	owner          *Adapter
	id             fluidui.AccessibilityID
	state          atomic.Pointer[elementState]
	node           fluidui.AccessibilityNode
	parent, window objc.ID
	frame          fluidui.Rect
	children       []objc.ID
	alive          atomic.Bool
}
type nativeAdapter struct {
	outline    outlineContent
	owner      *Adapter
	view       objc.ID
	elements   map[fluidui.AccessibilityID]*element
	order      []fluidui.AccessibilityID
	viewBounds rect
	children   []objc.ID
}

func mainThread() bool {
	return objc.Send[bool](objc.ID(objc.GetClass("NSThread")), sel("isMainThread"))
}

func newNativeAdapter(owner *Adapter, view uintptr) (*nativeAdapter, error) {
	if !mainThread() {
		return nil, ErrMainThread
	}
	v := objc.ID(view)
	if v == 0 || !objc.Send[bool](v, sel("isKindOfClass:"), objc.GetClass("NSView")) {
		return nil, fmt.Errorf("accessibility host must be a live NSView")
	}
	children := objc.Send[objc.ID](v, sel("accessibilityChildren"))
	if objc.Send[uintptr](children, sel("count")) != 0 {
		return nil, fmt.Errorf("accessibility host already has children")
	}
	if _, loaded := nativeViews.LoadOrStore(v, owner); loaded {
		return nil, fmt.Errorf("accessibility host already has an adapter")
	}
	registerOnce.Do(registerElementClass)
	if registerError != nil {
		nativeViews.Delete(v)
		return nil, registerError
	}
	if err := ensureOutlineContentClass(); err != nil {
		nativeViews.Delete(v)
		return nil, err
	}
	objc.Send[objc.ID](v, sel("retain"))
	return &nativeAdapter{owner: owner, view: v, elements: make(map[fluidui.AccessibilityID]*element)}, nil
}

func (n *nativeAdapter) publish(nodes []fluidui.AccessibilityNode) error {
	if !mainThread() {
		return ErrMainThread
	}
	pool := objc.Send[objc.ID](objc.ID(objc.GetClass("NSAutoreleasePool")), sel("new"))
	defer objc.Send[struct{}](pool, sel("drain"))
	changes := publicationChanges{branches: make(map[fluidui.AccessibilityID]bool, len(nodes))}
	children := make(map[fluidui.AccessibilityID][]objc.ID)
	bounds := objc.Send[rect](n.view, sel("bounds"))
	window := objc.Send[objc.ID](n.view, sel("window"))
	hostLayoutChanged := len(n.order) != len(nodes) || n.viewBounds != bounds
	for i, node := range nodes {
		orderChanged := i >= len(n.order) || n.order[i] != node.ID
		e := n.elements[node.ID]
		if e == nil {
			object := objc.Send[objc.ID](objc.ID(elementClass), sel("new"))
			e = &element{object: object, owner: n.owner, id: node.ID}
			e.alive.Store(true)
			n.elements[node.ID] = e
			nativeElements.Store(object, e)
		}
		changes.add(e.node, node, orderChanged)
		n.updateElement(e, node, window)
		children[node.Parent] = append(children[node.Parent], e.object)
	}
	for id, e := range n.elements {
		// Outlines append native cells and columns below. Restore their semantic
		// children first, including when a surviving ID loses its outline role.
		_, hadCell := n.outline.rows[id]
		if e.node.Role == fluidui.AccessibilityTree || e.node.Role == fluidui.AccessibilityTreeItem ||
			hadCell || n.outline.columns[id] != nil || !slices.Equal(e.children, children[id]) {
			setChildren(e.object, children[id])
			e.children = children[id]
		}
	}
	if !slices.Equal(n.children, children[0]) {
		setChildren(n.view, children[0])
		n.children = children[0]
	}
	n.updateOutlineContent(nodes)
	for id, e := range n.elements {
		if _, present := changes.branches[id]; !present {
			hostLayoutChanged = true
			changes.remove(e.node)
			retireElement(e)
			delete(n.elements, id)
		}
	}
	n.viewBounds = bounds
	n.order = n.order[:0]
	for _, node := range nodes {
		n.order = append(n.order, node.ID)
	}
	previousFocus, keyboardFocus := n.updateKeyboardFocus(changes.focused)
	if targets := changes.layoutTargets(hostLayoutChanged); len(targets) != 0 {
		objects := make([]objc.ID, 0, len(targets))
		for _, id := range targets {
			if id == 0 {
				objects = append(objects, n.view)
			} else {
				objects = append(objects, n.elements[id].object)
			}
		}
		postLayoutNotification(n.view, objects)
	}
	n.postSelectedRows(changes.selectedRows)
	for _, notice := range changes.notices {
		if notice.name != "AXFocusedUIElementChanged" {
			postNotification(n.elements[notice.id].object, nsString(notice.name))
		}
	}
	if keyboardFocus != 0 && keyboardFocus != previousFocus {
		postNotification(n.elements[keyboardFocus].object, nsString("AXFocusedUIElementChanged"))
	}
	return nil
}

func (n *nativeAdapter) focusedElement() (uintptr, error) {
	if !mainThread() {
		return 0, ErrMainThread
	}
	if e := n.elements[fluidui.AccessibilityID(n.owner.keyboardFocus.Load())]; e != nil {
		return uintptr(e.object), nil
	}
	return 0, nil
}

func (n *nativeAdapter) updateElement(e *element, node fluidui.AccessibilityNode, window objc.ID) {
	parent := n.view
	var parentNode fluidui.AccessibilityNode
	b := node.Bounds
	if node.Parent != 0 {
		p := n.elements[node.Parent]
		parentNode = p.node
		parent = p.object
		b.X -= p.node.Bounds.X
		b.Y = p.node.Bounds.H - (b.Y - p.node.Bounds.Y) - b.H
	} else {
		parent, b = nativeRootParent(n.view, b)
	}
	node = node.Clone()
	e.state.Store(&elementState{actions: node.Actions, focusable: nativeFocusWritable(node, parentNode), expandable: node.Expanded != "", node: node})
	// Keep the detached snapshot above current for native queries, even when
	// scrolling only moved an ancestor and no AppKit property has changed.
	old := e.node
	first := old.ID == 0
	if first || parent != e.parent {
		objc.Send[struct{}](e.object, sel("setAccessibilityParent:"), parent)
	}
	if first || window != e.window {
		objc.Send[struct{}](e.object, sel("setAccessibilityWindow:"), window)
		objc.Send[struct{}](e.object, sel("setAccessibilityTopLevelUIElement:"), window)
	}
	if first || nativeRole(old) != nativeRole(node) {
		objc.Send[struct{}](e.object, sel("setAccessibilityRole:"), nsString(nativeRole(node)))
	}
	// A native outline cell takes its row's label. Restore the label when
	// the row becomes an ordinary element or moves out of the outline.
	if first || old.Name != node.Name || old.Role == fluidui.AccessibilityTreeItem {
		objc.Send[struct{}](e.object, sel("setAccessibilityLabel:"), nsString(node.Name))
	}
	if first || old.Description != node.Description {
		objc.Send[struct{}](e.object, sel("setAccessibilityHelp:"), nsString(node.Description))
	}
	if first || old.Disabled != node.Disabled {
		objc.Send[struct{}](e.object, sel("setAccessibilityEnabled:"), !node.Disabled)
	}
	if first || e.frame != b || e.parent != parent {
		objc.Send[struct{}](e.object, sel("setAccessibilityFrameInParentSpace:"), rect{point{b.X, b.Y}, size{b.W, b.H}})
	}
	if first || nativeSubrole(old) != nativeSubrole(node) {
		objc.Send[struct{}](e.object, sel("setAccessibilitySubrole:"), nsString(nativeSubrole(node)))
	}
	if first || nativeRoleDescription(old) != nativeRoleDescription(node) {
		var description objc.ID // nil restores AppKit's own description
		if d := nativeRoleDescription(node); d != "" {
			description = nsString(d)
		}
		objc.Send[struct{}](e.object, sel("setAccessibilityRoleDescription:"), description)
	}
	if first || old.Selected != node.Selected {
		objc.SendSuper[struct{}](e.object, sel("setAccessibilitySelected:"), node.Selected == fluidui.AccessibilityTrue)
	}
	if first || !sameNativeValue(old, node) {
		setNativeValue(e.object, node)
	}
	e.parent, e.window, e.frame = parent, window, b
	e.node = node
}

// Compare every input to setNativeValue, including transitions that clear a value.
func sameNativeValue(a, b fluidui.AccessibilityNode) bool {
	return a.Role == b.Role && a.Expanded == b.Expanded && a.Popup == b.Popup && headingValue(a) == headingValue(b) &&
		a.Checked == b.Checked && a.Pressed == b.Pressed && a.ValueText == b.ValueText &&
		(a.Role != fluidui.AccessibilityText || a.Name == b.Name) && sameRange(a.Range, b.Range) &&
		(a.Text == nil && b.Text == nil || a.Text != nil && b.Text != nil && a.Text.Value == b.Text.Value)
}

func setNativeValue(object objc.ID, node fluidui.AccessibilityNode) {
	var value, low, high, description objc.ID
	switch {
	case node.Text != nil:
		value = nsString(node.Text.Value)
	case node.Range != nil:
		value = number(node.Range.Value)
		low = number(node.Range.Min)
		high = number(node.Range.Max)
		if node.ValueText != "" {
			description = nsString(node.ValueText)
		}
	case node.Expanded != "" && node.Popup == "": // a disclosure's value is its state; a menu button has none
		value = number(boolNumber(node.Expanded == fluidui.AccessibilityTrue))
	case node.Checked != "":
		value = number(checkedValue(node.Checked))
	case node.Pressed != "":
		value = number(boolNumber(node.Pressed == fluidui.AccessibilityTrue))
	case node.Role == fluidui.AccessibilityText:
		value = nsString(node.Name)
	case headingValue(node) > 0:
		value = number(float64(headingValue(node)))
	}
	objc.SendSuper[struct{}](object, sel("setAccessibilityExpanded:"), node.Expanded == fluidui.AccessibilityTrue)
	objc.Send[struct{}](object, sel("setAccessibilityValueDescription:"), description)
	objc.SendSuper[struct{}](object, sel("setAccessibilityValue:"), value)
	objc.Send[struct{}](object, sel("setAccessibilityMinValue:"), low)
	objc.Send[struct{}](object, sel("setAccessibilityMaxValue:"), high)
}
func boolNumber(b bool) float64 {
	if b {
		return 1
	}
	return 0
}
func number(v float64) objc.ID {
	return objc.Send[objc.ID](objc.ID(objc.GetClass("NSNumber")), sel("numberWithDouble:"), v)
}
func nsString(s string) objc.ID {
	return objc.Send[objc.ID](objc.ID(objc.GetClass("NSString")), sel("stringWithUTF8String:"), s)
}
func setChildren(parent objc.ID, children []objc.ID) {
	objc.Send[struct{}](parent, sel("setAccessibilityChildren:"), objectArray(children))
}

func retireElement(e *element) {
	e.alive.Store(false)
	nativeElements.Delete(e.object)
	objc.Send[struct{}](e.object, sel("setAccessibilityChildren:"), objc.ID(0))
	objc.Send[struct{}](e.object, sel("setAccessibilityParent:"), objc.ID(0))
	objc.Send[struct{}](e.object, sel("setAccessibilityWindow:"), objc.ID(0))
	objc.Send[struct{}](e.object, sel("setAccessibilityTopLevelUIElement:"), objc.ID(0))
	objc.Send[struct{}](e.object, sel("release"))
}
func (n *nativeAdapter) close() error {
	if !mainThread() {
		return ErrMainThread
	}
	if n.owner.closed.Swap(true) {
		return nil
	}
	n.owner.keyboardFocus.Store(0)
	n.updateOutlineContent(nil)
	objc.Send[struct{}](n.view, sel("setAccessibilityChildren:"), objc.ID(0))
	for _, e := range n.elements {
		retireElement(e)
	}
	n.elements = nil
	n.order = nil
	n.children = nil
	postLayoutNotification(n.view, []objc.ID{n.view})
	nativeViews.Delete(n.view)
	objc.Send[struct{}](n.view, sel("release"))
	return nil
}
