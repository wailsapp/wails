package fluidui

import (
	"fmt"
	"testing"
	"time"
)

func calendarControlsFixture(t *testing.T, props CalendarControlsProps) (*UI, *Widget, *Widget, *Widget) {
	t.Helper()
	ui := NewUI()
	r, _ := gpuRoutingRenderer(t, 520, 560, 1, NeutralLight())
	ui.MeasureWidget = r.MeasureWidget
	root := idNewCalendarControls("date", props).WithFlex(FlexStyle{Direction: Column, Gap: 8, Width: Px(320), Height: Px(530)})
	if err := ui.AddTree(root); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 520, H: 560}); err != nil {
		t.Fatal(err)
	}
	return ui, ui.byID["date::calendar"], ui.byID["date::month"], ui.byID["date::year"]
}

func TestCalendarControlsLimitsAndImmediateSynchronization(t *testing.T) {
	props := CalendarControlsProps{StartYear: 2025, EndYear: 2027, CalendarProps: CalendarProps{Options: CalendarOptions{
		Today: testDate(2026, 10, 15), Selected: []time.Time{testDate(2026, 10, 15)}, MinDate: testDate(2025, 11, 10), MaxDate: testDate(2027, 2, 4), ShowWeekNumbers: true,
	}}}
	ui, calendar, month, year := calendarControlsFixture(t, props)
	var changes []time.Time
	callback := calendar.OnEvent
	calendar.OnEvent = func(e Event) {
		callback(e)
		if e.Type == CalendarMonthChange {
			date := e.Value.(time.Time)
			if month.Choice != fmt.Sprint(int(date.Month())) || year.Choice != fmt.Sprint(date.Year()) {
				t.Fatal("callback saw stale selectors")
			}
			changes = append(changes, date)
		}
	}
	if err := ui.OpenSelect(year.ID); err != nil {
		t.Fatal(err)
	}
	ui.chooseSelect(2)
	if calendar.Calendar.Month != testDate(2027, 2, 1) || month.Choice != "2" || year.Choice != "2027" || len(changes) != 1 {
		t.Fatalf("bounded year change=%s choices=%s/%s", calendar.Calendar.Month, month.Choice, year.Choice)
	}
	if !month.Options[2].Disabled || month.Options[0].Disabled {
		t.Fatal("months beyond maximum date remain selectable")
	}
	if err := ui.OpenSelect(month.ID); err != nil {
		t.Fatal(err)
	}
	ui.chooseSelect(9)
	if ui.selectMenu == nil || len(changes) != 1 {
		t.Fatal("disabled month activated")
	}
	ui.chooseSelect(0)
	if calendar.Calendar.Month != testDate(2027, 1, 1) || month.Choice != "1" {
		t.Fatal("month selector did not update")
	}
	if err := ui.SetCalendarMonth(calendar.ID, testDate(2025, 1, 1)); err != nil {
		t.Fatal(err)
	}
	if calendar.Calendar.Month != testDate(2025, 11, 1) || month.Choice != "11" || !month.Options[9].Disabled {
		t.Fatal("programmatic change did not clamp and synchronise")
	}
	if got := calendar.Calendar.Selected; len(got) != 1 || got[0] != testDate(2026, 10, 15) {
		t.Fatal("caption navigation changed selection")
	}
	ui.Blur()
	for _, want := range []string{month.ID, year.ID, calendar.ID} {
		ui.KeyDown(KeyTab, false)
		if ui.Focused() != want {
			t.Fatalf("Tab focus=%q want=%q", ui.Focused(), want)
		}
	}
	ui.KeyDown(KeyPageDown, false)
	if month.Choice != "12" {
		t.Fatal("keyboard month navigation left selectors stale")
	}
	calendar.Disabled = true
	if err := ui.Layout(ui.Viewport); err != nil {
		t.Fatal(err)
	}
	if err := ui.OpenSelect(month.ID); err == nil {
		t.Fatal("disabled calendar left caption editable")
	}
}

