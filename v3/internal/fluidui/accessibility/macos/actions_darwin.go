//go:build darwin && !ios

package macos

import (
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

var postNotification func(objc.ID, objc.ID)
var postNotificationWithUserInfo func(objc.ID, objc.ID, objc.ID)
var layoutElementsKey objc.ID

func registerElementClass() {
	handle, err := purego.Dlopen("/System/Library/Frameworks/AppKit.framework/AppKit", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
	if err != nil {
		registerError = err
		return
	}
	symbol, err := purego.Dlsym(handle, "NSAccessibilityPostNotification")
	if err != nil {
		registerError = err
		return
	}
	purego.RegisterFunc(&postNotification, symbol)

	symbol, err = purego.Dlsym(handle, "NSAccessibilityPostNotificationWithUserInfo")
	if err != nil {
		registerError = err
		return
	}
	purego.RegisterFunc(&postNotificationWithUserInfo, symbol)
	symbol, err = purego.Dlsym(handle, "NSAccessibilityUIElementsKey")
	if err != nil {
		registerError = err
		return
	}
	layoutElementsKey = *(*objc.ID)(unsafe.Pointer(symbol))
	if registerError = registerParentFunctions(handle); registerError != nil {
		return
	}

	methods := append(textMethods(), textRangeMethods()...)
	methods = append(methods, compositeMethods()...)
	methods = append(methods, semanticAttributeMethods()...)
	elementClass, registerError = objc.RegisterClass("FluidUIAccessibilityElement", objc.GetClass("NSAccessibilityElement"), nil, nil, append(methods, []objc.MethodDef{
		{Cmd: sel("accessibilityHitTest:"), Fn: hitTestNative},
		{Cmd: sel("accessibilityPerformPress"), Fn: func(self objc.ID, _ objc.SEL) bool { return enqueueNative(self, fluidui.AccessibilityActivate) }},
		{Cmd: sel("accessibilityPerformIncrement"), Fn: func(self objc.ID, _ objc.SEL) bool { return enqueueNative(self, fluidui.AccessibilityIncrement) }},
		{Cmd: sel("accessibilityPerformDecrement"), Fn: func(self objc.ID, _ objc.SEL) bool { return enqueueNative(self, fluidui.AccessibilityDecrement) }},
		{Cmd: sel("setAccessibilityFocused:"), Fn: func(self objc.ID, _ objc.SEL, focused bool) {
			if focused && nativeFocusAllowed(self) {
				enqueueNative(self, fluidui.AccessibilityFocus)
			}
		}},
		{Cmd: sel("isAccessibilityFocused"), Fn: func(self objc.ID, _ objc.SEL) bool {
			e := lookupElement(self)
			return e != nil && !e.owner.closed.Load() && e.owner.keyboardFocus.Load() == uint64(e.id)
		}},
		{Cmd: sel("isAccessibilitySelectorAllowed:"), Fn: selectorAllowed},
	}...))
}
func lookupElement(id objc.ID) *element {
	e, ok := nativeElements.Load(id)
	if !ok {
		return nil
	}
	return e.(*element)
}
func enqueueNative(self objc.ID, action fluidui.AccessibilityAction) bool {
	e := lookupElement(self)
	if e == nil {
		return false
	}
	state := e.state.Load()
	return state != nil && state.actions&action != 0 && enqueueCommand(e, fluidui.AccessibilityRequest{ID: e.id, Action: action})
}
func selectorAllowed(self objc.ID, cmd objc.SEL, selector objc.SEL) bool {
	var action fluidui.AccessibilityAction
	switch selector {
	case sel("setAccessibilityARIASetSize:"), sel("setAccessibilityARIAPosInSet:"), sel("setAccessibilityMenuItemMarkChar:"):
		return false
	case sel("accessibilityPerformPress"):
		action = fluidui.AccessibilityActivate
	case sel("accessibilityPerformIncrement"):
		action = fluidui.AccessibilityIncrement
	case sel("accessibilityPerformDecrement"):
		action = fluidui.AccessibilityDecrement
	case sel("setAccessibilityFocused:"):
		return nativeFocusAllowed(self)
	case sel("isAccessibilityExpanded"), sel("isAccessibilityDisclosed"):
		e := lookupElement(self)
		return e != nil && e.state.Load() != nil && e.state.Load().expandable && !e.owner.closed.Load() && (selector != sel("isAccessibilityDisclosed") || e.state.Load().node.Role == fluidui.AccessibilityTreeItem)
	case sel("setAccessibilityValue:"):
		e := lookupElement(self)
		if e == nil {
			return false
		}
		state := e.state.Load()
		return state != nil && !e.owner.closed.Load() && state.actions&(fluidui.AccessibilitySetText|fluidui.AccessibilitySetValue) != 0
	case sel("setAccessibilitySelectedTextRange:"):
		action = fluidui.AccessibilitySetSelection
	case sel("setAccessibilitySelectedText:"):
		action = fluidui.AccessibilityReplaceText
	case sel("setAccessibilityExpanded:"):
		action = fluidui.AccessibilityExpand
	case sel("setAccessibilityDisclosed:"):
		n, ok := elementNode(self)
		if !ok || n.Role != fluidui.AccessibilityTreeItem {
			return false
		}
		action = fluidui.AccessibilityExpand
	case sel("setAccessibilitySelected:"):
		action = fluidui.AccessibilitySelect
	default:
		return objc.SendSuper[bool](self, cmd, selector)
	}
	e := lookupElement(self)
	return e != nil && e.state.Load() != nil && e.state.Load().actions&action != 0 && !e.owner.closed.Load()
}

// Native hit-test points are bottom-left screen coordinates. Resolve descendants
// from the published snapshot without calling back into the mutable Go UI.
func hitTestNative(self objc.ID, _ objc.SEL, screen point) objc.ID {
	if !mainThread() {
		return 0
	}
	e := lookupElement(self)
	if e == nil || e.owner.closed.Load() {
		return 0
	}
	view := e.owner.native.view
	window := objc.Send[objc.ID](view, sel("window"))
	if window == 0 {
		return 0
	}
	local := objc.Send[point](window, sel("convertPointFromScreen:"), screen)
	local = objc.Send[point](view, sel("convertPoint:fromView:"), local, objc.ID(0))
	bounds := objc.Send[rect](view, sel("bounds"))
	x, y := local.X-bounds.Origin.X, local.Y-bounds.Origin.Y
	if !objc.Send[bool](view, sel("isFlipped")) {
		y = bounds.Size.H - y
	}
	return hitTestDescendant(e, x, y)
}

func hitTestDescendant(e *element, x, y float64) objc.ID {
	if e.node.Offscreen || !e.node.VisibleBounds.Contains(x, y) {
		return 0
	}
	children := objc.Send[objc.ID](e.object, sel("accessibilityChildren"))
	for remaining := objc.Send[uintptr](children, sel("count")); remaining > 0; remaining-- {
		child := objc.Send[objc.ID](children, sel("objectAtIndex:"), remaining-1)
		if candidate := lookupElement(child); candidate != nil {
			if hit := hitTestDescendant(candidate, x, y); hit != 0 {
				return hit
			}
		}
	}
	return e.object
}
