package fluidui

// WidgetsGeneration changes whenever widgets are added, removed or reordered.
// Applications that annotate the live tree (accessible names, say) compare it
// with the value they last saw to skip work on frames where nothing changed.
func (ui *UI) WidgetsGeneration() uint64 { return ui.widgetsGen }

// arrangedFocusOrder is the Tab traversal order: tree order, rearranged by
// ArrangeFocusOrder when the application sets it.
func (ui *UI) arrangedFocusOrder() []*Widget {
	order := ui.focusOrder()
	if ui.ArrangeFocusOrder == nil || len(order) == 0 {
		return order
	}
	ids := make([]string, len(order))
	byID := make(map[string]*Widget, len(order))
	for i, w := range order {
		ids[i] = w.ID
		byID[w.ID] = w
	}
	arranged := make([]*Widget, 0, len(order))
	placed := make(map[string]bool, len(order))
	for _, id := range ui.ArrangeFocusOrder(ids) {
		if w := byID[id]; w != nil && !placed[id] {
			placed[id] = true
			arranged = append(arranged, w)
		}
	}
	for _, w := range order {
		if !placed[w.ID] {
			arranged = append(arranged, w)
		}
	}
	return arranged
}

// TabStops lists the controls Tab and Shift+Tab move between, in the order Tab
// visits them: tab stops only, kept inside the focused popover when there is
// one. Applications use it to check their keyboard order, and assistive
// tooling to list what can be reached.
func (ui *UI) TabStops() []string {
	scope := ui.focusedPopover()
	if scope == nil {
		scope = ui.focusedDatePickerPopup()
	}
	var ids []string
	for _, w := range ui.arrangedFocusOrder() {
		if ui.inTabOrder(w) && (scope == nil || ui.descendant(w, scope.ID)) {
			ids = append(ids, w.ID)
		}
	}
	return ids
}

// OpenTooltip is the ID of the control whose tooltip is showing, or "" when
// none is.
func (ui *UI) OpenTooltip() string {
	if w := ui.tooltipOwner(); w != nil {
		return w.ID
	}
	return ""
}
