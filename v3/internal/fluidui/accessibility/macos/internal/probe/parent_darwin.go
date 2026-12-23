//go:build darwin && !ios

package main

import (
	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/internal/fluidui/accessibility/macos"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func checkUnignoredParent(window objc.ID) {
	handle, err := purego.Dlopen("/System/Library/Frameworks/AppKit.framework/AppKit", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
	must(err)
	var ancestor func(objc.ID) objc.ID
	purego.RegisterLibFunc(&ancestor, handle, "NSAccessibilityUnignoredAncestor")
	content := objc.Send[objc.ID](window, sel("contentView"))
	for _, exposed := range []bool{false, true} {
		view := objc.Send[objc.ID](objc.ID(objc.GetClass("NSView")), sel("alloc"))
		view = objc.Send[objc.ID](view, sel("initWithFrame:"), rect{point{37, 51}, size{180, 140}})
		objc.Send[struct{}](content, sel("addSubview:"), view)
		origin := point{}
		if !exposed {
			origin = point{7, 11}
			objc.Send[struct{}](view, sel("setBoundsOrigin:"), origin)
		}
		objc.Send[struct{}](view, sel("setAccessibilityElement:"), exposed)
		if exposed {
			objc.Send[struct{}](view, sel("setAccessibilityRole:"), objc.Send[objc.ID](objc.ID(objc.GetClass("NSString")), sel("stringWithUTF8String:"), "AXGroup"))
		}
		a, err := macos.New(uintptr(view))
		must(err)
		must(a.Publish([]fluidui.AccessibilityNode{{ID: 900, Role: fluidui.AccessibilityButton, Name: "Offset control", Bounds: fluidui.Rect{X: 13, Y: 17, W: 80, H: 30}}}))
		element := child(view, 0)
		check(objc.Send[bool](view, sel("isAccessibilityElement")) == exposed, "host ignored-state setup failed")
		check(objc.Send[objc.ID](element, sel("accessibilityParent")) == ancestor(view), "root AX parent is ignored")
		local := objc.Send[rect](view, sel("convertRect:toView:"), rect{point{origin.X + 13, origin.Y + 93}, size{80, 30}}, objc.ID(0))
		want := objc.Send[rect](window, sel("convertRectToScreen:"), local)
		check(objc.Send[rect](element, sel("accessibilityFrame")) == want, "root AX screen frame changed when skipping ignored parent")
		a.Close()
		objc.Send[struct{}](view, sel("removeFromSuperview"))
		objc.Send[struct{}](view, sel("release"))
	}
}
