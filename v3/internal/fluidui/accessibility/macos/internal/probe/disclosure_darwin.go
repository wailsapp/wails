//go:build darwin && !ios

package main

import (
	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/internal/fluidui/accessibility/macos"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func checkDisclosure(window objc.ID) {
	view := objc.Send[objc.ID](window, sel("contentView"))
	a, err := macos.New(uintptr(view))
	must(err)
	defer a.Close()
	app := fluidui.NewUI()
	owner := &fluidui.Widget{ID: "details", Kind: fluidui.CollapsibleKind, Bounds: fluidui.Rect{W: 300, H: 200}}
	must(app.Add(owner))
	trigger := &fluidui.Widget{ID: "trigger", Parent: owner.ID, Kind: fluidui.ButtonKind, Text: "Details", Trigger: owner.ID, Bounds: fluidui.Rect{W: 150, H: 36}}
	must(app.Add(trigger))
	must(app.Add(&fluidui.Widget{ID: "body", Parent: owner.ID, Kind: fluidui.CollapsibleContentKind, Bounds: fluidui.Rect{Y: 40, W: 250, H: 100}}))
	must(app.Add(&fluidui.Widget{ID: "inside", Parent: "body", Kind: fluidui.ButtonKind, Text: "Inside", Bounds: fluidui.Rect{W: 100, H: 36}}))
	must(a.Publish(app.AccessibilityTree()))
	group := child(view, 0)
	native := child(group, 0)
	check(text(native, "accessibilityRole") == "AXDisclosureTriangle", "disclosure role missing")
	check(!objc.Send[bool](native, sel("isAccessibilityExpanded")), "closed disclosure marked expanded")
	check(objc.Send[bool](native, sel("isAccessibilitySelectorAllowed:"), sel("isAccessibilityExpanded")), "expanded getter unavailable")
	check(objc.Send[bool](native, sel("isAccessibilitySelectorAllowed:"), sel("setAccessibilityExpanded:")), "expansion setter unavailable")
	check(!objc.Send[bool](native, sel("isAccessibilitySelectorAllowed:"), sel("isAccessibilityDisclosed")), "non-tree control advertises outline getter")
	check(!objc.Send[bool](native, sel("isAccessibilitySelectorAllowed:"), sel("setAccessibilityDisclosed:")), "non-tree control advertises outline setter")
	check(objc.Send[bool](native, sel("accessibilityPerformPress")), "disclosure press refused")
	check(a.DrainActions(app) == 1 && owner.Open, "press did not expand Go content")
	must(a.Publish(app.AccessibilityTree()))
	check(child(group, 0) == native && objc.Send[bool](native, sel("isAccessibilityExpanded")), "expansion lost state/identity")
	check(objc.Send[bool](objc.Send[objc.ID](native, sel("accessibilityValue")), sel("boolValue")), "expanded numeric value missing")
	inside := child(child(group, 1), 0)
	objc.Send[struct{}](inside, sel("setAccessibilityFocused:"), true)
	check(a.DrainActions(app) == 1, "child focus refused")
	check(objc.Send[bool](native, sel("accessibilityPerformPress")), "collapse refused")
	check(a.DrainActions(app) == 1 && !owner.Open, "collapse did not reach Go")
	must(a.Publish(app.AccessibilityTree()))
	check(objc.Send[uintptr](objc.Send[objc.ID](group, sel("accessibilityChildren")), sel("count")) == 1, "collapsed native descendants remain")
	check(!objc.Send[bool](native, sel("isAccessibilityExpanded")), "collapsed native state stale")
	focused, err := a.FocusedElement()
	must(err)
	check(focused == uintptr(native), "collapse did not restore native focus")
	trigger.Disabled = true
	must(a.Publish(app.AccessibilityTree()))
	check(!objc.Send[bool](native, sel("accessibilityPerformPress")), "disabled disclosure acted")
	trigger.Trigger = ""
	must(a.Publish(app.AccessibilityTree()))
	check(text(native, "accessibilityRole") == "AXButton", "stale native disclosure role")
	check(!objc.Send[bool](native, sel("isAccessibilitySelectorAllowed:"), sel("isAccessibilityExpanded")), "ordinary button exposes expanded state")
	check(objc.Send[objc.ID](native, sel("accessibilityValue")) == 0, "ordinary button retained disclosure value")
}
