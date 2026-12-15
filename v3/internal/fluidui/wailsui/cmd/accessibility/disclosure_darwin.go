//go:build darwin && !ios

package main

import (
	"fmt"

	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/internal/fluidui/wailsui"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// Space stages across publications: native callbacks enqueue actions for Go.
func checkDemoDisclosure(window *wailsui.Window, frame int, checked *bool) error {
	if frame != 28 && frame != 32 && frame != 36 && frame != 40 && frame != 44 {
		return nil
	}
	var failure error
	application.InvokeSync(func() {
		view := objc.ID(uintptr(window.Native.NativeWindow())).Send(objc.RegisterName("contentView"))
		trigger := findNative(view, "Advanced settings", "AXDisclosureTriangle")
		child := findNative(view, "Normalize preview audio", "AXCheckBox")
		expectOpen := frame == 32 || frame == 36 || frame == 44
		if trigger == 0 || objc.Send[bool](trigger, objc.RegisterName("isAccessibilityExpanded")) != expectOpen || (child != 0) != expectOpen {
			failure = fmt.Errorf("disclosure state/children incorrect at frame %d", frame)
			return
		}
		if (frame == 36 || frame == 44) && !objc.Send[bool](child.Send(objc.RegisterName("accessibilityValue")), objc.RegisterName("boolValue")) {
			failure = fmt.Errorf("nested checkbox value lost at frame %d", frame)
			return
		}
		target := trigger
		switch frame {
		case 28:
			objc.Send[struct{}](trigger, objc.RegisterName("setAccessibilityFocused:"), true)
		case 32:
			objc.Send[struct{}](child, objc.RegisterName("setAccessibilityFocused:"), true)
			target = child
		case 36, 40:
			focused := trigger
			if frame == 36 {
				focused = child
			}
			if view.Send(objc.RegisterName("accessibilityFocusedUIElement")) != focused {
				failure = fmt.Errorf("disclosure focus incorrect at frame %d", frame)
				return
			}
		case 44:
			*checked = true
			return
		}
		if !objc.Send[bool](target, objc.RegisterName("accessibilityPerformPress")) {
			failure = fmt.Errorf("disclosure action refused at frame %d", frame)
		}
	})
	return failure
}
