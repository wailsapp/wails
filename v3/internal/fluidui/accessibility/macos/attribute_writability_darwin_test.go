//go:build darwin && !ios

package macos

import (
	"testing"

	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestNativeAttributeWritabilityTracksCapabilities(t *testing.T) {
	registerOnce.Do(registerElementClass)
	if registerError != nil {
		t.Fatal(registerError)
	}
	pool := objc.Send[objc.ID](objc.ID(objc.GetClass("NSAutoreleasePool")), sel("new"))
	defer objc.Send[struct{}](pool, sel("drain"))
	object := objc.Send[objc.ID](objc.ID(elementClass), sel("new"))
	defer objc.Send[struct{}](object, sel("release"))
	e := &element{object: object, owner: &Adapter{}, id: 1}
	e.alive.Store(true)
	nativeElements.Store(object, e)
	defer nativeElements.Delete(object)
	writable := func(key string) bool {
		return objc.Send[bool](object, sel("accessibilityIsAttributeSettable:"), nsString(key))
	}
	keys := []string{"AXFocused", "AXValue", "AXSelected", "AXExpanded", "AXDisclosing", "AXSelectedText", "AXSelectedTextRange", "AXTitle", "AXARIASetSize", "AXUnknown"}
	cases := []struct {
		name  string
		state elementState
		allow map[string]bool
	}{
		{"outline row", elementState{node: fluidui.AccessibilityNode{Role: fluidui.AccessibilityTreeItem}, actions: fluidui.AccessibilityFocus | fluidui.AccessibilitySelect}, map[string]bool{"AXSelected": true}},
		{"focusable button", elementState{focusable: true, actions: fluidui.AccessibilityFocus}, map[string]bool{"AXFocused": true}},
		{"editable text", elementState{actions: fluidui.AccessibilitySetText | fluidui.AccessibilityReplaceText | fluidui.AccessibilitySetSelection}, map[string]bool{"AXValue": true, "AXSelectedText": true, "AXSelectedTextRange": true}},
		{"numeric value", elementState{actions: fluidui.AccessibilitySetValue}, map[string]bool{"AXValue": true}},
		{"outline branch", elementState{node: fluidui.AccessibilityNode{Role: fluidui.AccessibilityTreeItem}, actions: fluidui.AccessibilityExpand | fluidui.AccessibilityCollapse}, map[string]bool{"AXExpanded": true, "AXDisclosing": true}},
		{"disclosure", elementState{node: fluidui.AccessibilityNode{Role: fluidui.AccessibilityButton}, actions: fluidui.AccessibilityExpand | fluidui.AccessibilityCollapse}, map[string]bool{"AXExpanded": true}},
		{"capabilities removed", elementState{}, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e.state.Store(&tc.state)
			for _, key := range keys {
				if got := writable(key); got != tc.allow[key] {
					t.Errorf("%s writable=%v, want %v", key, got, tc.allow[key])
				}
			}
		})
	}
	e.state.Store(&elementState{focusable: true, node: fluidui.AccessibilityNode{Role: fluidui.AccessibilityTreeItem}, actions: fluidui.AccessibilityFocus | fluidui.AccessibilitySelect | fluidui.AccessibilityExpand | fluidui.AccessibilitySetText | fluidui.AccessibilityReplaceText | fluidui.AccessibilitySetSelection})
	e.owner.closed.Store(true)
	for _, key := range keys {
		if writable(key) {
			t.Errorf("closed adapter still advertises writable %s", key)
		}
	}
	e.owner.closed.Store(false)
	nativeElements.Delete(object)
	for _, key := range keys {
		if writable(key) {
			t.Errorf("retired object still advertises writable %s", key)
		}
	}
}
