//go:build darwin && !ios

package main

import (
	"github.com/ebitengine/purego/objc"
	"github.com/wailsapp/wails/v3/internal/fluidui/accessibility/macos"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func arrayItem(object objc.ID, method string, index uintptr) objc.ID {
	return objc.Send[objc.ID](objc.Send[objc.ID](object, sel(method)), sel("objectAtIndex:"), index)
}
func arrayCount(object objc.ID, method string) uintptr {
	return objc.Send[uintptr](objc.Send[objc.ID](object, sel(method)), sel("count"))
}
func checkOutlineContent(window objc.ID) {
	view := objc.Send[objc.ID](window, sel("contentView"))
	a, err := macos.New(uintptr(view))
	must(err)
	defer a.Close()
	nodes := []fluidui.AccessibilityNode{
		{ID: 900, Role: fluidui.AccessibilityTree, Name: "Document outline", RowCount: 10000, Actions: fluidui.AccessibilityFocus, Bounds: fluidui.Rect{X: 12, Y: 20, W: 300, H: 140}},
		{ID: 901, Parent: 900, Role: fluidui.AccessibilityTreeItem, Name: "Branch", RowIndex: 4998, Level: 2, Expanded: fluidui.AccessibilityFalse, Selected: fluidui.AccessibilityTrue, Actions: fluidui.AccessibilityFocus | fluidui.AccessibilitySelect, Bounds: fluidui.Rect{X: 12, Y: 20, W: 300, H: 30}},
		{ID: 902, Parent: 900, Role: fluidui.AccessibilityTreeItem, Name: "Next", RowIndex: 4999, Level: 2, Offscreen: true, Bounds: fluidui.Rect{X: 12, Y: 50, W: 300, H: 30}},
	}
	must(a.Publish(nodes))
	outline := child(view, 0)
	check(arrayCount(outline, "accessibilityColumns") == 1, "outline has no real text column")
	check(objc.Send[uintptr](outline, sel("accessibilityColumnCount")) == 1, "outline logical column count disagrees with actual column")
	column := arrayItem(outline, "accessibilityColumns", 0)
	row := child(outline, 0)
	cell := child(row, 0)
	label := child(cell, 0)
	check(text(column, "accessibilityRole") == "AXColumn" && text(cell, "accessibilityRole") == "AXGroup" && text(label, "accessibilityRole") == "AXStaticText", "outline content roles incorrect")
	check(arrayCount(outline, "accessibilityRows") == 2 && arrayCount(column, "accessibilityRows") == 2, "outline materialised unrealised rows")
	check(arrayItem(column, "accessibilityRows", 0) == cell, "column copied rather than referenced row cell")
	check(arrayCount(column, "accessibilityVisibleRows") == 1 && arrayItem(column, "accessibilityVisibleRows", 0) == cell, "column includes offscreen cell")
	check(objc.Send[objc.ID](cell, sel("accessibilityParent")) == row && objc.Send[objc.ID](label, sel("accessibilityParent")) == cell && objc.Send[objc.ID](column, sel("accessibilityParent")) == outline, "outline content parent ownership incorrect")
	check(arrayItem(column, "accessibilitySelectedRows", 0) == cell && objc.Send[bool](cell, sel("isAccessibilitySelected")), "column selection differs from semantic row")
	check(text(label, "accessibilityValue") == "Branch", "outline lost real text")
	check(!objc.Send[bool](label, sel("isAccessibilitySelectorAllowed:"), sel("setAccessibilityValue:")), "outline static text is writable")
	for _, object := range []objc.ID{column, cell, label} {
		objc.Send[objc.ID](object, sel("retain"))
		defer objc.Send[struct{}](object, sel("release"))
	}
	before := objc.Send[rect](label, sel("accessibilityFrame"))
	nodes[1].Name = "Renamed branch"
	nodes[1].Bounds.X += 10
	nodes[1].Selected = fluidui.AccessibilityFalse
	nodes[2].Selected = fluidui.AccessibilityTrue
	nodes[2].Offscreen = false
	must(a.Publish(nodes))
	check(arrayItem(outline, "accessibilityColumns", 0) == column && child(row, 0) == cell && child(cell, 0) == label, "stable outline content recreated")
	check(text(label, "accessibilityValue") == "Renamed branch" && !objc.Send[bool](cell, sel("isAccessibilitySelected")), "outline content update stale")
	after := objc.Send[rect](label, sel("accessibilityFrame"))
	check(after.Origin.X == before.Origin.X+10, "outline content frame failed to follow row")
	check(arrayCount(column, "accessibilityVisibleRows") == 2, "revealed outline cell missing")
	// Role changes reuse semantic IDs but must retire native presentation objects.
	nodes[0].Role = fluidui.AccessibilityGroup
	nodes[1].Role = fluidui.AccessibilityButton
	nodes[2].Role = fluidui.AccessibilityButton
	must(a.Publish(nodes))
	for _, object := range []objc.ID{column, cell, label} {
		check(!objc.Send[bool](object, sel("isAccessibilityElement")), "retired outline auxiliary still exposed")
		check(objc.Send[objc.ID](object, sel("accessibilityParent")) == 0 && objc.Send[objc.ID](object, sel("accessibilityWindow")) == 0 && objc.Send[objc.ID](object, sel("accessibilityTopLevelUIElement")) == 0, "retired outline auxiliary retained context")
		check(arrayCount(object, "accessibilityChildren") == 0 && arrayCount(object, "accessibilityRows") == 0, "retired outline auxiliary retained objects")
	}
	check(text(label, "accessibilityValue") == "", "retired text retained value")
	nodes[0].Role = fluidui.AccessibilityTree
	nodes[1].Role = fluidui.AccessibilityTreeItem
	nodes[2].Role = fluidui.AccessibilityTreeItem
	must(a.Publish(nodes))
	live := child(child(child(view, 0), 0), 0)
	objc.Send[objc.ID](live, sel("retain"))
	defer objc.Send[struct{}](live, sel("release"))
	must(a.Close())
	check(!objc.Send[bool](live, sel("isAccessibilityElement")) && objc.Send[objc.ID](live, sel("accessibilityParent")) == 0, "adapter close retained outline cell")
}
