package fluidui

import (
	"testing"
	"time"
)

func testDate(year int, month time.Month, day int) time.Time {
	return time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
}

func calendarFixture(t *testing.T, options *CalendarOptions) (*UI, *Widget) {
	t.Helper()
	ui := NewUI()
	if options == nil {
		options = &CalendarOptions{}
	}
	if options.Today.IsZero() {
		options.Today = testDate(2024, time.February, 29)
	}
	w := &Widget{ID: "calendar", Kind: CalendarKind, Bounds: Rect{20, 30, 248, 331.1875}, Calendar: options}
	addWidget(t, ui, w)
	return ui, w
}

func clickCalendarDate(t *testing.T, ui *UI, w *Widget, date time.Time) {
	t.Helper()
	first, rows := w.Calendar.grid()
	for index := 0; index < rows*7; index++ {
		if first.AddDate(0, 0, index).Equal(date) {
			b := calendarCellBounds(ui.worldBounds(w), index, widgetDirection(w))
			ui.PointerDown(b.X+b.W/2, b.Y+b.H/2)
			ui.PointerUp(b.X+b.W/2, b.Y+b.H/2)
			return
		}
	}
	t.Fatalf("date %s is not in displayed month grid", date)
}

func TestCalendarPointerSingleSelectionAndCopiedEvents(t *testing.T) {
	ui, w := calendarFixture(t, nil)
	var events []CalendarSelection
	ui.OnEvent = func(e Event) {
		if e.Type == Change {
			events = append(events, e.Value.(CalendarSelection))
		}
	}
	leap := testDate(2024, time.February, 29)
	clickCalendarDate(t, ui, w, leap)
	if ui.focused != w.ID || len(events) != 1 || events[0].Mode != CalendarSingle || !events[0].Dates[0].Equal(leap) {
		t.Fatalf("pointer selection did not focus and emit selected day: %+v", events)
	}
	events[0].Dates[0] = testDate(2020, time.January, 1)
	state, _ := ui.CalendarSelection(w.ID)
	if !state.Dates[0].Equal(leap) {
		t.Fatal("event consumer mutated calendar selection")
	}
	clickCalendarDate(t, ui, w, leap)
	if len(w.Calendar.Selected) != 0 || len(events) != 2 {
		t.Fatal("single selection did not toggle off")
	}
	w.Calendar.Required = true
	clickCalendarDate(t, ui, w, leap)
	clickCalendarDate(t, ui, w, leap)
	if len(w.Calendar.Selected) != 1 || len(events) != 3 {
		t.Fatal("required single date was cleared or emitted redundant Change")
	}
}

func TestCalendarKeyboardLeapMonthsWeekBoundariesAndDisabledSkipping(t *testing.T) {
	ui, w := calendarFixture(t, &CalendarOptions{Month: testDate(2024, time.January, 1),
		Selected: []time.Time{testDate(2024, time.January, 31)}, WeekStartsOn: time.Monday,
		DisabledDate: func(d time.Time) bool { return d.Weekday() == time.Saturday || d.Weekday() == time.Sunday }})
	ui.setFocus(w, true)
	ui.KeyDown(KeyPageDown, false)
	if !w.Calendar.focusedDate.Equal(testDate(2024, time.February, 29)) {
		t.Fatalf("January 31 did not clamp to leap day: %s", w.Calendar.focusedDate)
	}
	ui.KeyDown(KeyPageDown, true)
	if !w.Calendar.focusedDate.Equal(testDate(2025, time.February, 28)) {
		t.Fatalf("year navigation did not clamp leap day: %s", w.Calendar.focusedDate)
	}
	ui.KeyDown(KeyRight, false)
	if !w.Calendar.focusedDate.Equal(testDate(2025, time.March, 3)) {
		t.Fatalf("arrow did not skip disabled weekend and change month: %s", w.Calendar.focusedDate)
	}
	ui.KeyDown(KeyEnd, false)
	if !w.Calendar.focusedDate.Equal(testDate(2025, time.March, 7)) {
		t.Fatalf("End did not find the week's last enabled date: %s", w.Calendar.focusedDate)
	}
	ui.KeyDown(KeyHome, false)
	if !w.Calendar.focusedDate.Equal(testDate(2025, time.March, 3)) {
		t.Fatalf("Home did not respect Monday week start: %s", w.Calendar.focusedDate)
	}
	ui.KeyDown(KeyEnter, false)
	if !w.Calendar.Selected[0].Equal(testDate(2025, time.March, 3)) || !ui.focusVisible {
		t.Fatal("Enter did not select the keyboard-focused day")
	}
}

