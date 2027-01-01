package fluidui

import (
	"fmt"
	"time"
)

func calendarNavigationID(w *Widget, delta int) string {
	if delta < 0 {
		return w.ID + "::previous"
	}
	return w.ID + "::next"
}

func (ui *UI) calendarNavigation(w *Widget) (*Widget, int) {
	if w == nil || w.Kind != ButtonKind {
		return nil, 0
	}
	owner := ui.byID[w.Parent]
	if owner == nil || owner.Kind != CalendarKind {
		return nil, 0
	}
	for _, delta := range []int{-1, 1} {
		if w.ID == calendarNavigationID(owner, delta) {
			return owner, delta
		}
	}
	return nil, 0
}

func (ui *UI) validateCalendarNavigation(w *Widget) error {
	for _, delta := range []int{-1, 1} {
		if id := calendarNavigationID(w, delta); ui.byID[id] != nil {
			return fmt.Errorf("calendar navigation ID %q already exists", id)
		}
	}
	return nil
}

func (c *CalendarOptions) canNavigate(delta int) bool {
	month := c.Month.AddDate(0, delta, 0)
	return calendarValidDate(month) && c.clampMonth(month).Equal(month)
}

func (ui *UI) initCalendarNavigation(w *Widget) error {
	w.component = &componentHooks{
		measure:     calendarMeasure,
		tabStop:     func(*UI, *Widget) bool { return !w.Calendar.initialFocus().IsZero() },
		afterLayout: func(ui *UI, w *Widget) { ui.positionCalendarNavigation(w) },
	}
	for _, delta := range []int{-1, 1} {
		label := "Next month"
		if delta < 0 {
			label = "Previous month"
		}
		button := &Widget{ID: calendarNavigationID(w, delta), Parent: w.ID, Kind: ButtonKind, Text: label, Variant: Ghost}
		// DayPicker uses aria-disabled plus tabIndex=-1: an unavailable arrow
		// keeps pointer/programmatic focus but never navigates or receives Tab.
		button.component = &componentHooks{tabStop: func(*UI, *Widget) bool { return w.Calendar.canNavigate(delta) }}
		button.OnEvent = func(e Event) {
			if e.Type == Click && ui.byID[w.ID] == w && w.Calendar.canNavigate(delta) {
				ui.setCalendarMonth(w, w.Calendar.Month.AddDate(0, delta, 0), true)
			}
		}
		if err := ui.Add(button); err != nil {
			return err
		}
	}
	ui.positionCalendarNavigation(w)
	return nil
}

func (c *CalendarOptions) navigationFocus() time.Time {
	if !c.lastFocusedDate.IsZero() && calendarMonth(c.lastFocusedDate).Equal(c.Month) && !c.disabled(c.lastFocusedDate) {
		return c.lastFocusedDate
	}
	return c.initialFocus()
}

func (ui *UI) positionCalendarNavigation(w *Widget) {
	if ui.byID[w.ID] != w {
		return
	}
	cancel := false
	for _, delta := range []int{-1, 1} {
		if button := ui.byID[calendarNavigationID(w, delta)]; button != nil {
			bounds := w.Calendar.navBounds(Rect{W: w.Bounds.W, H: w.Bounds.H}, delta, ui.widgetDirection(w))
			cancel = cancel || ui.captured == button.ID && button.Bounds != bounds
			button.Hidden = w.Calendar.HideNavigation
			button.Bounds = bounds
		}
	}
	if !cancel {
		return
	}
	// Publish both arrow positions before notifying application code. Capture is
	// cleared first, so a callback may remove the owner or begin a fresh gesture.
	ui.cancelPointerHandlers()
	if ui.byID[w.ID] == w {
		// Re-read options after cancellation; the callback may change direction or size.
		ui.positionCalendarNavigation(w)
	}
}

func (ui *UI) calendarFocusBounds(w *Widget, bounds Rect) Rect {
	first, rows := w.Calendar.grid()
	index := int(w.Calendar.focusedDate.Sub(first).Hours() / 24)
	if !w.Calendar.focusedDate.IsZero() && index >= 0 && index < rows*7 {
		return w.Calendar.cellBounds(bounds, index, ui.widgetDirection(w))
	}
	return bounds
}
