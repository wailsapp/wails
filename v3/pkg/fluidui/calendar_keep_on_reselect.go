package fluidui

import "time"

// calendarClearKey reports whether key clears c's selection: Backspace or
// Delete in a single-date calendar that keeps its date when it is picked
// again (KeepOnReselect), so the date can still be emptied when it isn't
// Required.
func calendarClearKey(c *CalendarOptions, key Key) bool {
	if c == nil || !c.KeepOnReselect || c.Required || len(c.Selected) == 0 {
		return false
	}
	if c.Mode != "" && c.Mode != CalendarSingle {
		return false
	}
	return key == KeyBackspace || key == KeyDelete
}

// CalendarDateBounds is where calendar id draws date's cell, in window
// coordinates; ok is false when the month shown doesn't hold it. A script
// or a test clicks a day there, as a person does.
func (ui *UI) CalendarDateBounds(id string, date time.Time) (Rect, bool) {
	w := ui.byID[id]
	if w == nil || w.Kind != CalendarKind || w.Calendar == nil {
		return Rect{}, false
	}
	first, rows := w.Calendar.grid()
	day := calendarDate(date)
	for index := 0; index < rows*7; index++ {
		if first.AddDate(0, 0, index).Equal(day) {
			return calendarCellBounds(ui.worldBounds(w), index, ui.widgetDirection(w)), true
		}
	}
	return Rect{}, false
}