func TestCalendarControlsCallbackReentrancy(t *testing.T) {
	ui, calendar, month, year := calendarControlsFixture(t, CalendarControlsProps{StartYear: 2025, EndYear: 2027, CalendarProps: CalendarProps{Options: CalendarOptions{Today: testDate(2026, 10, 15)}}})
	callback := calendar.OnEvent
	redirected := false
	calendar.OnEvent = func(e Event) {
		callback(e)
		if e.Type == CalendarMonthChange && !redirected {
			redirected = true
			if err := ui.SetCalendarMonth(calendar.ID, testDate(2025, 12, 1)); err != nil {
				t.Fatal(err)
			}
		}
	}
	if err := ui.OpenSelect(month.ID); err != nil {
		t.Fatal(err)
	}
	ui.chooseSelect(1)
	if calendar.Calendar.Month != testDate(2025, 12, 1) || month.Choice != "12" || year.Choice != "2025" {
		t.Fatal("outer event overwrote callback navigation")
	}
	calendar.OnEvent = func(e Event) {
		if e.Type != CalendarMonthChange {
			return
		}
		if err := ui.Remove("date"); err != nil {
			t.Fatal(err)
		}
		if err := ui.AddTree(idNewCalendarControls("date", CalendarControlsProps{CalendarProps: CalendarProps{Options: CalendarOptions{Today: testDate(2027, 6, 1)}}})); err != nil {
			t.Fatal(err)
		}
	}
	if err := ui.OpenSelect(month.ID); err != nil {
		t.Fatal(err)
	}
	ui.chooseSelect(10)
	if got := ui.byID[calendar.ID]; got == calendar || got.Calendar.Month != testDate(2027, 6, 1) {
		t.Fatal("old selector mutated replacement calendar")
	}
}

func TestCalendarControlsRejectInvalidRangesWithoutPartialTree(t *testing.T) {
	for _, props := range []CalendarControlsProps{
		{StartYear: 2027, EndYear: 2025}, {StartYear: -1}, {EndYear: 10000}, {MonthNames: []string{"January"}},
		{StartYear: 2025, EndYear: 2026, CalendarProps: CalendarProps{Options: CalendarOptions{MinDate: testDate(2027, 1, 1)}}},
	} {
		ui := NewUI()
		if err := ui.AddTree(idNewCalendarControls("date", props)); err == nil || len(ui.widgets) != 0 {
			t.Fatalf("invalid controls registered: error=%v widgets=%d", err, len(ui.widgets))
		}
	}
}

func TestCalendarControlsCaptionPositionAndPointer(t *testing.T) {
	for _, direction := range []Direction{LeftToRight, RightToLeft} {
		for _, size := range []float64{24, 32, 40} {
			t.Run(fmt.Sprintf("%s/%g", direction, size), func(t *testing.T) {
				ui := NewUI()
				r, _ := gpuRoutingRenderer(t, 520, 560, 1, NeutralLight())
				ui.MeasureWidget = r.MeasureWidget
				controls := idNewCalendarControls("date", CalendarControlsProps{StartYear: 2025, EndYear: 2027,
					CalendarProps: CalendarProps{Options: CalendarOptions{Today: testDate(2026, 10, 15), CellSize: size}}}).Width(Px(300)).NoShrink()
				if err := ui.AddTree(idNewDirection("dir", direction, controls)); err != nil {
					t.Fatal(err)
				}
				if err := ui.Layout(Rect{W: 320, H: 530}); err != nil {
					t.Fatal(err)
				}
				calendar, month, year := ui.byID["date::calendar"], ui.byID["date::month"], ui.byID["date::year"]
				box, m, y := ui.worldBounds(calendar), ui.worldBounds(month), ui.worldBounds(year)
				if m.Y+m.H/2 != box.Y+calendarPadding+size/2 || y.Y != m.Y || m.X < box.X || y.X < box.X || m.X+m.W > box.X+box.W || y.X+y.W > box.X+box.W {
					t.Fatalf("caption escaped header: calendar=%+v month=%+v year=%+v", box, m, y)
				}
				if (m.X < y.X) != (direction == LeftToRight) {
					t.Fatal("caption order ignored direction")
				}
				for _, selector := range []*Widget{month, year} {
					width, _ := r.Measure(selectLabel(selector), 14, 400)
					if selector.Bounds.W-selectTriggerReservedWidth < width {
						t.Fatal("caption trigger clips its selected label")
					}
				}
				ui.PointerDown(y.X+y.W/2, y.Y+y.H/2)
				ui.PointerUp(y.X+y.W/2, y.Y+y.H/2)
				if ui.selectMenu == nil || ui.selectMenu.owner != year.ID {
					t.Fatal("calendar surface intercepted caption pointer input")
				}
				ui.CloseSelect()
				labels := calendarPaintLabels(t, ui, calendar, NeutralLight())
				for _, label := range labels {
					if label.label == "October 2026" {
						t.Fatal("caption controls left a duplicate month label underneath")
					}
				}
			})
		}
	}
}

