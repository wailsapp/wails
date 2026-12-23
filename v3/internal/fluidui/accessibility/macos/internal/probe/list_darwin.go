//go:build darwin && !ios

package main

import (
	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/internal/fluidui/accessibility/macos"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func checkVirtualList(window objc.ID) {
	view := objc.Send[objc.ID](window, sel("contentView"))
	a, err := macos.New(uintptr(view))
	must(err)
	defer a.Close()
	nodes := []fluidui.AccessibilityNode{
		{ID: 800, Role: fluidui.AccessibilityList, Name: "Virtual results", SetSize: 10000},
		{ID: 801, Parent: 800, Role: fluidui.AccessibilityListItem, Name: "Result 4999", PositionInSet: 4999, SetSize: 10000},
		{ID: 802, Parent: 800, Role: fluidui.AccessibilityListItem, Name: "Result 5000", PositionInSet: 5000, SetSize: 10000, Selected: fluidui.AccessibilityTrue},
		{ID: 803, Parent: 800, Role: fluidui.AccessibilityListItem, Name: "Result 5001", PositionInSet: 5001, SetSize: 10000},
	}
	must(a.Publish(nodes))
	list := child(view, 0)
	check(text(list, "accessibilityRole") == "AXList", "list role missing")
	check(objc.Send[uintptr](list, sel("accessibilityRowCount")) == 10000, "virtual list reports realised count instead of logical count")
	rows := objc.Send[objc.ID](list, sel("accessibilityRows"))
	check(objc.Send[uintptr](rows, sel("count")) == 3, "bounded realised list rows missing")
	first := objc.Send[objc.ID](rows, sel("objectAtIndex:"), uintptr(0))
	check(text(first, "accessibilityRole") == "AXRow", "list item is not a native row")
	check(objc.Send[uintptr](first, sel("accessibilityIndex")) == 4998, "virtual row index does not reflect logical position")
	selected := objc.Send[objc.ID](list, sel("accessibilitySelectedRows"))
	check(objc.Send[uintptr](selected, sel("count")) == 1, "selected list row missing")
	check(objc.Send[objc.ID](selected, sel("objectAtIndex:"), uintptr(0)) == child(list, 1), "selected row identity differs from child")
	for i := range nodes {
		nodes[i].SetSize = 9999
	}
	must(a.Publish(nodes))
	check(objc.Send[uintptr](list, sel("accessibilityRowCount")) == 9999, "logical count change was not published")
	check(child(list, 0) == first && objc.Send[uintptr](objc.Send[objc.ID](list, sel("accessibilityRows")), sel("count")) == 3, "count-only change recreated realised rows")
	nodes[2].Selected = fluidui.AccessibilityFalse
	nodes[3].Selected = fluidui.AccessibilityTrue
	must(a.Publish(nodes))
	selected = objc.Send[objc.ID](list, sel("accessibilitySelectedRows"))
	check(objc.Send[uintptr](selected, sel("count")) == 1 && objc.Send[objc.ID](selected, sel("objectAtIndex:"), uintptr(0)) == child(list, 2), "selection getter was stale after row change")
	must(a.Publish(nodes[:3]))
	check(objc.Send[uintptr](objc.Send[objc.ID](list, sel("accessibilitySelectedRows")), sel("count")) == 0, "retired selected row remained in selection")
}
