//go:build darwin && !ios

package main

import (
	"fmt"
	"log"

	"github.com/ebitengine/purego/objc"
	demo "github.com/wailsapp/wails/v3/internal/fluidui/examples/accessibility"
	"github.com/wailsapp/wails/v3/internal/fluidui/wailsui"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// This exercises in-process AppKit callbacks, not external VoiceOver discovery.
func checkNative(window *wailsui.Window, d *demo.Demo, frame int, checked *bool) error {
	if frame >= 28 {
		return checkDemoDisclosure(window, frame, checked)
	}
	if frame == 21 || frame == 26 {
		return checkScrollReveal(window, d, frame == 21)
	}
	if frame == 10 {
		var failure error
		application.InvokeSync(func() {
			view := objc.ID(uintptr(window.Native.NativeWindow())).Send(objc.RegisterName("contentView"))
			play := findNative(view, "Play preview", "AXButton")
			if play == 0 {
				failure = fmt.Errorf("native focus target missing")
				return
			}
			objc.Send[struct{}](play, objc.RegisterName("setAccessibilityFocused:"), true)
			for _, action := range []struct{ name, role, selector string }{
				{"Play preview", "AXButton", "accessibilityPerformPress"},
				{"Reduce background audio", "AXCheckBox", "accessibilityPerformPress"},
				{"Remember this setting", "AXCheckBox", "accessibilityPerformPress"},
				{"Output volume", "AXSlider", "accessibilityPerformIncrement"},
			} {
				element := findNative(view, action.name, action.role)
				if element == 0 || !objc.Send[bool](element, objc.RegisterName(action.selector)) {
					failure = fmt.Errorf("native action failed: %s", action.name)
					return
				}
			}
		})
		return failure
	}
	if frame != 20 {
		return nil
	}
	if err := checkActionResults(d); err != nil {
		return err
	}
	var failure error
	application.InvokeSync(func() {
		view := objc.ID(uintptr(window.Native.NativeWindow())).Send(objc.RegisterName("contentView"))
		volume := findNative(view, "Output volume", "AXSlider")
		description := volume.Send(objc.RegisterName("accessibilityValueDescription"))
		if objc.Send[string](description, objc.RegisterName("UTF8String")) != "55 percent" {
			failure = fmt.Errorf("native slider value description missing")
			return
		}
		focused := view.Send(objc.RegisterName("accessibilityFocusedUIElement"))
		target := findNative(view, "Play preview", "AXButton")
		frame := objc.Send[axRect](target, objc.RegisterName("accessibilityFrame"))
		hit := view.Send(objc.RegisterName("accessibilityHitTest:"), axPoint{frame.Origin.X + frame.Size.W/2, frame.Origin.Y + frame.Size.H/2})
		if hit != target {
			failure = fmt.Errorf("host hit test missed button: got %x want %x", hit, target)
			return
		}

		if focused != findNative(view, "Play preview", "AXButton") {
			failure = fmt.Errorf("host failed to expose focused descendant")
		}
	})
	if failure != nil {
		return failure
	}
	return nil
}

func checkScrollReveal(window *wailsui.Window, d *demo.Demo, request bool) error {
	for _, n := range d.UI.AccessibilityTree() {
		if n.WidgetID != "reveal" {
			continue
		}
		if request && !n.Offscreen {
			return fmt.Errorf("scroll target was not initially offscreen")
		}
		if !request && (n.Offscreen || !n.Focused || n.VisibleBounds != n.Bounds) {
			return fmt.Errorf("native focus did not reveal the whole target: %+v", n)
		}
		var failure error
		application.InvokeSync(func() {
			view := objc.ID(uintptr(window.Native.NativeWindow())).Send(objc.RegisterName("contentView"))
			target := findNative(view, "Test scroll reveal", "AXButton")
			if target == 0 {
				failure = fmt.Errorf("native scroll target missing")
				return
			}
			if request {
				objc.Send[struct{}](target, objc.RegisterName("setAccessibilityFocused:"), true)
				return
			}
			r := objc.Send[axRect](target, objc.RegisterName("accessibilityFrame"))
			hit := view.Send(objc.RegisterName("accessibilityHitTest:"), axPoint{r.Origin.X + r.Size.W/2, r.Origin.Y + r.Size.H/2})
			if hit != target || view.Send(objc.RegisterName("accessibilityFocusedUIElement")) != target {
				failure = fmt.Errorf("revealed native target failed focus or hit testing")
			}
		})
		return failure
	}
	return fmt.Errorf("semantic scroll target missing")
}

func checkActionResults(d *demo.Demo) error {
	if !d.Playing {
		return fmt.Errorf("native press did not reach demo")
	}
	var verified int
	for _, n := range d.UI.AccessibilityTree() {
		switch n.WidgetID {
		case "duck", "remember":
			if n.Checked != fluidui.AccessibilityTrue {
				return fmt.Errorf("%s was not checked", n.WidgetID)
			}
			verified++
		case "volume":
			if n.Range == nil || n.Range.Value != 55 || n.ValueText != "55 percent" {
				return fmt.Errorf("native increment did not reach slider")
			}
			verified++
		}
	}
	if verified != 3 {
		return fmt.Errorf("missing native action targets")
	}
	return nil
}

func findNative(parent objc.ID, name, role string) objc.ID {
	children := parent.Send(objc.RegisterName("accessibilityChildren"))
	for i, count := uint64(0), objc.Send[uint64](children, objc.RegisterName("count")); i < count; i++ {
		child := children.Send(objc.RegisterName("objectAtIndex:"), i)
		label := child.Send(objc.RegisterName("accessibilityLabel"))
		text := objc.Send[string](label, objc.RegisterName("UTF8String"))
		if text == name && objc.Send[string](child.Send(objc.RegisterName("accessibilityRole")), objc.RegisterName("UTF8String")) == role {
			return child
		}
		if found := findNative(child, name, role); found != 0 {
			return found
		}
	}
	return 0
}

type axPoint struct{ X, Y float64 }
type axSize struct{ W, H float64 }
type axRect struct {
	Origin axPoint
	Size   axSize
}

// Wails terminates the process during shutdown, so validate before it exits.
type shutdownCheck struct{ verify func() error }

func (s *shutdownCheck) ServiceShutdown() error {
	if s.verify != nil {
		if err := s.verify(); err != nil {
			log.Fatal(err)
		}
	}
	return nil
}
