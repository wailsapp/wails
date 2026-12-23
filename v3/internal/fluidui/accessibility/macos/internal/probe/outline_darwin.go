//go:build darwin && !ios

package main

import (
	"slices"

	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/internal/fluidui/accessibility/macos"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func checkOutline(window objc.ID) {
	view := objc.Send[objc.ID](window, sel("contentView"))
	a, err := macos.New(uintptr(view))
	must(err)
	defer a.Close()
	app := fluidui.NewUI()
	app.Viewport = fluidui.Rect{W: 400, H: 400}
	tree, err := app.AddTreeView(fluidui.TreeViewOptions{ID: "outline", Bounds: fluidui.Rect{W: 300, H: 300}, Expanded: []string{"a", "b"}, Nodes: []fluidui.TreeNode{
		{ID: "a", Text: "A"}, {ID: "b", Parent: "a", Text: "B"}, {ID: "c", Parent: "b", Text: "C"}, {ID: "d", Parent: "a", Text: "D"}, {ID: "e", Text: "E"},
	}})
	must(err)
	must(a.Publish(app.AccessibilityTree()))
	outline := child(view, 0)
	root, branch, leaf, sibling := child(outline, 0), child(outline, 1), child(outline, 2), child(outline, 3)
	check(text(root, "accessibilitySubrole") == "AXOutlineRow", "outline row subrole missing")
	check(objc.Send[uintptr](outline, sel("accessibilityRowCount")) == 5, "outline logical row count missing")
	check(objc.Send[uintptr](leaf, sel("accessibilityIndex")) == 2, "outline uses sibling position as global row index")
	check(objc.Send[uintptr](leaf, sel("accessibilityDisclosureLevel")) == 2, "outline indentation missing")
	check(objc.Send[bool](root, sel("isAccessibilityDisclosed")), "expanded outline row is not disclosed")
	check(!objc.Send[bool](leaf, sel("isAccessibilityDisclosed")), "leaf row is disclosed")
	check(objc.Send[objc.ID](root, sel("accessibilityDisclosedByRow")) == 0, "top-level row has disclosure parent")
	check(objc.Send[objc.ID](leaf, sel("accessibilityDisclosedByRow")) == branch, "nested row missing disclosure parent")
	disclosed := objc.Send[objc.ID](root, sel("accessibilityDisclosedRows"))
	check(objc.Send[uintptr](disclosed, sel("count")) == 2, "outline root missing immediate disclosed rows")
	check(objc.Send[objc.ID](disclosed, sel("objectAtIndex:"), uintptr(0)) == branch && objc.Send[objc.ID](disclosed, sel("objectAtIndex:"), uintptr(1)) == sibling, "outline disclosure includes grandchild or wrong sibling")
	objc.Send[objc.ID](leaf, sel("retain"))
	defer objc.Send[struct{}](leaf, sel("release"))
	check(objc.Send[bool](branch, sel("isAccessibilitySelectorAllowed:"), sel("setAccessibilityDisclosed:")), "outline disclosure setter unavailable")
	objc.Send[struct{}](branch, sel("setAccessibilityDisclosed:"), false)
	check(a.DrainActions(app) == 1, "outline collapse did not reach model")
	must(a.Publish(app.AccessibilityTree()))
	check(!slices.Contains(tree.State().Expanded, "b"), "outline setter did not collapse branch")
	check(!objc.Send[bool](branch, sel("isAccessibilityDisclosed")), "collapsed outline row reports disclosed")
	check(objc.Send[uintptr](outline, sel("accessibilityRowCount")) == 4, "collapsed outline count is stale")
	check(objc.Send[uintptr](objc.Send[objc.ID](branch, sel("accessibilityDisclosedRows")), sel("count")) == 0, "collapsed branch retains disclosed rows")
	check(objc.Send[objc.ID](leaf, sel("accessibilityDisclosedByRow")) == 0, "retired outline row retains parent")
	objc.Send[struct{}](branch, sel("setAccessibilityDisclosed:"), true)
	check(a.DrainActions(app) == 1, "outline expand did not reach model")
	must(a.Publish(app.AccessibilityTree()))
	check(slices.Contains(tree.State().Expanded, "b") && objc.Send[uintptr](outline, sel("accessibilityRowCount")) == 5, "outline failed to expand again")

	must(app.Add(&fluidui.Widget{ID: "outside", Kind: fluidui.ButtonKind, Text: "Outside", Bounds: fluidui.Rect{X: 310, W: 80, H: 30}}))
	must(app.Focus("outline"))
	app.KeyDown(fluidui.KeyHome, false)
	must(a.Publish(app.AccessibilityTree()))
	focused, err := a.FocusedElement()
	must(err)
	check(focused == uintptr(outline), "outline keyboard focus targets its active row")
	check(objc.Send[bool](outline, sel("isAccessibilityFocused")) && !objc.Send[bool](root, sel("isAccessibilityFocused")), "outline native focus getters disagree")
	check(!objc.Send[bool](root, sel("isAccessibilitySelectorAllowed:"), sel("setAccessibilityFocused:")) && objc.Send[bool](outline, sel("isAccessibilitySelectorAllowed:"), sel("setAccessibilityFocused:")), "outline focus setter ownership disagrees with getter")
	objc.Send[struct{}](root, sel("setAccessibilityFocused:"), true)
	check(a.DrainActions(app) == 0, "direct outline row focus setter queued a rejected native action")
	objc.Send[struct{}](outline, sel("setAccessibilityFocused:"), true)
	check(a.DrainActions(app) == 1, "outline container focus setter stopped accepting focus")
	cell := child(branch, 0)
	objc.Send[struct{}](cell, sel("setAccessibilitySelected:"), true)
	check(a.DrainActions(app) == 1 && tree.State().Selected == "b", "native outline cell selection did not delegate to row")
	app.KeyDown(fluidui.KeyHome, false)
	app.KeyDown(fluidui.KeyDown, false)
	must(a.Publish(app.AccessibilityTree()))
	focused, err = a.FocusedElement()
	must(err)
	check(focused == uintptr(outline) && tree.State().Selected == "b", "row navigation moved native keyboard focus or lost selection")
	check(objc.Send[bool](branch, sel("isAccessibilitySelected")) && !objc.Send[bool](branch, sel("isAccessibilityFocused")), "selected outline row takes native keyboard focus")
	must(app.Focus("outside"))
	must(a.Publish(app.AccessibilityTree()))
	focused, err = a.FocusedElement()
	must(err)
	check(focused == uintptr(child(view, 1)) && !objc.Send[bool](outline, sel("isAccessibilityFocused")), "leaving outline kept keyboard focus on its container")
	app.Blur()
	must(a.Publish(app.AccessibilityTree()))
	focused, err = a.FocusedElement()
	must(err)
	check(focused == 0, "blur retained native keyboard focus")
}
