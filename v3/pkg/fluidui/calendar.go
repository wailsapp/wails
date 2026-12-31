package fluidui

import (
	"fmt"
	"sort"
	"time"
)

// CalendarSelectionMode determines whether a calendar selects a day, a set of
// days, or an inclusive range. The zero value selects a single day.
type CalendarSelectionMode string

const (
	CalendarSingle   CalendarSelectionMode = "single"
	CalendarMultiple CalendarSelectionMode = "multiple"
	CalendarRange    CalendarSelectionMode = "range"
)

// CalendarMonthChange carries the visible month as a civil UTC date.
const CalendarMonthChange EventType = "calendar-month-change"

// CalendarOptions configures a single-month calendar. Dates use civil year,
// month and day (the input time zone and time of day do not affect comparisons).
// Returned dates are UTC midnights. Month defaults to the first selected date,
// then Today; Today defaults to the local current day when the widget is added.
// Selected contains at most one date in single mode, any number in multiple mode,
// or the start and optional end in range mode. A range's first click selects a
// complete one-day range; further clicks adjust its endpoints. Outside days are
// visible by default. FixedWeeks reserves six rows, avoiding month-to-month
// height changes. Natural size is 248px wide, with 32px square day cells.
// Tab visits previous month, next month, then the active day, skipping unavailable
// arrows and an all-disabled grid. UI.Focus(calendarID) targets the date grid;
// the generated buttons use calendarID+"::previous" and calendarID+"::next".
type CalendarOptions struct {
	// WeekStartsOnExplicit preserves Sunday when a UI locale is installed.
	WeekStartsOnExplicit            bool
	locale                          *Locale
	textScale                       float64
	Month, Today                    time.Time
	Mode                            CalendarSelectionMode
	Selected                        []time.Time
	MinDate, MaxDate                time.Time
	DisabledDate                    func(time.Time) bool
	Formatters                      CalendarFormatters
	WeekStartsOn                    time.Weekday
	HideOutsideDays, FixedWeeks     bool
	Required, ExcludeDisabled       bool
	ShowWeekNumbers, HideNavigation bool
	// KeepOnReselect keeps a single selection when its date is picked
	// again, instead of clearing it, and emits Commit so a date picker
	// closes: a form's field that starts on today, where Enter on today
	// confirms it. Backspace or Delete clears it unless Required.
	KeepOnReselect bool
	// CellSize defaults to 32 logical pixels. ISOWeek uses Monday and the
	// first week containing January 4; otherwise FirstWeekContainsDate
	// defaults to 1 and WeekStartsOn determines the week boundary.
	CellSize              float64
	ISOWeek               bool
	FirstWeekContainsDate int
	// Formatters takes precedence over these callbacks retained from the
	// published Windows API. Prefer Formatters in new code.
	FormatMonth   func(time.Time) string
	FormatWeekday func(time.Weekday) string
	FormatDay     func(time.Time) string
	WeekNumber    func(time.Time) string
	// PaintDay replaces the day label within the cell's clip, after the
	// themed selection/focus background. It must not mutate the UI.
	PaintDay func(*Renderer, Rect, CalendarDayState)
	// ResetOnSelect starts a pending range on its first click and after each
	// complete range, matching react-day-picker's resetOnSelect option.
	ResetOnSelect   bool
	focusedDate     time.Time
	lastFocusedDate time.Time
	pressedPart     int
	captionControls bool
}

// CalendarSelection is the value of a calendar Change event. Dates is a copied,
// sorted selection. In range mode From and To also expose the endpoints; To is
// zero while the user is choosing the end of a range.
type CalendarSelection struct {
	Mode  CalendarSelectionMode
	Dates []time.Time
	From  time.Time
	To    time.Time
}

const (
	calendarNoPart   = -3
	calendarPrevPart = -2
	calendarNextPart = -1
	calendarPadding  = 12.
	calendarCell     = 32.
	calendarWeekday  = 19.1875
	calendarGridY    = calendarPadding + calendarCell + 16 + calendarWeekday + 8
)

func calendarDate(d time.Time) time.Time {
	if d.IsZero() {
		return time.Time{}
	}
	return time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.UTC)
}