func TestCalendarLimitsDisabledDatesAndCancelledPointer(t *testing.T) {
	ui, w := calendarFixture(t, &CalendarOptions{MinDate: testDate(2024, time.February, 10), MaxDate: testDate(2024, time.February, 20)})
	clickCalendarDate(t, ui, w, testDate(2024, time.February, 9))
	if len(w.Calendar.Selected) != 0 {
		t.Fatal("pointer selected a disabled day")
	}
	if err := ui.SetCalendarSelection(w.ID, testDate(2024, time.February, 21)); err == nil {
		t.Fatal("programmatic selection ignored date limits")
	}
	first, _ := w.Calendar.grid()
	i := int(testDate(2024, time.February, 15).Sub(first).Hours() / 24)
	b := calendarCellBounds(ui.worldBounds(w), i, widgetDirection(w))
	ui.PointerDown(b.X+16, b.Y+16)
	ui.CancelPointer()
	ui.PointerUp(b.X+16, b.Y+16)
	if len(w.Calendar.Selected) != 0 {
		t.Fatal("cancelled pointer gesture selected a date")
	}
	ui.PointerDown(b.X+16, b.Y+16)
	ui.PointerUp(b.X+48, b.Y+16)
	if len(w.Calendar.Selected) != 0 {
		t.Fatal("releasing over a different date selected it")
	}
	ui.setFocus(w, true)
	w.Calendar.focusedDate = testDate(2024, time.February, 20)
	ui.KeyDown(KeyRight, false)
	ui.KeyDown(KeyPageDown, false)
	if !w.Calendar.focusedDate.Equal(testDate(2024, time.February, 20)) || w.Calendar.Month.Month() != time.February {
		t.Fatal("keyboard navigation escaped maximum date/month")
	}
}

func TestCalendarRangeSelectionIncludesEndpointsAndExcludesDisabled(t *testing.T) {
	ui, w := calendarFixture(t, &CalendarOptions{Mode: CalendarRange, ExcludeDisabled: true,
		DisabledDate: func(d time.Time) bool { return d.Day() == 15 }})
	clickCalendarDate(t, ui, w, testDate(2024, time.February, 12))
	clickCalendarDate(t, ui, w, testDate(2024, time.February, 18))
	state, _ := ui.CalendarSelection(w.ID)
	if len(state.Dates) != 1 || !state.From.Equal(testDate(2024, time.February, 18)) || !state.To.IsZero() {
		t.Fatalf("crossing a disabled day should restart the range: %+v", state)
	}
	clickCalendarDate(t, ui, w, testDate(2024, time.February, 16))
	state, _ = ui.CalendarSelection(w.ID)
	if !state.From.Equal(testDate(2024, time.February, 16)) || !state.To.Equal(testDate(2024, time.February, 18)) {
		t.Fatalf("reverse range did not sort its inclusive endpoints: %+v", state)
	}
	_ = ui.SetCalendarSelection(w.ID)
	clickCalendarDate(t, ui, w, testDate(2024, time.February, 20))
	state, _ = ui.CalendarSelection(w.ID)
	if len(state.Dates) != 2 || !state.From.Equal(state.To) {
		t.Fatalf("a one-day range must retain a completed end: %+v", state)
	}
	clickCalendarDate(t, ui, w, testDate(2024, time.February, 20))
	if len(w.Calendar.Selected) != 0 {
		t.Fatal("clicking the selected one-day range should clear it")
	}
	if err := ui.SetCalendarSelection(w.ID, testDate(2024, time.February, 14), testDate(2024, time.February, 16)); err == nil {
		t.Fatal("programmatic range selection crossed a disabled day")
	}
}

