//go:build darwin && !ios

package macos

import (
	"testing"

	"github.com/ebitengine/purego/objc"
)

func TestLayoutNotificationIdentifiesLiveElements(t *testing.T) {
	registerOnce.Do(registerElementClass)
	if registerError != nil {
		t.Fatal(registerError)
	}
	pool := objc.Send[objc.ID](objc.ID(objc.GetClass("NSAutoreleasePool")), sel("new"))
	defer objc.Send[struct{}](pool, sel("drain"))
	view := objc.Send[objc.ID](objc.ID(objc.GetClass("NSObject")), sel("new"))
	defer objc.Send[struct{}](view, sel("release"))
	child := objc.Send[objc.ID](objc.ID(objc.GetClass("NSObject")), sel("new"))
	defer objc.Send[struct{}](child, sel("release"))
	original := postNotificationWithUserInfo
	defer func() { postNotificationWithUserInfo = original }()
	calls := 0
	postNotificationWithUserInfo = func(target, name, info objc.ID) {
		calls++
		if target != view || objc.Send[string](name, sel("UTF8String")) != "AXLayoutChanged" {
			t.Fatal("wrong notification target/name")
		}
		elements := objc.Send[objc.ID](info, sel("objectForKey:"), layoutElementsKey)
		if elements == 0 || objc.Send[uintptr](elements, sel("count")) != 2 {
			t.Fatal("layout payload omitted affected elements")
		}
		if objc.Send[objc.ID](elements, sel("objectAtIndex:"), uintptr(0)) != child || objc.Send[objc.ID](elements, sel("objectAtIndex:"), uintptr(1)) != view {
			t.Fatal("layout payload changed element identity/order")
		}
	}
	postLayoutNotification(view, []objc.ID{child, view})
	if calls != 1 {
		t.Fatalf("got %d layout notifications", calls)
	}
}

func TestLayoutNotificationSkipsIgnoredHost(t *testing.T) {
	registerOnce.Do(registerElementClass)
	if registerError != nil {
		t.Fatal(registerError)
	}
	pool := objc.Send[objc.ID](objc.ID(objc.GetClass("NSAutoreleasePool")), sel("new"))
	defer objc.Send[struct{}](pool, sel("drain"))
	parent := objc.Send[objc.ID](objc.ID(objc.GetClass("NSAccessibilityElement")), sel("new"))
	defer objc.Send[struct{}](parent, sel("release"))
	objc.Send[struct{}](parent, sel("setAccessibilityRole:"), nsString("AXGroup"))
	objc.Send[struct{}](parent, sel("setAccessibilityElement:"), true)
	view := objc.Send[objc.ID](objc.ID(objc.GetClass("NSAccessibilityElement")), sel("new"))
	defer objc.Send[struct{}](view, sel("release"))
	objc.Send[struct{}](view, sel("setAccessibilityParent:"), parent)
	objc.Send[struct{}](view, sel("setAccessibilityElement:"), false)
	if unignoredAncestor(view) != parent {
		t.Fatal("ignored-host fixture does not resolve its exposed parent")
	}
	original := postNotificationWithUserInfo
	defer func() { postNotificationWithUserInfo = original }()
	calls := 0
	postNotificationWithUserInfo = func(target, name, info objc.ID) {
		calls++
		if target != parent {
			t.Fatal("layout notification sent to ignored host")
		}
		elements := objc.Send[objc.ID](info, sel("objectForKey:"), layoutElementsKey)
		if objc.Send[uintptr](elements, sel("count")) != 1 || objc.Send[objc.ID](elements, sel("objectAtIndex:"), uintptr(0)) != parent {
			t.Fatal("layout payload retained ignored host")
		}
	}
	postLayoutNotification(view, []objc.ID{view})
	if calls != 1 {
		t.Fatalf("got %d layout notifications", calls)
	}
}
