//go:build darwin && !ios

package macos

import (
	"testing"

	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestNativeMenuMarksFollowCheckedStateAndRemainReadOnly(t *testing.T) {
	registerOnce.Do(registerElementClass)
	if registerError != nil {
		t.Fatal(registerError)
	}
	pool := objc.Send[objc.ID](objc.ID(objc.GetClass("NSAutoreleasePool")), sel("new"))
	defer objc.Send[struct{}](pool, sel("drain"))
	object := objc.Send[objc.ID](objc.ID(elementClass), sel("new"))
	defer objc.Send[struct{}](object, sel("release"))
	e := &element{object: object, owner: &Adapter{}, id: 1}
	nativeElements.Store(object, e)
	defer nativeElements.Delete(object)
	value := func() objc.ID {
		return objc.Send[objc.ID](object, sel("accessibilityAttributeValue:"), nsString("AXMenuItemMarkChar"))
	}
	for _, role := range []fluidui.AccessibilityRole{fluidui.AccessibilityMenuItemCheckbox, fluidui.AccessibilityMenuItemRadio, fluidui.AccessibilityMenuItem, fluidui.AccessibilityCheckbox} {
		for _, checked := range []fluidui.AccessibilityBoolean{fluidui.AccessibilityTrue, fluidui.AccessibilityFalse, fluidui.AccessibilityMixed, ""} {
			n := fluidui.AccessibilityNode{ID: 1, Role: role, Checked: checked}
			e.state.Store(&elementState{node: n})
			names := objc.Send[objc.ID](object, sel("accessibilityAttributeNames"))
			advertised := objc.Send[bool](names, sel("containsObject:"), nsString("AXMenuItemMarkChar"))
			menu := role == fluidui.AccessibilityMenuItemCheckbox || role == fluidui.AccessibilityMenuItemRadio
			if advertised != (menu && checked != "") {
				t.Fatalf("role %s checked %q: mark attribute advertised=%v", role, checked, advertised)
			}
			mark := value()
			if menu && checked == fluidui.AccessibilityTrue {
				if mark == 0 || objc.Send[string](mark, sel("UTF8String")) != "✓" {
					t.Fatalf("role %s: checked menu item lost standard tick", role)
				}
			} else if mark != 0 {
				t.Fatalf("role %s checked %q: unexpected menu mark", role, checked)
			}
		}
	}
	if objc.Send[bool](object, sel("isAccessibilitySelectorAllowed:"), sel("setAccessibilityMenuItemMarkChar:")) {
		t.Fatal("menu mark is writable")
	}
	e.state.Store(&elementState{node: fluidui.AccessibilityNode{ID: 1, Role: fluidui.AccessibilityMenuItemCheckbox, Checked: fluidui.AccessibilityTrue}})
	if value() == 0 {
		t.Fatal("checked state did not restore mark")
	}
	nativeElements.Delete(object)
	if value() != 0 {
		t.Fatal("retired item exposes a stale checkmark")
	}
}
