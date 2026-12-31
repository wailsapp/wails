package fluidui

import "fmt"

func (ui *UI) validateGroup(w *Widget) error {
	if w.Kind != AccordionKind && w.Kind != ToggleGroupKind && w.Multiple {
		return fmt.Errorf("%s groups allow one selected choice", w.Kind)
	}
	if w.Group == "" {
		return fmt.Errorf("%s requires a group ID", w.Kind)
	}
	if w.Choice == "" {
		w.Choice = w.ID
	}
	for _, other := range ui.widgets {
		if other.Kind == TabsKind || ui.managedTabs(other) != nil {
			continue
		}
		if other.Group != w.Group {
			continue
		}
		if other.Kind != w.Kind {
			return fmt.Errorf("group %q mixes widget kinds", w.Group)
		}
		if other.Choice == w.Choice {
			return fmt.Errorf("duplicate choice %q in group %q", w.Choice, w.Group)
		}
		if w.Kind == AccordionKind && (other.Multiple != w.Multiple || other.Collapsible != w.Collapsible) {
			return fmt.Errorf("accordion group must use one selection mode")
		}
		if w.Kind == ToggleGroupKind && other.Multiple != w.Multiple {
			return fmt.Errorf("toggle group must use one selection mode")
		}
		if w.Checked && other.Checked && !w.Multiple {
			return fmt.Errorf("group %q has multiple initial selections", w.Group)
		}
	}
	return nil
}

// GroupValue returns a selected radio, tab, pagination or toggle-group choice.
// Use ToggleValues for every choice in a multiple-selection toggle group.
func (ui *UI) GroupValue(group string) (string, bool) {
	if root := ui.byID[group]; root != nil && root.Kind == TabsKind {
		return root.Tabs.Value, root.Tabs.Value != ""
	}
	for _, w := range ui.widgets {
		if w.Group == group && w.Checked && (w.Kind == RadioKind || w.Kind == TabKind || w.Kind == PaginationKind || w.Kind == ToggleGroupKind) {
			return w.Choice, true
		}
	}
	return "", false
}

// AccordionValues returns expanded choices in insertion order.
func (ui *UI) AccordionValues(group string) []string {
	var values []string
	for _, w := range ui.widgets {
		if w.Kind == AccordionKind && w.Group == group && w.Checked {
			values = append(values, w.Choice)
		}
	}
	return values
}

func (ui *UI) pick(w *Widget) {
	if root := ui.managedTabs(w); root != nil {
		_ = ui.setTabsValue(root, w.Choice)
		return
	}
	if w.Checked {
		return
	}
	for _, other := range ui.widgets {
		if other.Kind == w.Kind && other.Group == w.Group && ui.managedTabs(other) == nil {
			other.Checked = other == w
		}
	}
	ui.emit(w, Change, w.Choice)
}

func (ui *UI) expand(w *Widget) {
	if w.Checked && !w.Multiple && !w.Collapsible {
		return
	}
	w.Checked = !w.Checked
	if w.Checked && !w.Multiple {
		for _, other := range ui.widgets {
			if other.Kind == w.Kind && other.Group == w.Group && other != w {
				other.Checked = false
			}
		}
	}
	ui.emit(w, Change, w.Checked)
}

// inTabOrder reports whether Tab and Shift+Tab stop at w: a focusable
// widget not marked SkipTab.
func (ui *UI) inTabOrder(w *Widget) bool { return !w.SkipTab && ui.tabStop(w) }

func (ui *UI) tabStop(w *Widget) bool {
	if w.component != nil && w.component.tabStop != nil && !w.component.tabStop(ui, w) {
		return false
	}
	if ui.inHoverCard(w) || ui.comboboxAuxiliary(w) || ui.datePickerViewport(w) || ui.dialogScrollIdle(w) {
		return false
	}
	if w.Kind == CommandKind || w.Kind == CarouselKind || !ui.focusAvailable(w) || !w.acceptsInput() || isOverlay(w) || (w.Kind == BreadcrumbKind && w.Checked) {
		return false
	}
	if owner, delta := ui.calendarNavigation(w); owner != nil {
		return owner.Calendar.canNavigate(delta)
	}
	if w.Kind == CalendarKind {
		return !w.Calendar.initialFocus().IsZero()
	}
	if w.Kind != RadioKind && w.Kind != TabKind && w.Kind != ToggleGroupKind {
		return true
	}
	if root := ui.managedTabs(w); root != nil {
		return ui.tabsTabStop(root) == w
	}
	var first, selected *Widget
	for _, other := range ui.widgets {
		if other.Kind != w.Kind || other.Group != w.Group || ui.managedTabs(other) != nil || !ui.focusAvailable(other) {
			continue
		}
		if first == nil {
			first = other
		}
		if other.Checked {
			selected = other
		}
	}
	if selected != nil {
		return selected == w
	}
	return first == w
}

func (ui *UI) groupKey(w *Widget, key Key) bool {
	if root := ui.managedTabs(w); root != nil {
		return ui.tabsKey(w, root, key)
	}
	if w.Kind == AccordionKind && (key == KeyLeft || key == KeyRight) {
		return false
	}
	if w.Kind == TabKind && (key == KeyUp || key == KeyDown) {
		return false // Tabs currently use the upstream default horizontal orientation.
	}
	direction := 0
	switch key {
	case KeyLeft, KeyUp:
		direction = -1
	case KeyRight, KeyDown:
		direction = 1
	case KeyHome, KeyEnd:
	default:
		return false
	}
	var members []*Widget
	index := 0
	for _, other := range ui.widgets {
		if other.Kind == w.Kind && other.Group == w.Group && ui.managedTabs(other) == nil && ui.focusAvailable(other) {
			if other == w {
				index = len(members)
			}
			members = append(members, other)
		}
	}
	if len(members) == 0 {
		return true
	}
	next := index + direction
	if key == KeyHome {
		next = 0
	}
	if key == KeyEnd {
		next = len(members) - 1
	}
	next = (next + len(members)) % len(members)
	target := members[next]
	ui.setFocus(target, true)
	if (w.Kind == RadioKind || w.Kind == TabKind) && ui.byID[target.ID] == target && ui.focused == target.ID && ui.focusAvailable(target) {
		ui.pick(target)
	}
	return true
}

// ToggleValues reads every pressed item in a toggle group, in insertion order.
func (ui *UI) ToggleValues(group string) []string {
	var values []string
	for _, w := range ui.widgets {
		if w.Kind == ToggleGroupKind && w.Group == group && w.Checked {
			values = append(values, w.Choice)
		}
	}
	return values
}

func (ui *UI) toggleGroup(w *Widget) {
	w.Checked = !w.Checked
	if w.Checked && !w.Multiple {
		for _, other := range ui.widgets {
			if other != w && other.Kind == w.Kind && other.Group == w.Group {
				other.Checked = false
			}
		}
	}
	if w.Multiple {
		ui.emit(w, Change, ui.ToggleValues(w.Group))
	} else {
		value := ""
		if w.Checked {
			value = w.Choice
		}
		ui.emit(w, Change, value)
	}
}
