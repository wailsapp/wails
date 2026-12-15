//go:build darwin && !ios

package macos

import (
	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// AppKit has no formal properties for logical group positions or menu marks.
// Supply the documented AX attributes through its public legacy interface,
// forwarding all standard attributes to AppKit.
func semanticAttributeMethods() []objc.MethodDef {
	return []objc.MethodDef{
		{Cmd: sel("accessibilityIsAttributeSettable:"), Fn: attributeSettable},
		{Cmd: sel("accessibilityAttributeNames"), Fn: func(self objc.ID, cmd objc.SEL) objc.ID {
			original := objc.SendSuper[objc.ID](self, cmd)
			n, ok := elementNode(self)
			if !ok {
				return original
			}
			group := n.PositionInSet > 0 && n.SetSize >= n.PositionInSet
			menu := menuCheck(n)
			if !group && !menu {
				return original
			}
			array := objc.Send[objc.ID](objc.ID(objc.GetClass("NSMutableArray")), sel("arrayWithArray:"), original)
			if group {
				objc.Send[struct{}](array, sel("addObject:"), nsString("AXARIASetSize"))
				objc.Send[struct{}](array, sel("addObject:"), nsString("AXARIAPosInSet"))
			}
			if menu {
				objc.Send[struct{}](array, sel("addObject:"), nsString("AXMenuItemMarkChar"))
			}
			return array
		}},
		{Cmd: sel("accessibilityAttributeValue:"), Fn: func(self objc.ID, cmd objc.SEL, name objc.ID) objc.ID {
			key := objc.Send[string](name, sel("UTF8String"))
			if key != "AXARIASetSize" && key != "AXARIAPosInSet" && key != "AXMenuItemMarkChar" {
				return objc.SendSuper[objc.ID](self, cmd, name)
			}
			n, ok := elementNode(self)
			if key == "AXMenuItemMarkChar" {
				if ok && menuCheck(n) && n.Checked == fluidui.AccessibilityTrue {
					return nsString("✓")
				}
				return 0
			}
			if !ok || n.PositionInSet <= 0 || n.SetSize < n.PositionInSet {
				return 0
			}
			value := n.PositionInSet
			if key == "AXARIASetSize" {
				value = n.SetSize
			}
			return objc.Send[objc.ID](objc.ID(objc.GetClass("NSNumber")), sel("numberWithLongLong:"), int64(value))
		}},
	}
}

// AppKit can advertise overridden setters even when selectorAllowed rejects
// them. Mirror those permissions through its public attribute interface too.
// NSAccessibilityElement has no superclass implementation of this callback.
func attributeSettable(self objc.ID, _ objc.SEL, name objc.ID) bool {
	key := stringValue(name)
	var setter string
	switch key {
	case "AXFocused", "AXValue", "AXSelected", "AXExpanded", "AXSelectedText", "AXSelectedTextRange":
		setter = "setAccessibility" + key[2:] + ":"
	case "AXDisclosing":
		setter = "setAccessibilityDisclosed:"
	default:
		return false
	}
	return objc.Send[bool](self, sel("isAccessibilitySelectorAllowed:"), sel(setter))
}

func menuCheck(n fluidui.AccessibilityNode) bool {
	return (n.Role == fluidui.AccessibilityMenuItemCheckbox || n.Role == fluidui.AccessibilityMenuItemRadio) && n.Checked != ""
}
