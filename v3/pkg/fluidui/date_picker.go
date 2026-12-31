package fluidui

import (
	"fmt"
	"time"
)

// DatePickerOptions composes an outline trigger, anchored popover and Calendar.
// Calendar has the same civil-date semantics as CalendarOptions. Single-date
// selection closes the popup unless KeepOpen is true. Range and multiple modes
// stay open so the user can adjust the selection; Escape/outside click dismisses.
// Format receives a copy of the selection. The empty value uses Widget.Placeholder
// ("Pick a date" by default), regardless of Format.
type DatePickerOptions struct {
	Calendar CalendarOptions
	Format   func(CalendarSelection) string
	KeepOpen bool
	// Clearable shows a small Clear button at the trigger's end while a date
	// is chosen and the calendar isn't Required, so a mouse can empty the
	// field too (date_picker_clear.go).
	Clearable                     bool
	setting                       bool
	revealedDate                  time.Time
	revealedFocus                 string
	revealedDirection             Direction
	revealedWidth, revealedHeight float64
}

func (ui *UI) validateDatePicker(w *Widget) error {
	if w.DatePicker != nil {
		if err := validateCalendar(&Widget{Calendar: &w.DatePicker.Calendar}); err != nil {
			return err
		}
	}
	for _, suffix := range []string{"::popover", "::viewport", "::calendar", "::calendar::previous", "::calendar::next", "::clear"} {
		if ui.byID[w.ID+suffix] != nil {
			return fmt.Errorf("date picker child ID %q already exists", w.ID+suffix)
		}
	}
	return nil
}

func (ui *UI) initDatePicker(w *Widget) error {
	if w.DatePicker == nil {
		w.DatePicker = &DatePickerOptions{}
	}
	initialOpen := w.Open
	w.Open = false
	popup := &Widget{ID: w.ID + "::popover", Kind: PopoverKind, Parent: w.ID}
	popup.OnEvent = func(e Event) {
		if e.Type == OpenChange {
			w.Open = e.Value.(bool)
			ui.emit(w, OpenChange, w.Open)
		}
	}
	viewport := &Widget{ID: w.ID + "::viewport", Kind: ScrollAreaKind, Parent: popup.ID, Bounds: Rect{1, 1, 248, 332}}
	viewport.component = &componentHooks{tabStop: func(*UI, *Widget) bool { return false }}
	calendar := &Widget{ID: w.ID + "::calendar", Kind: CalendarKind, Parent: viewport.ID, Calendar: &w.DatePicker.Calendar}
	calendar.OnEvent = func(e Event) {
		if e.Type == Commit {
			// The selected day picked again with KeepOnReselect: it stays,
			// and the popup closes as a pick does.
			if popup.Open && calendar.Calendar.selection().Mode == CalendarSingle && !w.DatePicker.KeepOpen && !w.DatePicker.setting {
				_ = ui.CloseDatePicker(w.ID)
			}
			return
		}
		if e.Type != Change {
			return
		}
		selection := calendar.Calendar.selection()
		if popup.Open && selection.Mode == CalendarSingle && !w.DatePicker.KeepOpen && !w.DatePicker.setting {
			_ = ui.CloseDatePicker(w.ID)
		}
		ui.emit(w, Change, selection)
	}
	for _, child := range []*Widget{popup, viewport, calendar} {
		if err := ui.Add(child); err != nil {
			return err
		}
	}
	ui.positionDatePicker(w)
	if err := ui.initDatePickerClear(w); err != nil { // date_picker_clear.go
		return err
	}
	if initialOpen {
		return ui.OpenDatePicker(w.ID)
	}
	return nil
}

func (ui *UI) datePicker(id string) (*Widget, error) {
	w := ui.byID[id]
	if w == nil || w.Kind != DatePickerKind {
		return nil, fmt.Errorf("%q is not a date picker", id)
	}
	return w, nil
}

