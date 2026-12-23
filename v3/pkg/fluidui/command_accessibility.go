package fluidui

import "sort"

func commandAccessibilityKey(id string) string { return "item:" + id }

func (ui *UI) commandAccessibilityParts(w *Widget) []semanticPart {
	ui.refreshCommand(w, false)
	c := w.Command
	local := Rect{Y: commandInputHeight * commandScale(w), W: w.Bounds.W, H: commandListHeight(w)}
	view, ok := ui.PartBounds(w.ID, local)
	if !ok || local.W <= 0 || local.H <= 0 {
		return nil
	}
	parts := []semanticPart{{AccessibilityChild: AccessibilityChild{Key: "results", Node: AccessibilityNode{Role: AccessibilityList, Bounds: view, SelectionRequired: c.Selected != "", SetSize: len(c.visible)}}}}
	// Rows include group headings and separators. Binary search their painted
	// positions; retain one neighbour on either side and expose paging actions.
	start := sort.Search(len(c.rows), func(i int) bool { return c.rows[i].y+c.rows[i].height > c.scrollY })
	end := sort.Search(len(c.rows), func(i int) bool { return c.rows[i].y >= c.scrollY+local.H })
	start, end = max(0, start-1), min(len(c.rows), end+1)
	counts := commandAccessibilityCounts(c, start, end)
	position := 0
	for _, row := range c.rows[:start] {
		if row.item >= 0 {
			position++
		}
	}
	if start > 0 {
		parts = append(parts, ui.commandAccessibilityPage(w, "previous", ui.Locale().Text("previous-items"), start, -1, view))
	}
	for _, row := range c.rows[start:end] {
		if row.item >= 0 {
			position++
			if id := c.Items[row.item].ID; id == "" || counts[id] != 1 {
				continue
			}
		}
		if row.item == -2 {
			continue
		}
		parts = append(parts, ui.commandAccessibilityRow(w, row, position, view))
	}
	if end < len(c.rows) {
		parts = append(parts, ui.commandAccessibilityPage(w, "next", ui.Locale().Text("next-items"), end-1, 1, view))
	}
	if len(c.visible) == 0 {
		parts = append(parts, semanticPart{AccessibilityChild: AccessibilityChild{Key: "empty", ParentKey: "results", Node: AccessibilityNode{Role: AccessibilityText, Name: c.EmptyText, Bounds: view}}})
	}
	return parts
}

// Only candidate IDs consume storage; duplicate public IDs cannot name a target.
func commandAccessibilityCounts(c *CommandOptions, start, end int) map[string]int {
	counts := make(map[string]int, end-start)
	for _, row := range c.rows[start:end] {
		if row.item >= 0 {
			counts[c.Items[row.item].ID] = 0
		}
	}
	for _, item := range c.Items {
		if _, ok := counts[item.ID]; ok {
			counts[item.ID]++
		}
	}
	return counts
}

func (ui *UI) commandAccessibilityRow(w *Widget, row commandRow, position int, view Rect) semanticPart {
	c := w.Command
	box := Rect{Y: commandInputHeight*commandScale(w) + row.y - c.scrollY, W: w.Bounds.W, H: row.height}
	if row.group >= 0 {
		box.X, box.W = 4, max(0, box.W-8)
	}
	bounds, _ := ui.PartBounds(w.ID, box)
	if row.item == -1 {
		return semanticPart{AccessibilityChild: AccessibilityChild{Key: "heading:" + c.Groups[row.group].ID, ParentKey: "results", Node: AccessibilityNode{Role: AccessibilityText, Name: c.Groups[row.group].Heading, Bounds: bounds, VisibleBounds: view}}}
	}
	item := c.Items[row.item]
	n := AccessibilityNode{Role: AccessibilityListItem, Name: item.Text, Description: item.Shortcut, Bounds: bounds, VisibleBounds: view, Disabled: item.Disabled, Selected: accessibilityBoolean(c.Selected == item.ID), PositionInSet: position, SetSize: len(c.visible)}
	if ui.available(w) && !item.Disabled {
		n.Actions = AccessibilityActivate | AccessibilitySelect | AccessibilityScrollIntoView
		if ui.commandAccessibilityInput(w) != nil {
			n.Actions |= AccessibilityFocus
		}
	}
	return semanticPart{AccessibilityChild{Key: commandAccessibilityKey(item.ID), ParentKey: "results", Node: n}, func(r AccessibilityRequest) bool { return ui.performCommandAccessibility(w, item.ID, r.Action) }}
}

func (ui *UI) commandAccessibilityPage(w *Widget, key, name string, edge, direction int, view Rect) semanticPart {
	bounds := Rect{view.X, view.Y, view.W, 1}
	if direction > 0 {
		bounds.Y += max(0, view.H-1)
	}
	n := AccessibilityNode{Role: AccessibilityButton, Name: name, Bounds: bounds, Actions: AccessibilityActivate | AccessibilityScrollIntoView}
	return semanticPart{AccessibilityChild{Key: key, ParentKey: "results", Node: n}, func(AccessibilityRequest) bool {
		ui.refreshCommand(w, false)
		for i := edge + direction; i >= 0 && i < len(w.Command.rows); i += direction {
			row := w.Command.rows[i]
			if row.item >= 0 {
				ui.revealCommandItem(w, w.Command.Items[row.item].ID)
				return true
			}
		}
		return false
	}}
}

func (ui *UI) commandAccessibleItem(w *Widget, id string) bool {
	if ui.byID[w.ID] != w || w.Command == nil || !ui.available(w) {
		return false
	}
	ui.refreshCommand(w, false)
	count, enabled := 0, false
	for _, index := range w.Command.visible {
		item := w.Command.Items[index]
		if item.ID == id {
			count++
			enabled = !item.Disabled
		}
	}
	return count == 1 && enabled
}

func (ui *UI) commandAccessibilityInput(w *Widget) *Widget {
	input := ui.byID[w.ID+"::input"]
	if input == nil || !ui.accessibilityVisible(input) || !ui.tabStop(input) {
		return nil
	}
	if role := accessibilityRole(input); role == "" || role == AccessibilityPresentation {
		return nil
	}
	return input
}

func (ui *UI) performCommandAccessibility(w *Widget, id string, action AccessibilityAction) bool {
	if !ui.commandAccessibleItem(w, id) {
		return false
	}
	if action == AccessibilityScrollIntoView {
		ui.revealCommandItem(w, id)
		ui.scrollIntoView(w)
		return true
	}
	if action == AccessibilityFocus {
		input := ui.commandAccessibilityInput(w)
		if input == nil || !ui.FocusWidget(input.ID) || ui.byID[input.ID] != input || !ui.commandAccessibleItem(w, id) {
			return false
		}
	}
	ui.selectCommandItem(w, id, true)
	if action == AccessibilityActivate {
		return ui.commitCommand(w, id)
	}
	if !ui.commandAccessibleItem(w, id) || w.Command.Selected != id {
		return false
	}
	if action == AccessibilityFocus {
		input := ui.commandAccessibilityInput(w)
		return input != nil && ui.focused == input.ID
	}
	return true
}
