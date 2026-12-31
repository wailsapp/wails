package fluidui

// Numbered pagination shows a window of its pages, so a long list does not put
// hundreds of buttons in a row. Every page keeps its own widget, and so its ID,
// binding and selection; those outside the window are only hidden. More than
// seven pages show the first, the last and those around the current page, with
// an ellipsis for the rest.

const (
	// paginationSlots is how many places a long pagination occupies. It does not
	// change with the page, so the buttons after it do not move as pages turn.
	paginationSlots = 7
	// paginationEnd is how many numbers are shown together at either end.
	paginationEnd = paginationSlots - 2
)

// paginationWindow returns the run of pages shown between the first and last of
// a pagination longer than paginationSlots. A gap on either side of the run
// stands for the pages left out.
func paginationWindow(pages, page int) (first, last int) {
	switch {
	case page < paginationEnd:
		return 2, paginationEnd
	case page > pages-paginationEnd+1:
		return pages - paginationEnd + 1, pages - 1
	}
	return page - 1, page + 1
}

// paginationGap marks pages left out. It is decoration to a screen reader, which
// is told the number of each page it can reach.
func paginationGap(id string) Element {
	gap := idText(id, "…")
	gap.Widget.TextAlign = TextAlignCenter
	gap.Widget.Flex = &FlexStyle{Width: Px(36), Height: Px(36)}
	gap.Widget.Accessibility = &AccessibilityOptions{Role: AccessibilityPresentation}
	gap.Widget.Hidden = true
	return gap
}

// preparePaginations moves each long pagination's window to its current page,
// however that page was chosen: a press, a binding or the application.
func (ui *UI) preparePaginations() {
	for _, root := range ui.widgets {
		if root.pages <= paginationSlots {
			continue
		}
		members := ui.groupMembers(root.ID)
		if len(members) != root.pages {
			continue // The application has changed the pages itself.
		}
		page := 1
		var current *Widget
		for i, member := range members {
			if member.Checked {
				page, current = i+1, member
				break
			}
		}
		first, last := paginationWindow(root.pages, page)
		for i, member := range members {
			number := i + 1
			member.Hidden = number != 1 && number != root.pages && (number < first || number > last)
			// The keyboard stays in the pagination when the page it was on leaves.
			if member.Hidden && current != nil && ui.focused == member.ID {
				ui.focused = current.ID
			}
		}
		if gap := ui.byID[root.ID+"::gap-start"]; gap != nil {
			gap.Hidden = first == 2
		}
		if gap := ui.byID[root.ID+"::gap-end"]; gap != nil {
			gap.Hidden = last == root.pages-1
		}
	}
}