// OpenDatePicker anchors and opens the popup, focusing its calendar. The selected
// date's month is shown on each open (or the configured month for an empty value).
func (ui *UI) OpenDatePicker(id string) error {
	w, err := ui.datePicker(id)
	if err != nil {
		return err
	}
	if !ui.available(w) {
		return fmt.Errorf("date picker %q is unavailable", id)
	}
	popup := ui.byID[w.ID+"::popover"]
	if popup.Open {
		ui.positionDatePicker(w)
		return nil
	}
	c := &w.DatePicker.Calendar
	if len(c.Selected) > 0 {
		_ = ui.SetCalendarMonth(w.ID+"::calendar", c.Selected[0])
	}
	c.focusedDate = c.initialFocus()
	c.lastFocusedDate = time.Time{}
	w.DatePicker.revealedDate = time.Time{}
	ui.setFocus(w, ui.focusVisible)
	ui.positionDatePicker(w)
	if err := ui.OpenOverlay(popup.ID); err != nil {
		return err
	}
	// Host callbacks may have hidden or disabled the trigger during OpenChange.
	if !ui.available(w) {
		_ = ui.CloseOverlay(popup.ID)
		return nil
	}
	if popup.Open && ui.topOverlay() == popup {
		ui.setFocus(ui.byID[w.ID+"::calendar"], true)
		ui.positionDatePicker(w)
	}
	return nil
}

// CloseDatePicker dismisses its popup and restores focus to the enabled trigger.
func (ui *UI) CloseDatePicker(id string) error {
	w, err := ui.datePicker(id)
	if err != nil {
		return err
	}
	return ui.CloseOverlay(w.ID + "::popover")
}

func (ui *UI) toggleDatePicker(w *Widget) {
	if ui.byID[w.ID+"::popover"].Open {
		_ = ui.CloseDatePicker(w.ID)
	} else {
		_ = ui.OpenDatePicker(w.ID)
	}
}

// DatePickerSelection returns a copy of the current civil dates.
func (ui *UI) DatePickerSelection(id string) (CalendarSelection, error) {
	w, err := ui.datePicker(id)
	if err != nil {
		return CalendarSelection{}, err
	}
	return ui.CalendarSelection(w.ID + "::calendar")
}

// SetDatePickerSelection validates dates using the calendar's restrictions and
// emits Change when the selection differs. Programmatic updates leave an open
// popup open; callers can use CloseDatePicker explicitly.
func (ui *UI) SetDatePickerSelection(id string, dates ...time.Time) error {
	w, err := ui.datePicker(id)
	if err != nil {
		return err
	}
	previous := w.DatePicker.setting
	w.DatePicker.setting = true
	defer func() { w.DatePicker.setting = previous }()
	return ui.SetCalendarSelection(w.ID+"::calendar", dates...)
}

// SetDatePickerMonth navigates without changing the selected dates.
func (ui *UI) SetDatePickerMonth(id string, month time.Time) error {
	w, err := ui.datePicker(id)
	if err != nil {
		return err
	}
	if err := ui.SetCalendarMonth(w.ID+"::calendar", month); err != nil {
		return err
	}
	ui.positionDatePicker(w)
	return nil
}

// layoutDatePickers follows layout/scroll changes and releases popups whose
// trigger became hidden, disabled, or part of an inactive carousel slide.
func (ui *UI) layoutDatePickers() {
	for _, w := range ui.widgets {
		if w.Kind != DatePickerKind || ui.byID[w.ID] != w {
			continue
		}
		ui.positionDatePickerClear(w) // date_picker_clear.go
		popup := ui.byID[w.ID+"::popover"]
		if popup == nil || !popup.Open {
			continue
		}
		if !ui.available(w) {
			_ = ui.CloseOverlay(popup.ID)
			continue
		}
		ui.positionDatePicker(w)
	}
}