func calendarMonth(d time.Time) time.Time {
	return time.Date(d.Year(), d.Month(), 1, 0, 0, 0, 0, time.UTC)
}

func calendarValidDate(d time.Time) bool { return d.IsZero() || d.Year() >= 1 && d.Year() <= 9999 }

func validateCalendar(w *Widget) error {
	c := w.Calendar
	if c == nil {
		return nil
	}
	if c.Mode != "" && c.Mode != CalendarSingle && c.Mode != CalendarMultiple && c.Mode != CalendarRange {
		return fmt.Errorf("unsupported calendar selection mode %q", c.Mode)
	}
	if err := validateCalendarPresentation(c); err != nil {
		return err
	}
	for _, d := range append([]time.Time{c.Month, c.Today, c.MinDate, c.MaxDate}, c.Selected...) {
		if !calendarValidDate(d) {
			return fmt.Errorf("calendar dates require years between 1 and 9999")
		}
	}
	if !c.MinDate.IsZero() && !c.MaxDate.IsZero() && calendarDate(c.MinDate).After(calendarDate(c.MaxDate)) {
		return fmt.Errorf("calendar MinDate must not exceed MaxDate")
	}
	if (c.Mode == "" || c.Mode == CalendarSingle) && len(c.Selected) > 1 || c.Mode == CalendarRange && len(c.Selected) > 2 {
		return fmt.Errorf("calendar selection exceeds the mode's date count")
	}
	for _, d := range c.Selected {
		if d.IsZero() {
			return fmt.Errorf("calendar Selected cannot contain an empty date")
		}
	}
	return nil
}

func (ui *UI) initCalendar(w *Widget) {
	if w.Calendar == nil {
		w.Calendar = &CalendarOptions{}
	}
	c := w.Calendar
	if c.Mode == "" {
		c.Mode = CalendarSingle
	}
	if c.Today.IsZero() {
		c.Today = time.Now()
	}
	c.Today, c.MinDate, c.MaxDate = calendarDate(c.Today), calendarDate(c.MinDate), calendarDate(c.MaxDate)
	selectionCount := len(c.Selected)
	c.Selected = calendarDates(c.Selected)
	if c.Mode == CalendarRange && selectionCount == 2 && len(c.Selected) == 1 {
		c.Selected = append(c.Selected, c.Selected[0])
	}
	if c.Month.IsZero() {
		c.Month = c.Today
		if len(c.Selected) > 0 {
			c.Month = c.Selected[0]
		}
	}
	c.Month = c.clampMonth(calendarMonth(c.Month))
	c.pressedPart = calendarNoPart
	c.focusedDate = c.initialFocus()
	c.lastFocusedDate = time.Time{}
}

func calendarDates(dates []time.Time) []time.Time {
	result := make([]time.Time, 0, len(dates))
	for _, date := range dates {
		result = append(result, calendarDate(date))
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Before(result[j]) })
	unique := result[:0]
	for _, date := range result {
		if len(unique) == 0 || !date.Equal(unique[len(unique)-1]) {
			unique = append(unique, date)
		}
	}
	return unique
}

func (c *CalendarOptions) clampMonth(month time.Time) time.Time {
	if !c.MinDate.IsZero() && month.Before(calendarMonth(c.MinDate)) {
		return calendarMonth(c.MinDate)
	}
	if !c.MaxDate.IsZero() && month.After(calendarMonth(c.MaxDate)) {
		return calendarMonth(c.MaxDate)
	}
	return month
}

func (c *CalendarOptions) disabled(date time.Time) bool {
	return date.IsZero() || !calendarValidDate(date) ||
		!c.MinDate.IsZero() && date.Before(c.MinDate) ||
		!c.MaxDate.IsZero() && date.After(c.MaxDate) ||
		c.DisabledDate != nil && c.DisabledDate(date)
}

func (c *CalendarOptions) initialFocus() time.Time {
	for _, date := range append(append([]time.Time{}, c.Selected...), c.Today) {
		if calendarMonth(date).Equal(c.Month) && !c.disabled(date) {
			return date
		}
	}
	return c.findEnabled(c.Month, 1, c.Month, c.Month.AddDate(0, 1, -1))
}

