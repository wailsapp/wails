//go:build darwin && !ios

// This executable validates real AppKit objects on the initial OS thread.
package main

import (
	"fmt"
	"os"
	"runtime"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/internal/fluidui/accessibility/macos"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func init() { runtime.LockOSThread() }

type point struct{ X, Y float64 }
type size struct{ W, H float64 }
type rect struct {
	Origin point
	Size   size
}

var sel = objc.RegisterName

func check(ok bool, message string) {
	if !ok {
		panic(message)
	}
}
func must(err error) {
	if err != nil {
		panic(err)
	}
}
func child(parent objc.ID, index uintptr) objc.ID {
	return objc.Send[objc.ID](objc.Send[objc.ID](parent, sel("accessibilityChildren")), sel("objectAtIndex:"), index)
}
func text(id objc.ID, property string) string {
	return objc.Send[string](objc.Send[objc.ID](id, sel(property)), sel("UTF8String"))
}
func main() {
	_, err := purego.Dlopen("/System/Library/Frameworks/AppKit.framework/AppKit", purego.RTLD_LAZY|purego.RTLD_GLOBAL)
	must(err)
	pool := objc.Send[objc.ID](objc.ID(objc.GetClass("NSAutoreleasePool")), sel("new"))
	defer objc.Send[struct{}](pool, sel("drain"))
	objc.Send[objc.ID](objc.ID(objc.GetClass("NSApplication")), sel("sharedApplication"))
	window := objc.Send[objc.ID](objc.ID(objc.GetClass("NSWindow")), sel("alloc"))
	window = objc.Send[objc.ID](window, sel("initWithContentRect:styleMask:backing:defer:"), rect{point{100, 100}, size{400, 300}}, uintptr(15), uintptr(2), false)
	objc.Send[struct{}](window, sel("setReleasedWhenClosed:"), false)
	defer objc.Send[struct{}](window, sel("release"))
	view := objc.Send[objc.ID](window, sel("contentView"))
	if os.Getenv("FLUIDUI_COMMAND_PROBE_ONLY") == "1" {
		checkCommandAdapter(window)
		fmt.Println("PASS: command NSAccessibility hierarchy, selection, search focus, invocation and stale providers")
		return
	}
	checkUnignoredParent(window)
	checkVirtualList(window)
	checkOutlineContent(window)
	checkOutline(window)
	checkEmbeddedDialog(window)
	a, err := macos.New(uintptr(view))
	must(err)
	defer a.Close()
	app := fluidui.NewUI()
	must(app.Add(&fluidui.Widget{ID: "group", Kind: fluidui.FlexKind, Text: "Player", Bounds: fluidui.Rect{X: 10, Y: 20, W: 200, H: 100}}))
	button := &fluidui.Widget{ID: "play", Parent: "group", Kind: fluidui.ButtonKind, Text: "Play", Bounds: fluidui.Rect{X: 30, Y: 40, W: 80, H: 30}}
	must(app.Add(button))
	slider := &fluidui.Widget{ID: "volume", Kind: fluidui.SliderKind, Text: "Volume", Bounds: fluidui.Rect{X: 10, Y: 150, W: 200, H: 30}, Max: 100, Step: 5, Value: 50}
	must(app.Add(slider))
	must(a.Publish(app.AccessibilityTree()))
	focus, err := a.FocusedElement()
	must(err)
	check(focus == 0, "unfocused snapshot returned focus")
	group, rangeNode := child(view, 0), child(view, 1)
	nativeButton := child(group, 0)
	check(text(group, "accessibilityLabel") == "Player", "group label")
	check(objc.Send[bool](nativeButton, sel("isAccessibilityElement")), "native button is ignored")
	check(text(nativeButton, "accessibilityRole") == "AXButton" && text(nativeButton, "accessibilityLabel") == "Play", "button role/name")
	check(objc.Send[objc.ID](nativeButton, sel("accessibilityParent")) == group, "parent relationship")
	check(objc.Send[objc.ID](nativeButton, sel("accessibilityWindow")) == window, "native control is missing window context")
	check(objc.Send[objc.ID](nativeButton, sel("accessibilityTopLevelUIElement")) == window, "native control is missing top-level context")
	check(objc.Send[rect](nativeButton, sel("accessibilityFrameInParentSpace")) == (rect{point{30, 30}, size{80, 30}}), "nested parent-space bounds")
	expectedWindowRect := objc.Send[rect](view, sel("convertRect:toView:"), rect{point{40, 210}, size{80, 30}}, objc.ID(0))
	expectedScreenRect := objc.Send[rect](window, sel("convertRectToScreen:"), expectedWindowRect)
	actualScreenRect := objc.Send[rect](nativeButton, sel("accessibilityFrame"))
	check(actualScreenRect == expectedScreenRect, fmt.Sprintf("screen bounds: got %+v want %+v", actualScreenRect, expectedScreenRect))

	check(objc.Send[float64](objc.Send[objc.ID](rangeNode, sel("accessibilityValue")), sel("doubleValue")) == 50, "slider value")
	check(!objc.Send[bool](rangeNode, sel("isAccessibilitySelectorAllowed:"), sel("accessibilityPerformPress")), "slider advertises press")
	calls := 0
	button.OnEvent = func(e fluidui.Event) {
		if e.Type == fluidui.Click {
			calls++
		}
	}
	check(objc.Send[bool](nativeButton, sel("accessibilityPerformPress")), "native press refused")
	check(calls == 0, "callback invoked UI directly")
	check(a.DrainActions(app) == 1 && calls == 1, "press did not drain")
	check(objc.Send[bool](rangeNode, sel("accessibilityPerformIncrement")), "increment refused")
	check(a.DrainActions(app) == 1 && slider.Value == 55, "increment did not update Go control")
	must(a.Publish(app.AccessibilityTree()))
	check(child(child(view, 0), 0) == nativeButton, "stable native identity lost")
	ordered := app.AccessibilityTree()
	must(a.Publish([]fluidui.AccessibilityNode{ordered[2], ordered[0], ordered[1]}))
	check(child(view, 0) == rangeNode && child(child(view, 1), 0) == nativeButton, "native reorder lost identity or hierarchy")
	must(a.Publish(ordered))

	checkIncrementalPublication(a, view, group, nativeButton, ordered)
	checkFocusAndMovement(a, app, nativeButton, window)
	invalid := app.AccessibilityTree()
	invalid[0].Parent = invalid[0].ID
	check(a.Publish(invalid) != nil && child(child(view, 0), 0) == nativeButton, "invalid publication changed native tree")
	threadResult := make(chan error, 1)
	snapshot := app.AccessibilityTree()
	go func() { threadResult <- a.Publish(snapshot) }()
	check(<-threadResult == macos.ErrMainThread, "worker publication was accepted")

	check(objc.Send[float64](objc.Send[objc.ID](rangeNode, sel("accessibilityValue")), sel("doubleValue")) == 55, "updated native value")
	checkValueDescription(a, app, slider, rangeNode)
	button.Disabled = true
	must(a.Publish(app.AccessibilityTree()))
	check(!objc.Send[bool](nativeButton, sel("isAccessibilityEnabled")) && !objc.Send[bool](nativeButton, sel("accessibilityPerformPress")), "disabled action accepted")
	focus, err = a.FocusedElement()
	must(err)
	check(focus == 0, "disabled focus exposed")
	button.Disabled = false
	must(a.Publish(app.AccessibilityTree()))
	check(objc.Send[bool](nativeButton, sel("accessibilityPerformPress")), "queued stale setup")
	must(app.Remove(button.ID))
	check(a.DrainActions(app) == 0 && calls == 1, "stale action reached removed widget")
	objc.Send[objc.ID](nativeButton, sel("retain"))
	defer objc.Send[struct{}](nativeButton, sel("release"))
	must(a.Publish(app.AccessibilityTree()))
	check(!objc.Send[bool](nativeButton, sel("accessibilityPerformPress")), "retired native object still actionable")
	check(objc.Send[objc.ID](nativeButton, sel("accessibilityWindow")) == 0, "retired element retained window context")
	check(objc.Send[objc.ID](nativeButton, sel("accessibilityTopLevelUIElement")) == 0, "retired element retained top-level context")
	focus, err = a.FocusedElement()
	must(err)
	check(focus == 0, "removed focus exposed")
	must(a.Close())
	focus, err = a.FocusedElement()
	check(focus == 0 && err == macos.ErrClosed, "closed focus query accepted")
	must(a.Close())
	check(objc.Send[uintptr](objc.Send[objc.ID](view, sel("accessibilityChildren")), sel("count")) == 0, "close left native children")
	checkClippedHit(window)
	checkFlippedView(window)
	checkDisclosure(window)
	checkText(window)
	fmt.Println("PASS: native hierarchy, bounds, labels, values, queued actions, stable identity, disabled/stale actions and cleanup")
}

func checkFlippedView(window objc.ID) {
	class, err := objc.RegisterClass("FluidUIAccessibilityProbeFlippedView", objc.GetClass("NSView"), nil, nil, []objc.MethodDef{{Cmd: sel("isFlipped"), Fn: func(objc.ID, objc.SEL) bool { return true }}})
	must(err)
	view := objc.Send[objc.ID](objc.ID(class), sel("alloc"))
	view = objc.Send[objc.ID](view, sel("initWithFrame:"), rect{Size: size{400, 300}})
	defer objc.Send[struct{}](view, sel("release"))
	objc.Send[struct{}](window, sel("setContentView:"), view)
	a, err := macos.New(uintptr(view))
	must(err)
	defer a.Close()
	nodes := []fluidui.AccessibilityNode{{ID: 91, Role: fluidui.AccessibilityButton, Name: "Flipped", Bounds: fluidui.Rect{X: 30, Y: 40, W: 80, H: 30}, VisibleBounds: fluidui.Rect{X: 30, Y: 40, W: 80, H: 30}}}
	must(a.Publish(nodes))
	native := child(view, 0)
	checkHit(view, 40, 50, native)
	expected := objc.Send[rect](view, sel("convertRect:toView:"), rect{point{30, 40}, size{80, 30}}, objc.ID(0))
	expected = objc.Send[rect](window, sel("convertRectToScreen:"), expected)
	check(objc.Send[rect](native, sel("accessibilityFrame")) == expected, fmt.Sprintf("flipped-view screen bounds: got %+v want %+v", objc.Send[rect](native, sel("accessibilityFrame")), expected))
	objc.Send[struct{}](view, sel("setFrameSize:"), size{400, 400})
	must(a.Publish(nodes))
	resized := objc.Send[rect](view, sel("convertRect:toView:"), rect{point{30, 40}, size{80, 30}}, objc.ID(0))
	resized = objc.Send[rect](window, sel("convertRectToScreen:"), resized)
	check(objc.Send[rect](native, sel("accessibilityFrame")) == resized, "host resize left stale screen bounds")
	checkHit(view, 40, 50, native)
	_, err = macos.New(uintptr(view))
	check(err != nil, "duplicate adapter accepted")
}

func checkFocusAndMovement(a *macos.Adapter, app *fluidui.UI, nativeButton, window objc.ID) {
	objc.Send[struct{}](nativeButton, sel("setAccessibilityFocused:"), true)
	check(a.DrainActions(app) == 1, "focus request did not drain")
	must(a.Publish(app.AccessibilityTree()))
	check(objc.Send[bool](nativeButton, sel("isAccessibilityFocused")), "native focus state not published")
	focus, err := a.FocusedElement()
	must(err)
	check(focus == uintptr(nativeButton), "focused descendant missing")
	threadResult := make(chan error, 1)
	go func() { _, err := a.FocusedElement(); threadResult <- err }()
	check(<-threadResult == macos.ErrMainThread, "worker focus query accepted")
	oldFrame := objc.Send[rect](nativeButton, sel("accessibilityFrame"))
	frame := objc.Send[rect](window, sel("frame"))
	objc.Send[struct{}](window, sel("setFrameOrigin:"), point{frame.Origin.X + 25, frame.Origin.Y + 35})
	movedFrame := objc.Send[rect](nativeButton, sel("accessibilityFrame"))
	check(movedFrame.Origin.X == oldFrame.Origin.X+25 && movedFrame.Origin.Y == oldFrame.Origin.Y+35, "window movement left stale screen bounds")
}

func checkClippedHit(window objc.ID) {
	view := objc.Send[objc.ID](window, sel("contentView"))
	a, err := macos.New(uintptr(view))
	must(err)
	defer a.Close()
	nodes := []fluidui.AccessibilityNode{
		{ID: 101, Role: fluidui.AccessibilityGroup, Bounds: fluidui.Rect{W: 100, H: 100}, VisibleBounds: fluidui.Rect{W: 100, H: 100}},
		{ID: 102, Parent: 101, Role: fluidui.AccessibilityButton, Name: "Clipped", Bounds: fluidui.Rect{X: 20, Y: 20, W: 100, H: 40}, VisibleBounds: fluidui.Rect{X: 20, Y: 20, W: 30, H: 40}},
	}
	must(a.Publish(nodes))
	group, button := child(view, 0), child(child(view, 0), 0)
	checkHit(view, 30, 40, button)
	checkHit(view, 90, 40, group)
	nodes[1].Disabled = true
	must(a.Publish(nodes))
	checkHit(view, 30, 40, button) // Disabled controls remain discoverable.
	nodes[1].Offscreen = true
	must(a.Publish(nodes))
	checkHit(view, 30, 40, group)
	nodes[1].Offscreen = false
	nodes[1].VisibleBounds = fluidui.Rect{}
	must(a.Publish(nodes))
	checkHit(view, 30, 40, group)
	nodes[1].VisibleBounds = nodes[1].Bounds
	must(a.Publish(nodes))
	checkHit(view, 90, 40, button)
	frame := objc.Send[rect](window, sel("frame"))
	objc.Send[struct{}](window, sel("setFrameOrigin:"), point{frame.Origin.X + 15, frame.Origin.Y + 25})
	checkHit(view, 90, 40, button)
	// Equal-position siblings resolve from last to first in semantic child order.
	nodes = append(nodes, fluidui.AccessibilityNode{ID: 103, Parent: 101, Role: fluidui.AccessibilityButton, Bounds: nodes[1].Bounds, VisibleBounds: nodes[1].VisibleBounds})
	must(a.Publish(nodes))
	checkHit(view, 30, 40, child(group, 1))
	must(a.Publish(nodes[:1]))
	checkHit(view, 30, 40, group)
}

func checkHit(view objc.ID, x, y float64, want objc.ID) {
	b := objc.Send[rect](view, sel("bounds"))
	local := point{x + b.Origin.X, y + b.Origin.Y}
	if !objc.Send[bool](view, sel("isFlipped")) {
		local.Y = b.Origin.Y + b.Size.H - y
	}
	window := objc.Send[objc.ID](view, sel("window"))
	screen := objc.Send[rect](window, sel("convertRectToScreen:"), objc.Send[rect](view, sel("convertRect:toView:"), rect{Origin: local, Size: size{1, 1}}, objc.ID(0)))
	hit := objc.Send[objc.ID](view, sel("accessibilityHitTest:"), screen.Origin)
	check(hit == want, fmt.Sprintf("hit at (%g,%g): got %x want %x", x, y, hit, want))
}

func checkValueDescription(a *macos.Adapter, app *fluidui.UI, slider *fluidui.Widget, native objc.ID) {
	check(objc.Send[objc.ID](native, sel("accessibilityValueDescription")) == 0, "default description must be nil")
	slider.Accessibility = &fluidui.AccessibilityOptions{FormatValue: func(v float64) string { return fmt.Sprintf("%g percent", v) }}
	must(a.Publish(app.AccessibilityTree()))
	check(text(native, "accessibilityValueDescription") == "55 percent", "formatted value not published")
	check(objc.Send[bool](native, sel("accessibilityPerformDecrement")), "formatted slider decrement refused")
	check(a.DrainActions(app) == 1 && slider.Value == 50, "formatted slider action lost numeric value")
	must(a.Publish(app.AccessibilityTree()))
	check(text(native, "accessibilityValueDescription") == "50 percent", "formatted value did not update")
	slider.Accessibility.FormatValue = func(float64) string { return "Half volume" }
	must(a.Publish(app.AccessibilityTree()))
	check(text(native, "accessibilityValueDescription") == "Half volume", "text-only update not published")
	slider.Accessibility.FormatValue = nil
	must(a.Publish(app.AccessibilityTree()))
	check(objc.Send[objc.ID](native, sel("accessibilityValueDescription")) == 0, "removed formatter left native description")
	check(objc.Send[float64](objc.Send[objc.ID](native, sel("accessibilityValue")), sel("doubleValue")) == 50, "description overwrote numeric value")
	slider.Accessibility.FormatValue = func(float64) string { return "stale" }
	must(a.Publish(app.AccessibilityTree()))
	slider.Kind = fluidui.ButtonKind
	must(a.Publish(app.AccessibilityTree()))
	check(objc.Send[objc.ID](native, sel("accessibilityValueDescription")) == 0, "role change retained stale description")
}

// Exercise the same native objects across scrolling, resizing and reparenting.
func checkIncrementalPublication(a *macos.Adapter, view, group, button objc.ID, original []fluidui.AccessibilityNode) {
	nodes := append([]fluidui.AccessibilityNode(nil), original...)
	local := objc.Send[rect](button, sel("accessibilityFrameInParentSpace"))
	screen := objc.Send[rect](button, sel("accessibilityFrame"))
	nodes[0].Bounds.Y += 15
	nodes[1].Bounds.Y += 15
	must(a.Publish(nodes))
	check(objc.Send[rect](button, sel("accessibilityFrameInParentSpace")) == local, "scroll changed relative frame")
	check(objc.Send[rect](button, sel("accessibilityFrame")).Origin.Y == screen.Origin.Y-15, "ancestor scroll did not move child")
	nodes[0].Bounds.H += 21
	nodes[1].Name = "Resume"
	nodes[1].Description = "Continue playback"
	must(a.Publish(nodes))
	check(objc.Send[rect](button, sel("accessibilityFrameInParentSpace")).Origin.Y == local.Origin.Y+21, "parent resize left stale child frame")
	check(text(button, "accessibilityLabel") == "Resume" && text(button, "accessibilityHelp") == "Continue playback", "updated strings missing")
	nodes[1].Parent = 0
	must(a.Publish(nodes))
	check(arrayCount(group, "accessibilityChildren") == 0 && child(view, 1) == button, "reparent retained old children")
	must(a.Publish(original))
	check(child(group, 0) == button && text(button, "accessibilityLabel") == "Play", "restoring snapshot lost button")
}