func (ui *UI) positionDatePicker(w *Widget) {
	if ui.byID[w.ID] != w {
		return
	}
	calendar := ui.byID[w.ID+"::calendar"]
	if calendar == nil {
		return
	}
	width, height := calendarSize(calendar)
	anchor := ui.screenBounds(w)
	b := Rect{anchor.X, anchor.Y + anchor.H + 4, width + 2, height + 2}
	view := ui.Viewport
	if view.W > 0 && view.H > 0 {
		margin := min(8., max(0, (view.W-2)/2), max(0, (view.H-2)/2))
		b.W = min(b.W, max(0, view.W-2*margin))
		b.H = min(b.H, max(0, view.H-2*margin))
		below := view.Y + view.H - margin - b.Y
		above := anchor.Y - 4 - view.Y - margin
		if b.H > below && above > below {
			b.Y = anchor.Y - 4 - b.H
		}
		b.X = clamp(b.X, view.X+margin, view.X+view.W-margin-b.W)
		b.Y = clamp(b.Y, view.Y+margin, view.Y+view.H-margin-b.H)
	}
	ui.byID[w.ID+"::popover"].Bounds = Rect{b.X - ui.worldBounds(w).X, b.Y - ui.worldBounds(w).Y, b.W, b.H}
	viewport := ui.byID[w.ID+"::viewport"]
	viewport.Bounds = Rect{1, 1, max(0, b.W-2), max(0, b.H-2)}
	viewport.ContentWidth, viewport.ContentHeight = width, height
	calendar.Bounds = Rect{0, 0, width, height}
	ui.positionCalendarNavigation(calendar)
	if ui.byID[w.ID] != w || ui.byID[calendar.ID] != calendar {
		return
	}
	// Clamp directly: ScrollTo invokes layoutDatePickers after user scrolling,
	// so calling it here would recurse while reanchoring an already-open popup.
	viewport.ScrollX = clamp(viewport.ScrollX, 0, max(0, width-viewport.Bounds.W))
	viewport.ScrollY = clamp(viewport.ScrollY, 0, max(0, height-viewport.Bounds.H))
	ui.revealDatePickerDate(w, calendar, viewport)
}

// Only the generated popup traps Tab; ordinary popovers retain their existing policy.
func (ui *UI) focusedDatePickerPopup() *Widget {
	popup := ui.topOverlay()
	if popup == nil || popup.Kind != PopoverKind || !ui.descendant(ui.byID[ui.focused], popup.ID) {
		return nil
	}
	owner := ui.byID[popup.Parent]
	if owner != nil && owner.Kind == DatePickerKind && popup.ID == owner.ID+"::popover" {
		return popup
	}
	return nil
}

func (ui *UI) datePickerViewport(w *Widget) bool {
	if w == nil || w.Kind != ScrollAreaKind {
		return false
	}
	popup := ui.byID[w.Parent]
	if popup == nil {
		return false
	}
	owner := ui.byID[popup.Parent]
	return owner != nil && owner.Kind == DatePickerKind && w.ID == owner.ID+"::viewport"
}

func (ui *UI) revealDatePickerDate(w, calendar, viewport *Widget) {
	options := w.DatePicker
	focused := ui.byID[ui.focused]
	owner, _ := ui.calendarNavigation(focused)
	if focused != calendar && owner != calendar {
		options.revealedFocus = ""
		return
	}
	date := calendar.Calendar.focusedDate
	direction := ui.widgetDirection(calendar)
	if options.revealedFocus == focused.ID && date.Equal(options.revealedDate) && options.revealedHeight == viewport.Bounds.H && options.revealedWidth == viewport.Bounds.W && options.revealedDirection == direction {
		return
	}
	options.revealedFocus, options.revealedDate = focused.ID, date
	options.revealedWidth, options.revealedHeight, options.revealedDirection = viewport.Bounds.W, viewport.Bounds.H, direction
	cell := focused.Bounds
	if focused == calendar {
		if date.IsZero() {
			return
		}
		cell = ui.calendarFocusBounds(calendar, calendar.Bounds)
	}
	viewport.ScrollX += revealDelta(cell.X, cell.W, viewport.ScrollX, viewport.Bounds.W)
	viewport.ScrollY += revealDelta(cell.Y, cell.H, viewport.ScrollY, viewport.Bounds.H)
	viewport.ScrollX = clamp(viewport.ScrollX, 0, max(0, viewport.ContentWidth-viewport.Bounds.W))
	viewport.ScrollY = clamp(viewport.ScrollY, 0, max(0, viewport.ContentHeight-viewport.Bounds.H))
}