func (c *CalendarOptions) hidden(date time.Time) bool {
	month := calendarMonth(date)
	return !calendarValidDate(date) || c.HideOutsideDays && !month.Equal(c.Month) || !c.clampMonth(month).Equal(month)
}

func (c *CalendarOptions) findEnabled(date time.Time, direction int, first, last time.Time) time.Time {
	if !c.MinDate.IsZero() && (first.IsZero() || c.MinDate.After(first)) {
		first = c.MinDate
	}
	if !c.MaxDate.IsZero() && (last.IsZero() || c.MaxDate.Before(last)) {
		last = c.MaxDate
	}
	if !first.IsZero() && date.Before(first) && direction > 0 {
		date = first
	}
	if !last.IsZero() && date.After(last) && direction < 0 {
		date = last
	}
	// As in react-day-picker, cap a predicate search at 366 attempts so a
	// callback disabling every remaining day cannot stall the update loop.
	for attempts := 0; attempts < 366 && calendarValidDate(date) && !date.IsZero() && (first.IsZero() || !date.Before(first)) && (last.IsZero() || !date.After(last)); attempts++ {
		if !c.disabled(date) {
			return date
		}
		date = date.AddDate(0, 0, direction)
	}
	return time.Time{}
}

func (c *CalendarOptions) grid() (time.Time, int) {
	offset := (int(c.Month.Weekday()) - int(c.weekStartsOn()) + 7) % 7
	start := c.Month.AddDate(0, 0, -offset)
	days := c.Month.AddDate(0, 1, -1).Day()
	rows := (offset + days + 6) / 7
	if c.FixedWeeks {
		rows = 6
	}
	return start, rows
}

func calendarSize(w *Widget) (float64, float64) {
	c := w.Calendar
	if c == nil {
		return 248, 331.1875
	}
	_, rows := c.grid()
	columns := 7.
	if c.ShowWeekNumbers {
		columns++
	}
	return 2*calendarPadding + columns*c.cellSize(), c.gridY() + float64(rows)*(c.cellSize()+8) - 8 + calendarPadding
}

func calendarCellBounds(b Rect, index int, direction Direction) Rect {
	width := max(calendarCell, (b.W-2*calendarPadding)/7)
	column := index % 7
	if direction == RightToLeft {
		column = 6 - column
	}
	return Rect{b.X + calendarPadding + float64(column)*width, b.Y + calendarGridY + float64(index/7)*(width+8), width, width}
}

func calendarNavBounds(b Rect, delta int, direction Direction) Rect {
	nav := Rect{b.X + calendarPadding, b.Y + calendarPadding, calendarCell, calendarCell}
	if (delta > 0) != (direction == RightToLeft) {
		nav.X += b.W - 2*calendarPadding - calendarCell
	}
	return nav
}

func (c *CalendarOptions) partAt(b Rect, x, y float64, direction Direction) int {
	if !c.HideNavigation && c.navBounds(b, -1, direction).Contains(x, y) {
		return calendarPrevPart
	}
	if !c.HideNavigation && c.navBounds(b, 1, direction).Contains(x, y) {
		return calendarNextPart
	}
	start, rows := c.grid()
	for i := 0; i < rows*7; i++ {
		date := start.AddDate(0, 0, i)
		if c.cellBounds(b, i, direction).Contains(x, y) && !c.hidden(date) {
			return i
		}
	}
	return calendarNoPart
}

func (ui *UI) calendarPointerDown(w *Widget, x, y float64) {
	c := w.Calendar
	x, y = ui.inputPoint(w, x, y)
	c.pressedPart = c.partAt(ui.worldBounds(w), x, y, ui.widgetDirection(w))
	if c.pressedPart >= 0 {
		start, _ := c.grid()
		date := start.AddDate(0, 0, c.pressedPart)
		if !c.disabled(date) {
			c.focusedDate = date
		}
	}
}

func (ui *UI) calendarPointerUp(w *Widget, x, y float64) {
	c := w.Calendar
	lx, ly := ui.inputPoint(w, x, y)
	part := c.partAt(ui.worldBounds(w), lx, ly, ui.widgetDirection(w))
	pressed := c.pressedPart
	c.pressedPart = calendarNoPart
	if part == calendarNoPart || part != pressed || ui.hit(x, y) != w {
		return
	}
	if part == calendarPrevPart || part == calendarNextPart {
		direction := 1
		if part == calendarPrevPart {
			direction = -1
		}
		_ = ui.SetCalendarMonth(w.ID, c.Month.AddDate(0, direction, 0))
		return
	}
	start, _ := c.grid()
	ui.activateCalendarDate(w, start.AddDate(0, 0, part))
}