func TestCalendarMonthCallbackObservesFinalNavigationFocus(t *testing.T) {
	ui, w := calendarFixture(t, &CalendarOptions{Today: testDate(2026, 10, 15)})
	w.Calendar.lastFocusedDate = testDate(2026, 11, 21)
	called := false
	w.OnEvent = func(e Event) {
		if e.Type != CalendarMonthChange {
			return
		}
		called = true
		if w.Calendar.focusedDate != testDate(2026, 11, 21) {
			t.Fatal("month event preceded final arrow focus")
		}
		w.Calendar.focusedDate = testDate(2026, 11, 25)
	}
	if err := ui.Focus(calendarNavigationID(w, 1)); err != nil {
		t.Fatal(err)
	}
	ui.KeyDown(KeyEnter, false)
	if !called || w.Calendar.focusedDate != testDate(2026, 11, 25) {
		t.Fatal("arrow overwrote callback focus")
	}
}

func TestDatePickerRevealUsesCalendarVariantGeometry(t *testing.T) {
	for _, direction := range []Direction{LeftToRight, RightToLeft} {
		for _, weeks := range []bool{false, true} {
			for _, size := range []float64{32, 44} {
				t.Run(fmt.Sprintf("%s/weeks=%v/size=%g", direction, weeks, size), func(t *testing.T) {
					ui := NewUI()
					picker := &Widget{ID: "date", Kind: DatePickerKind, Bounds: Rect{W: 140, H: 36},
						DatePicker: &DatePickerOptions{Calendar: CalendarOptions{
							Today: testDate(2026, time.October, 15), ShowWeekNumbers: weeks, CellSize: size,
						}}}
					if err := ui.AddTree(idNewDirection("direction", direction, Element{Widget: picker})); err != nil {
						t.Fatal(err)
					}
					if err := ui.Layout(Rect{W: 160, H: 220}); err != nil {
						t.Fatal(err)
					}
					if err := ui.OpenDatePicker(picker.ID); err != nil {
						t.Fatal(err)
					}
					calendar := ui.byID[picker.ID+"::calendar"]
					viewport := ui.byID[picker.ID+"::viewport"]
					for day := 1; day <= 31; day++ {
						calendar.Calendar.focusedDate = testDate(2026, time.October, day)
						ui.layoutDatePickers()
						start, _ := calendar.Calendar.grid()
						index := int(calendar.Calendar.focusedDate.Sub(start).Hours() / 24)
						cell := ui.calendarDayBounds(calendar, ui.worldBounds(calendar), index)
						view := ui.scrollViewport(viewport)
						if cell.X < view.X-.01 || cell.Y < view.Y-.01 || cell.X+cell.W > view.X+view.W+.01 || cell.Y+cell.H > view.Y+view.H+.01 {
							t.Fatalf("day %d is clipped: cell=%+v viewport=%+v", day, cell, view)
						}
					}
				})
			}
		}
	}
}