func datePickerLabel(w *Widget) string {
	if w.DatePicker == nil || len(w.DatePicker.Calendar.Selected) == 0 {
		if w.Placeholder != "" {
			return w.Placeholder
		}
		if w.DatePicker != nil && w.DatePicker.Calendar.locale != nil {
			return w.DatePicker.Calendar.locale.Text("pick-date")
		}
		return "Pick a date"
	}
	selection := w.DatePicker.Calendar.selection()
	if w.DatePicker.Format != nil {
		return w.DatePicker.Format(selection)
	}
	if locale := w.DatePicker.Calendar.locale; locale != nil {
		if selection.Mode == CalendarMultiple {
			return fmt.Sprintf(locale.Text("dates-selected"), locale.Number(len(selection.Dates)))
		}
		if selection.Mode == CalendarRange && !selection.To.IsZero() {
			return locale.Date(selection.From) + " – " + locale.Date(selection.To)
		}
		return locale.Date(selection.Dates[0])
	}
	if selection.Mode == CalendarMultiple {
		return fmt.Sprintf("%d dates selected", len(selection.Dates))
	}
	if selection.Mode == CalendarRange && !selection.To.IsZero() {
		return selection.From.Format("Jan 2, 2006") + " – " + selection.To.Format("Jan 2, 2006")
	}
	return selection.Dates[0].Format("January 2, 2006")
}

func (ui *UI) drawDatePicker(r *Renderer, w *Widget, s State) {
	b := w.Bounds
	if ui.skinFrame(r, w, ControlState{State: s}) {
		r.WithOpacity(s.DisabledOpacity(.5), func() { ui.drawDatePickerContent(r, w) })
		return
	}
	r.controlFocus(b, r.Theme.Corner(RadiusMD), s, alpha(r.Theme.Ring, .5), func() {
		bg, border := r.outlineButtonColors(s)
		if s.Invalid {
			border = r.Theme.Destructive
		}
		r.shadowXs(b, r.Theme.Corner(RadiusMD), !r.Theme.Dark)
		r.box(b, r.Theme.Corner(RadiusMD), bg, border)
		ui.drawDatePickerContent(r, w)
	})
}

func (ui *UI) drawDatePickerContent(r *Renderer, w *Widget) {
	b, fg := w.Bounds, r.Theme.Foreground
	if len(w.DatePicker.Calendar.Selected) == 0 {
		fg = r.Theme.MutedForeground
	}
	icon := Rect{b.X + 13, b.Y + (b.H-16)/2, 16, 16}
	r.Border(Rect{icon.X + 4./3, icon.Y + 8./3, 40. / 3, 12}, 2, 4./3, fg)
	for _, x := range []float64{8, 16} {
		r.svgLine(icon.X, icon.Y, 16, [][2]float64{{x, 2}, {x, 6}}, fg)
	}
	r.svgLine(icon.X, icon.Y, 16, [][2]float64{{3, 10}, {21, 10}}, fg)
	label := Rect{b.X + 37, b.Y, max(0, b.W-50-ui.datePickerClearRoom(w)), b.H}
	r.clip(b.Inset(1), max(0, r.Theme.Corner(RadiusMD)-1), func() {
		r.Text(label, datePickerLabel(w), ui.menuFontSize(w), 400, fg, false)
	})
}