func (c *CalendarOptions) selection() CalendarSelection {
	s := CalendarSelection{Mode: c.Mode, Dates: append([]time.Time{}, c.Selected...)}
	if c.Mode == CalendarRange && len(s.Dates) > 0 {
		s.From = s.Dates[0]
		if len(s.Dates) > 1 {
			s.To = s.Dates[1]
		}
	}
	return s
}

// CalendarSelection returns a copy of the current selection.
func (ui *UI) CalendarSelection(id string) (CalendarSelection, error) {
	w := ui.byID[id]
	if w == nil || w.Kind != CalendarKind {
		return CalendarSelection{}, fmt.Errorf("%q is not a calendar", id)
	}
	return w.Calendar.selection(), nil
}

// SetCalendarMonth changes the visible month, clamping to MinDate/MaxDate.
// Selection is retained. Keyboard focus stays on the same day when possible,
// otherwise it moves to an enabled day in the destination month.
func (ui *UI) SetCalendarMonth(id string, month time.Time) error {
	w := ui.byID[id]
	if w == nil || w.Kind != CalendarKind {
		return fmt.Errorf("%q is not a calendar", id)
	}
	if month.IsZero() || !calendarValidDate(month) {
		return fmt.Errorf("calendar month requires a date in years 1 through 9999")
	}
	ui.setCalendarMonth(w, month, false)
	return nil
}

func (ui *UI) setCalendarMonth(w *Widget, month time.Time, navigation bool) {
	c := w.Calendar
	month = c.clampMonth(calendarMonth(month))
	if month.Equal(c.Month) {
		return
	}
	day := c.focusedDate.Day()
	if c.focusedDate.IsZero() {
		day = 1
	}
	c.Month = month
	last := month.AddDate(0, 1, -1)
	candidate := month.AddDate(0, 0, min(day, last.Day())-1)
	c.focusedDate = c.findEnabled(candidate, 1, month, last)
	if c.focusedDate.IsZero() {
		c.focusedDate = c.findEnabled(candidate, -1, month, last)
	}
	if navigation {
		c.focusedDate = c.navigationFocus()
	}
	ui.emit(w, CalendarMonthChange, c.Month)
}

// SetCalendarSelection validates and updates selection, emitting Change only
// when the dates differ. Disabled dates cannot be selected programmatically.
// An empty selection is rejected when Required is true.
func (ui *UI) SetCalendarSelection(id string, dates ...time.Time) error {
	w := ui.byID[id]
	if w == nil || w.Kind != CalendarKind {
		return fmt.Errorf("%q is not a calendar", id)
	}
	c := w.Calendar
	copy := *c
	copy.Selected = dates
	if err := validateCalendar(&Widget{Calendar: &copy}); err != nil {
		return err
	}
	if c.Required && len(dates) == 0 {
		return fmt.Errorf("calendar requires a selection")
	}
	next := calendarDates(dates)
	// Equal range endpoints represent a complete one-day range.
	if c.Mode == CalendarRange && len(dates) == 2 && len(next) == 1 {
		next = append(next, next[0])
	}
	for _, date := range next {
		if c.disabled(date) {
			return fmt.Errorf("calendar date %s is disabled", date.Format("2006-01-02"))
		}
	}
	if c.Mode == CalendarRange && c.ExcludeDisabled && len(next) == 2 && c.rangeDisabled(next[0], next[1]) {
		return fmt.Errorf("calendar range contains a disabled date")
	}
	if calendarDatesEqual(c.Selected, next) {
		return nil
	}
	c.Selected = next
	ui.emit(w, Change, c.selection())
	return nil
}

func calendarDatesEqual(a, b []time.Time) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if !a[i].Equal(b[i]) {
			return false
		}
	}
	return true
}

func (c *CalendarOptions) rangeDisabled(first, last time.Time) bool {
	for date := first; !date.After(last); date = date.AddDate(0, 0, 1) {
		if c.disabled(date) {
			return true
		}
	}
	return false
}

