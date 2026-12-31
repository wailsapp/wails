//go:build darwin && !ios

package macos

import (
	"testing"

	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestNativeGroupPositionAttributesRemainBoundedAndReadOnly(t *testing.T) {
	registerOnce.Do(registerElementClass)
	if registerError != nil {
		t.Fatal(registerError)
	}
	pool := objc.Send[objc.ID](objc.ID(objc.GetClass("NSAutoreleasePool")), sel("new"))
	defer objc.Send[struct{}](pool, sel("drain"))
	object := objc.Send[objc.ID](objc.ID(elementClass), sel("new"))
	defer objc.Send[struct{}](object, sel("release"))
	objc.Send[struct{}](object, sel("setAccessibilityRole:"), nsString("AXRow"))
	e := &element{object: object, owner: &Adapter{}, id: 1}
	node := fluidui.AccessibilityNode{ID: 1, Role: fluidui.AccessibilityListItem, PositionInSet: 10000, SetSize: 10000}
	e.state.Store(&elementState{node: node})
	nativeElements.Store(object, e)
	defer nativeElements.Delete(object)
	// AppKit probes unrelated setters too; this must not forward through an
	// unsupported legacy accessibilityIsAttributeSettable: superclass method.
	objc.Send[bool](object, sel("isAccessibilitySelectorAllowed:"), sel("setAccessibilityTitle:"))
	value := func(key string) objc.ID {
		return objc.Send[objc.ID](object, sel("accessibilityAttributeValue:"), nsString(key))
	}
	names := objc.Send[objc.ID](object, sel("accessibilityAttributeNames"))
	for _, key := range []string{"AXARIAPosInSet", "AXARIASetSize"} {
		if !objc.Send[bool](names, sel("containsObject:"), nsString(key)) {
			t.Fatalf("attribute %s omitted", key)
		}
		if objc.Send[int64](value(key), sel("longLongValue")) != 10000 {
			t.Fatalf("logical %s lost", key)
		}
		if objc.Send[bool](object, sel("isAccessibilitySelectorAllowed:"), sel("setAccessibility"+key[2:]+":")) {
			t.Fatalf("%s unexpectedly writable", key)
		}
	}
	if value("AXRole") != objc.SendSuper[objc.ID](object, sel("accessibilityAttributeValue:"), nsString("AXRole")) {
		t.Fatal("standard legacy attribute did not reach AppKit")
	}
	if objc.Send[string](objc.Send[objc.ID](object, sel("accessibilityRole")), sel("UTF8String")) != "AXRow" {
		t.Fatal("formal role getter was replaced")
	}
	node.SetSize = 1<<53 + 1
	e.state.Store(&elementState{node: node})
	if objc.Send[int64](value("AXARIASetSize"), sel("longLongValue")) != 1<<53+1 {
		t.Fatal("group count cached stale value")
	}
	node.PositionInSet = 0
	e.state.Store(&elementState{node: node})
	names = objc.Send[objc.ID](object, sel("accessibilityAttributeNames"))
	if value("AXARIAPosInSet") != 0 || objc.Send[bool](names, sel("containsObject:"), nsString("AXARIASetSize")) {
		t.Fatal("non-item retained group position metadata")
	}
	node.PositionInSet = 1
	e.state.Store(&elementState{node: node})
	if value("AXARIASetSize") == 0 {
		t.Fatal("live item metadata was not restored before retirement")
	}
	nativeElements.Delete(object)
	if value("AXARIASetSize") != 0 {
		t.Fatal("retired item exposes stale group metadata")
	}
}