func TestCalendarMultipleCivilDatesAndSelectionPersistence(t *testing.T) {
	local := time.FixedZone("UTC+13", 13*60*60)
	ui, w := calendarFixture(t, &CalendarOptions{Mode: CalendarMultiple,
		Selected: []time.Time{time.Date(2024, time.February, 22, 23, 59, 0, 0, local)}})
	clickCalendarDate(t, ui, w, testDate(2024, time.February, 10))
	if err := ui.SetCalendarMonth(w.ID, testDate(2024, time.March, 1)); err != nil {
		t.Fatal(err)
	}
	clickCalendarDate(t, ui, w, testDate(2024, time.March, 5))
	if len(w.Calendar.Selected) != 3 || !w.Calendar.Selected[1].Equal(testDate(2024, time.February, 22)) {
		t.Fatalf("civil date or selections changed while navigating: %+v", w.Calendar.Selected)
	}
	clickCalendarDate(t, ui, w, testDate(2024, time.March, 5))
	if len(w.Calendar.Selected) != 2 {
		t.Fatal("multiple mode did not toggle a selected date")
	}
	_ = ui.SetCalendarSelection(w.ID, testDate(2024, time.February, 22), testDate(2024, time.February, 22))
	if len(w.Calendar.Selected) != 1 {
		t.Fatal("multiple mode retained duplicate dates")
	}
}

func TestCalendarOutsideDaysNavigationAndHiddenHitRegions(t *testing.T) {
	ui, w := calendarFixture(t, nil)
	clickCalendarDate(t, ui, w, testDate(2024, time.March, 1))
	if w.Calendar.Month.Month() != time.March || !w.Calendar.Selected[0].Equal(testDate(2024, time.March, 1)) {
		t.Fatal("selecting an outside day did not navigate to its month")
	}
	_ = ui.SetCalendarMonth(w.ID, testDate(2024, time.February, 1))
	w.Calendar.HideOutsideDays = true
	clickCalendarDate(t, ui, w, testDate(2024, time.January, 31))
	if w.Calendar.Month.Month() != time.February || !w.Calendar.Selected[0].Equal(testDate(2024, time.March, 1)) {
		t.Fatal("hidden outside day responded to a pointer click")
	}
	b := ui.worldBounds(w)
	ui.PointerDown(b.X+b.W-28, b.Y+28)
	ui.PointerUp(b.X+b.W-28, b.Y+28)
	if w.Calendar.Month.Month() != time.March {
		t.Fatal("next-month navigation button did not respond")
	}
	ui.PointerDown(b.X+28, b.Y+28)
	ui.PointerUp(b.X+28, b.Y+28)
	if w.Calendar.Month.Month() != time.February {
		t.Fatal("previous-month navigation button did not respond")
	}
}

func TestCalendarAllDisabledMonthKeepsFocusAndAllowsMonthNavigation(t *testing.T) {
	ui, w := calendarFixture(t, &CalendarOptions{DisabledDate: func(d time.Time) bool { return d.Month() == time.February }})
	ui.setFocus(w, true)
	ui.KeyDown(KeyRight, false)
	ui.KeyDown(KeyEnter, false)
	if len(w.Calendar.Selected) != 0 || !w.Calendar.focusedDate.IsZero() {
		t.Fatal("an all-disabled month acquired an enabled focused day")
	}
	ui.KeyDown(KeyPageDown, false)
	ui.KeyDown(KeyEnter, false)
	if len(w.Calendar.Selected) != 1 || w.Calendar.Selected[0].Month() != time.March {
		t.Fatal("keyboard could not navigate out of a disabled month")
	}
}

