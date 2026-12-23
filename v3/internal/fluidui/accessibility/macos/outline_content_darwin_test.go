//go:build darwin && !ios

package macos

import (
	"testing"

	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestOutlineContentReadonlySelectionAndStaleCallbacks(t *testing.T) {
	registerOnce.Do(registerElementClass)
	if registerError != nil {
		t.Fatal(registerError)
	}
	if err := ensureOutlineContentClass(); err != nil {
		t.Fatal(err)
	}
	pool := objc.Send[objc.ID](objc.ID(objc.GetClass("NSAutoreleasePool")), sel("new"))
	defer objc.Send[struct{}](pool, sel("drain"))
	owner := &Adapter{pending: make(chan request, 8)}
	row := &element{object: objc.Send[objc.ID](objc.ID(elementClass), sel("new")), owner: owner, id: 42}
	defer objc.Send[struct{}](row.object, sel("release"))
	row.alive.Store(true)
	row.state.Store(&elementState{actions: fluidui.AccessibilitySelect, node: fluidui.AccessibilityNode{Selected: fluidui.AccessibilityTrue}})
	nativeElements.Store(row.object, row)
	defer nativeElements.Delete(row.object)
	cell, label := newOutlineAux(row, true), newOutlineAux(row, false)
	for _, a := range []*outlineAux{cell, label} {
		objc.Send[objc.ID](a.object, sel("retain"))
		defer objc.Send[struct{}](a.object, sel("release"))
	}
	objc.SendSuper[struct{}](label.object, sel("setAccessibilityValue:"), nsString("Actual row text"))
	if !objc.Send[bool](cell.object, sel("isAccessibilitySelected")) || objc.Send[bool](label.object, sel("isAccessibilitySelected")) {
		t.Fatal("selection not scoped to row cell")
	}
	for _, a := range []*outlineAux{cell, label} {
		for _, selector := range []string{"setAccessibilityValue:", "setAccessibilityFocused:", "setAccessibilitySelectedRows:", "setAccessibilitySelectedText:"} {
			if objc.Send[bool](a.object, sel("isAccessibilitySelectorAllowed:"), sel(selector)) {
				t.Fatalf("auxiliary advertises %s", selector)
			}
		}
	}

	for _, a := range []*outlineAux{cell, label} {
		for _, key := range []string{"AXValue", "AXFocused", "AXExpanded", "AXDisclosing", "AXSelectedText", "AXSelectedTextRange", "AXSelectedRows", "AXUnknown", "AXSelected"} {
			got := objc.Send[bool](a.object, sel("accessibilityIsAttributeSettable:"), nsString(key))
			if got != (a == cell && key == "AXSelected") {
				t.Fatalf("attribute %s writable=%v for cell=%v", key, got, a == cell)
			}
		}
	}
	objc.Send[struct{}](cell.object, sel("setAccessibilitySelected:"), true)
	if len(owner.pending) != 1 {
		t.Fatal("cell did not queue exactly one row action")
	}
	requested := <-owner.pending
	if requested.id != 42 || requested.action != fluidui.AccessibilitySelect {
		t.Fatalf("cell did not delegate to row: %+v", requested)
	}
	row.state.Store(&elementState{})
	if objc.Send[bool](cell.object, sel("isAccessibilitySelectorAllowed:"), sel("setAccessibilitySelected:")) {
		t.Fatal("disabled selection remains available")
	}
	cell.retire()
	label.retire()
	for _, a := range []*outlineAux{cell, label} {
		if objc.Send[bool](a.object, sel("isAccessibilityElement")) || objc.Send[bool](a.object, sel("isAccessibilitySelected")) || objc.Send[bool](a.object, sel("accessibilityIsAttributeSettable:"), nsString("AXSelected")) {
			t.Fatal("retired content remains exposed")
		}
		objc.Send[struct{}](a.object, sel("setAccessibilitySelected:"), true)
	}
	if len(owner.pending) != 0 {
		t.Fatal("retired content queued actions")
	}
}
