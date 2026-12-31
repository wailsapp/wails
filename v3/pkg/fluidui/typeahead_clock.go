package fluidui

import "time"

// SetTypeaheadClock sets the clock typeahead reads to decide whether a
// letter extends the current search (typed within a second of the last) or
// starts a new one. Nil restores the wall clock. Headless tests and the
// Constructor walkthrough harness set it so a multi-letter prefix can never
// split under machine load.
//
// It lives on the UI rather than per widget so selects, open menus and tree
// views share one clock.
func (ui *UI) SetTypeaheadClock(now func() time.Time) { ui.typeaheadNow = now }

// typeaheadTime is the time typeahead reads.
func (ui *UI) typeaheadTime() time.Time {
	if ui != nil && ui.typeaheadNow != nil {
		return ui.typeaheadNow()
	}
	return time.Now()
}