func (ui *UI) activateCalendarDate(w *Widget, date time.Time) {
	if w.Calendar.disabled(date) {
		return
	}
	ui.invokeAccessibilityPart(w, date.Format("2006-01-02"), func() bool { ui.selectCalendarDate(w, date); return true })
}

func (ui *UI) selectCalendarDate(w *Widget, date time.Time) {
	c := w.Calendar
	if c.disabled(date) {
		return
	}
	selected := append([]time.Time{}, c.Selected...)
	reselected := false
	switch c.Mode {
	case CalendarMultiple:
		index := -1
		for i, day := range selected {
			if day.Equal(date) {
				index = i
			}
		}
		if index >= 0 {
			selected = append(selected[:index], selected[index+1:]...)
		} else {
			selected = append(selected, date)
		}
	case CalendarRange:
		if c.ResetOnSelect && len(selected) != 1 && !(len(selected) == 2 && selected[0].Equal(date) && selected[1].Equal(date) && !c.Required) {
			selected = []time.Time{date}
		} else {
			selected = calendarAddRange(date, selected, c.Required)
		}
		if c.ExcludeDisabled && len(selected) == 2 && c.rangeDisabled(selected[0], selected[1]) {
			selected = []time.Time{date}
		}
	default:
		if len(selected) == 1 && selected[0].Equal(date) && !c.Required && !c.KeepOnReselect {
			selected = nil
		} else {
			reselected = len(selected) == 1 && selected[0].Equal(date)
			selected = []time.Time{date}
		}
	}
	c.focusedDate = date
	oldMonth := c.Month
	c.Month = calendarMonth(date)
	_ = ui.SetCalendarSelection(w.ID, selected...)
	if ui.byID[w.ID] == w && c.Month.Equal(calendarMonth(date)) && !c.Month.Equal(oldMonth) {
		ui.emit(w, CalendarMonthChange, c.Month)
	}
	if reselected && ui.byID[w.ID] == w {
		// Picking the selected day again changes nothing, so no Change
		// fires: Commit lets a date picker close on it.
		ui.emit(w, Commit, c.selection())
	}
}

func calendarAddRange(date time.Time, selected []time.Time, required bool) []time.Time {
	if len(selected) == 0 {
		return []time.Time{date, date}
	}
	from := selected[0]
	if len(selected) == 1 {
		if date.Before(from) {
			return []time.Time{date, from}
		}
		return []time.Time{from, date}
	}
	to := selected[1]
	if date.Equal(from) && date.Equal(to) {
		if required {
			return selected
		}
		return nil
	}
	if date.Equal(from) || date.Equal(to) {
		return []time.Time{date, date}
	}
	if date.Before(from) {
		return []time.Time{date, to}
	}
	return []time.Time{from, date}
}

func (ui *UI) calendarKey(w *Widget, key Key, shift bool) {
	c := w.Calendar
	if widgetDirection(w) == RightToLeft {
		if key == KeyLeft {
			key = KeyRight
		} else if key == KeyRight {
			key = KeyLeft
		}
	}
	if delta := calendarMonthMove(key, shift); delta != 0 {
		_ = ui.SetCalendarMonth(w.ID, c.Month.AddDate(0, delta, 0))
		return
	}
	if c.focusedDate.IsZero() || c.disabled(c.focusedDate) {
		c.focusedDate = c.initialFocus()
	}
	if c.focusedDate.IsZero() {
		return
	}
	if key == KeyEnter || key == KeySpace {
		ui.activateCalendarDate(w, c.focusedDate)
		return
	}
	if calendarClearKey(c, key) {
		_ = ui.SetCalendarSelection(w.ID) // calendar_keep_on_reselect.go
		return
	}
	date, direction := c.focusedDate, 1
	var first, last time.Time
	switch key {
	case KeyLeft:
		date, direction = date.AddDate(0, 0, -1), -1
	case KeyRight:
		date = date.AddDate(0, 0, 1)
	case KeyUp:
		date, direction = date.AddDate(0, 0, -7), -1
	case KeyDown:
		date = date.AddDate(0, 0, 7)
	case KeyHome, KeyEnd:
		first = date.AddDate(0, 0, -(int(date.Weekday())-int(c.weekStartsOn())+7)%7)
		last = first.AddDate(0, 0, 6)
		date = first
		if key == KeyEnd {
			date, direction = last, -1
		}
	default:
		return
	}
	date = c.findEnabled(date, direction, first, last)
	if !date.IsZero() {
		oldMonth := c.Month
		c.focusedDate, c.Month = date, calendarMonth(date)
		if !c.Month.Equal(oldMonth) {
			ui.emit(w, CalendarMonthChange, c.Month)
		}
	}
}