func TestCalendarValidationAndInitialization(t *testing.T) {
	for _, options := range []*CalendarOptions{
		{Mode: "invalid"}, {WeekStartsOn: 8},
		{MinDate: testDate(2024, time.March, 1), MaxDate: testDate(2024, time.February, 1)},
		{Mode: CalendarSingle, Selected: []time.Time{testDate(2024, time.February, 1), testDate(2024, time.February, 2)}},
		{Selected: []time.Time{{}}}, {Month: testDate(10000, time.January, 1)},
	} {
		if err := NewUI().Add(&Widget{ID: "invalid", Kind: CalendarKind, Calendar: options}); err == nil {
			t.Errorf("invalid calendar accepted: %+v", options)
		}
	}
	ui, w := calendarFixture(t, &CalendarOptions{Mode: CalendarRange, Selected: []time.Time{testDate(2024, time.February, 4), testDate(2024, time.February, 4)}})
	if len(w.Calendar.Selected) != 2 {
		t.Fatal("initialization collapsed a completed one-day range")
	}
	if _, err := ui.CalendarSelection("missing"); err == nil {
		t.Fatal("missing calendar accepted by selection API")
	}
	if err := ui.SetCalendarMonth(w.ID, time.Time{}); err == nil {
		t.Fatal("empty month accepted")
	}
}

func TestCalendarNaturalHeightTracksMonthRows(t *testing.T) {
	w := &Widget{ID: "calendar", Kind: CalendarKind, Calendar: &CalendarOptions{Month: testDate(2021, time.February, 1), Today: testDate(2021, time.February, 1)}}
	ui := testFlex(t, FlexStyle{Direction: Column, AlignItems: AlignStart}, w)
	ui.MeasureWidget = (&Renderer{}).MeasureWidget
	for _, scene := range []struct {
		month  time.Time
		height float64
	}{
		{testDate(2021, time.February, 1), 291.1875},
		{testDate(2026, time.February, 1), 251.1875},
		{testDate(2025, time.March, 1), 331.1875},
	} {
		_ = ui.SetCalendarMonth(w.ID, scene.month)
		layoutAt(t, ui, 500, 500)
		checkRect(t, ui, w.ID, Rect{W: 248, H: scene.height})
	}
	w.Calendar.FixedWeeks = true
	_ = ui.SetCalendarMonth(w.ID, testDate(2026, time.February, 1))
	layoutAt(t, ui, 500, 500)
	checkRect(t, ui, w.ID, Rect{W: 248, H: 331.1875})
}

func TestCalendarDisabledSearchAndResetRange(t *testing.T) {
	calls := 0
	ui, w := calendarFixture(t, &CalendarOptions{Selected: []time.Time{testDate(2024, time.February, 29)}, DisabledDate: func(d time.Time) bool {
		calls++
		return d.After(testDate(2024, time.February, 29))
	}})
	ui.setFocus(w, true)
	calls = 0
	ui.KeyDown(KeyRight, false)
	if calls > 367 || !w.Calendar.focusedDate.Equal(testDate(2024, time.February, 29)) {
		t.Fatalf("all-future-disabled navigation must remain bounded: calls=%d, focus=%s", calls, w.Calendar.focusedDate)
	}
	ui, w = calendarFixture(t, &CalendarOptions{Mode: CalendarRange, ResetOnSelect: true})
	clickCalendarDate(t, ui, w, testDate(2024, time.February, 12))
	state, _ := ui.CalendarSelection(w.ID)
	if len(state.Dates) != 1 || !state.To.IsZero() {
		t.Fatal("reset-on-select must start a pending range")
	}
	clickCalendarDate(t, ui, w, testDate(2024, time.February, 16))
	clickCalendarDate(t, ui, w, testDate(2024, time.February, 20))
	state, _ = ui.CalendarSelection(w.ID)
	if len(state.Dates) != 1 || !state.From.Equal(testDate(2024, time.February, 20)) {
		t.Fatal("reset-on-select must start a new pending range after completion")
	}
}

func TestCalendarReleaseOverOverlappingControlDoesNotSelect(t *testing.T) {
	ui, w := calendarFixture(t, nil)
	first, _ := w.Calendar.grid()
	index := int(testDate(2024, time.February, 15).Sub(first).Hours() / 24)
	b := calendarCellBounds(ui.worldBounds(w), index, widgetDirection(w))
	ui.PointerDown(b.X+16, b.Y+16)
	addWidget(t, ui, &Widget{ID: "overlap", Kind: ButtonKind, Bounds: b})
	ui.PointerUp(b.X+16, b.Y+16)
	if len(w.Calendar.Selected) != 0 {
		t.Fatal("calendar retained a click after another control occluded it")
	}
}
