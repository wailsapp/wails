//go:build darwin && !ios

package main

import (
	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/internal/fluidui/accessibility/internal/commandfixture"
	"github.com/wailsapp/wails/v3/internal/fluidui/accessibility/macos"
)

func checkCommandAdapter(window objc.ID) {
	f, err := commandfixture.New()
	must(err)
	view := objc.Send[objc.ID](window, sel("contentView"))
	a, err := macos.New(uintptr(view))
	must(err)
	defer a.Close()
	publish := func() { must(a.Publish(f.UI.AccessibilityTree())) }
	publish()
	owner := child(view, 0)
	search, results := child(owner, 0), child(owner, 1)
	check(text(search, "accessibilityRole") == "AXTextField", "command search does not precede results")
	check(text(search, "accessibilityLabel") == "Search commands", "command search has no native accessible name")
	check(text(results, "accessibilityRole") == "AXList", "command results lack native list")
	save := child(results, 2) // File heading, Open, Save, disabled result.
	check(text(save, "accessibilityRole") == "AXRow" && text(save, "accessibilityLabel") == "Save file", "command result role/name")
	objc.Send[objc.ID](save, sel("retain"))
	defer objc.Send[struct{}](save, sel("release"))
	objc.Send[struct{}](save, sel("setAccessibilitySelected:"), true)
	check(len(f.Invoked) == 0 && a.DrainActions(f.UI) == 1 && f.Owner.Command.Selected == "save", "native selection did not defer to command")
	publish()
	check(objc.Send[bool](save, sel("isAccessibilitySelected")), "native result selection remained stale")
	objc.Send[struct{}](save, sel("setAccessibilityFocused:"), true)
	check(a.DrainActions(f.UI) == 1 && f.UI.Focused() == commandfixture.SearchID, "native result focus lost search editor")
	publish()
	focused, err := a.FocusedElement()
	must(err)
	check(focused == uintptr(search) && !objc.Send[bool](save, sel("isAccessibilityFocused")), "native focus forged a second focused row")
	check(objc.Send[bool](save, sel("accessibilityPerformPress")), "native command invoke refused")
	check(len(f.Invoked) == 0 && a.DrainActions(f.UI) == 1 && len(f.Invoked) == 1 && f.Invoked[0] == "save", "native command invoke was not deferred exactly once")
	check(objc.Send[bool](save, sel("accessibilityPerformPress")), "queue before filtering refused")
	must(f.UI.SetCommandQuery("commands", "Open"))
	check(a.DrainActions(f.UI) == 0 && len(f.Invoked) == 1, "filtered result accepted queued native invocation")
	publish()
	check(!objc.Send[bool](save, sel("accessibilityPerformPress")), "retired command result remained callable")
	must(f.UI.SetCommandQuery("commands", ""))
	publish()
	results = child(child(view, 0), 1)
	check(child(results, 2) != save, "filter restoration resurrected retired native object")
	locked := child(results, 3)
	check(!objc.Send[bool](locked, sel("isAccessibilityEnabled")) && !objc.Send[bool](locked, sel("accessibilityPerformPress")), "disabled command result accepted native invocation")
}