func calendarMonthMove(key Key, shift bool) int {
	switch key {
	case KeyPageUp, KeyPageDown:
		delta := 1
		if shift {
			delta = 12
		}
		if key == KeyPageUp {
			return -delta
		}
		return delta
	case KeyLeft:
		if shift {
			return -1
		}
	case KeyRight:
		if shift {
			return 1
		}
	case KeyUp:
		if shift {
			return -12
		}
	case KeyDown:
		if shift {
			return 12
		}
	}
	return 0
}

func (ui *UI) drawCalendar(r *Renderer, w *Widget) {
	c, b := w.Calendar, w.Bounds
	if !ui.skinPart(r, &PartPaint{Kind: PartCalendarSurface, Bounds: b}) && !ui.calendarInSurface(w) {
		r.Fill(b, 0, r.Theme.Background)
	}
	header := Rect{b.X + calendarPadding, b.Y + calendarPadding, b.W - 2*calendarPadding, c.cellSize()}
	if !c.captionControls {
		r.Text(header, c.monthLabel(c.Month), 14, 500, r.Theme.Foreground, true)
	}
	if !c.HideNavigation {
		for _, delta := range []int{-1, 1} {
			ui.drawCalendarNav(r, w, delta)
		}
	}
	for column := 0; column < 7; column++ {
		day := time.Weekday((int(c.weekStartsOn()) + column) % 7)
		cell := ui.calendarDayBounds(w, b, column)
		r.Text(Rect{cell.X, header.Y + header.H + 16, cell.W, calendarWeekday * c.fontScale()}, c.weekdayLabel(day), 12.8, 400, r.Theme.MutedForeground, true)
	}
	start, rows := c.grid()
	ui.drawCalendarWeeks(r, w, start, rows)
	for index := 0; index < rows*7; index++ {
		date := start.AddDate(0, 0, index)
		if c.hidden(date) {
			continue
		}
		ui.drawCalendarDay(r, w, ui.calendarDayBounds(w, b, index), date, index%7)
	}
}

// The upstream component inherits its enclosing card/popover surface instead
// of painting the page background over it. Outline flex containers draw Cards.
func (ui *UI) calendarInSurface(w *Widget) bool {
	for parent, depth := ui.byID[w.Parent], 0; parent != nil && depth < len(ui.widgets); parent, depth = ui.byID[parent.Parent], depth+1 {
		if parent.Kind == PopoverKind || parent.Kind == FlexKind && parent.Variant == Outline {
			return true
		}
	}
	return false
}

func (ui *UI) drawCalendarNav(r *Renderer, w *Widget, delta int) {
	c := w.Calendar
	b := c.navBounds(w.Bounds, delta, widgetDirection(w))
	icon := "chevron-left"
	if (delta > 0) != (widgetDirection(w) == RightToLeft) {
		icon = "chevron-right"
	}
	disabled := w.Disabled || !c.canNavigate(delta)
	s := State{Hovered: !w.Disabled && ui.hasPointer && b.Contains(ui.pointerX, ui.pointerY),
		Focused: !w.Disabled && ui.focusVisible && ui.focused == calendarNavigationID(w, delta)}
	draw := func() {
		partState := s
		partState.Disabled = disabled
		if disabled {
			partState.Hovered, partState.Focused = false, false
		}
		if ui.skinPart(r, &PartPaint{Kind: PartCalendarNav, Bounds: b, State: partState, NavDelta: delta, Direction: widgetDirection(w)}) {
			return
		}
		r.control(b, r.Theme.Corner(RadiusMD), s, func() {
			bg, fg := r.variant(Ghost, s)
			r.Fill(b, r.Theme.Corner(RadiusMD), bg)
			r.icon(Rect{b.X + (b.W-16)/2, b.Y + (b.H-16)/2, 16, 16}, icon, fg)
		})
	}
	if disabled {
		// The engine supplies nav opacity for both the skin and fallback painter.
		r.opacity(.5, draw)
		return
	}
	draw()
}

func (c *CalendarOptions) selected(date time.Time) (selected, start, end, middle bool) {
	if c.Mode == CalendarRange && len(c.Selected) > 0 {
		start = date.Equal(c.Selected[0])
		if len(c.Selected) > 1 {
			end = date.Equal(c.Selected[1])
			middle = date.After(c.Selected[0]) && date.Before(c.Selected[1])
		}
		return start || end || middle, start, end, middle
	}
	for _, day := range c.Selected {
		if day.Equal(date) {
			return true, false, false, false
		}
	}
	return false, false, false, false
}

func (ui *UI) drawCalendarDay(r *Renderer, w *Widget, b Rect, date time.Time, column int) {
	c := w.Calendar
	selected, start, end, middle := c.selected(date)
	s := State{Disabled: w.Disabled || c.disabled(date), Hovered: ui.hasPointer && b.Contains(ui.pointerX, ui.pointerY),
		Focused: ui.focused == w.ID && ui.focusVisible && date.Equal(c.focusedDate)}
	// Run a user formatter once, and never when custom content replaces the label.
	label := ""
	if c.PaintDay == nil {
		label = c.dayLabel(date)
	}
	if ui.skin != nil {
		day := CalendarDayState{Date: date, Selected: selected, RangeStart: start, RangeEnd: end, RangeMiddle: middle, State: s}
		part := PartPaint{Kind: PartCalendarDay, Bounds: b, State: s, Label: label, Day: day, ContentOpacity: 1,
			Today: date.Equal(c.Today), Outside: date.Month() != c.Month.Month(), Column: column,
			Direction: widgetDirection(w), CustomContent: c.PaintDay != nil, RangeComplete: c.Mode == CalendarRange && len(c.Selected) == 2}
		if ui.skinPart(r, &part) {
			if c.PaintDay != nil {
				r.opacity(part.ContentOpacity, func() { r.clip(b, 0, func() { c.PaintDay(r, b, day) }) })
			}
			return
		}
	}
	r.control(b, r.Theme.Corner(RadiusMD), s, func() {
		bg, fg := r.variant(Ghost, s)
		radius := r.Theme.Corner(RadiusMD)
		if date.Equal(c.Today) {
			bg, fg = r.Theme.Accent, r.Theme.AccentForeground
		}
		if selected {
			bg, fg = r.Theme.Primary, r.Theme.PrimaryForeground
		}
		if middle {
			bg, fg, radius = r.Theme.Accent, r.Theme.AccentForeground, 0
			if column == 0 || column == 6 {
				radius = r.Theme.Corner(RadiusMD)
			}
		}
		if start || end {
			r.Fill(b, r.Theme.Corner(RadiusMD), r.Theme.Accent)
			if start && !end {
				r.Fill(Rect{b.X + b.W/2, b.Y, b.W / 2, b.H}, 0, r.Theme.Accent)
			} else if end && !start {
				r.Fill(Rect{b.X, b.Y, b.W / 2, b.H}, 0, r.Theme.Accent)
			}
			radius = r.Theme.Corner(RadiusMD)
		}
		if date.Month() != c.Month.Month() || s.Disabled {
			fg = r.Theme.MutedForeground
		}
		r.Fill(b, radius, bg)
		if middle && radius > 0 {
			// Round the row's outer corners while joining the next day.
			inner := Rect{b.X, b.Y, b.W / 2, b.H}
			if column == 0 {
				inner.X += b.W / 2
			}
			r.Fill(inner, 0, bg)
		}
		if s.Focused {
			r.Border(b, radius, 1, r.Theme.Ring)
		}
		if c.PaintDay != nil {
			r.clip(b, 0, func() {
				c.PaintDay(r, b, CalendarDayState{Date: date, Selected: selected, RangeStart: start, RangeEnd: end, RangeMiddle: middle, State: s})
			})
		} else {
			r.Text(b, label, 14, 400, fg, true)
		}
	})
}
