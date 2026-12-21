package fluidui

import (
	"fmt"
	"math"
	"testing"
	"time"
)

type calendarVariantFixture struct {
	Name, Month                            string
	Direction                              Direction
	Size, Width                            float64
	Weeks, ISO, HideNavigation, FixedWeeks bool
	WeekStart                              time.Weekday
	FirstWeek                              int
}

type calendarVariantState struct {
	Name, Theme, Step, Caption string
	Bounds                     Rect
	Navigation                 []Rect
	Weekdays, Weeks, Days      []calendarBrowserLabel
}

func (f calendarVariantFixture) options(t *testing.T) CalendarOptions {
	return CalendarOptions{Month: calendarNavigationDate(t, f.Month), Today: testDate(2026, 10, 4),
		Selected: []time.Time{testDate(2026, 10, 15)}, CellSize: f.Size, ShowWeekNumbers: f.Weeks,
		ISOWeek: f.ISO, WeekStartsOn: f.WeekStart, FirstWeekContainsDate: f.FirstWeek,
		HideNavigation: f.HideNavigation, FixedWeeks: f.FixedWeeks}
}

func TestCalendarVariantsMatchBrowser(t *testing.T) {
	var fixtures []calendarVariantFixture
	var states []calendarVariantState
	readCalendarJSON(t, "testdata/calendar-variants.json", &fixtures)
	readCalendarJSON(t, "testdata/calendar-variants-browser.json", &states)
	wantStates := 0
	for _, f := range fixtures {
		wantStates += 2
		if !f.HideNavigation {
			wantStates += 2
		}
	}
	if len(states) != wantStates {
		t.Fatalf("browser states=%d want=%d", len(states), wantStates)
	}
	for _, state := range states {
		t.Run(state.Name+"/"+state.Theme+"/"+state.Step, func(t *testing.T) {
			for _, f := range fixtures {
				if f.Name == state.Name {
					checkCalendarVariant(t, f, state)
					return
				}
			}
			t.Fatal("unknown browser fixture")
		})
	}
}

func checkCalendarVariant(t *testing.T, f calendarVariantFixture, want calendarVariantState) {
	t.Helper()
	ui := NewUI()
	calendar := idNewCalendar("calendar", CalendarProps{Options: f.options(t)})
	width, _ := calendarSize(calendar.Widget)
	if f.Width > 0 {
		width = f.Width
	}
	calendar = calendar.Width(Px(width)).NoShrink()
	root := idNewDirection("dir", f.Direction, calendar).WithBounds(Rect{X: 20, Y: 30}).WithFlex(FlexStyle{Direction: Column, Width: Px(width), Height: Px(500)})
	if err := ui.AddTree(root); err != nil {
		t.Fatal(err)
	}
	if want.Step == "next" {
		ui.setCalendarMonth(calendar.Widget, calendar.Widget.Calendar.Month.AddDate(0, 1, 0), true)
	}
	if err := ui.Layout(Rect{W: 520, H: 560}); err != nil {
		t.Fatal(err)
	}
	w := calendar.Widget
	if got := ui.worldBounds(w); got != want.Bounds {
		t.Fatalf("layout=%+v browser=%+v", got, want.Bounds)
	}
	for i, delta := range []int{-1, 1} {
		button := ui.byID[calendarNavigationID(w, delta)]
		if button.Hidden != f.HideNavigation {
			t.Fatal("navigation visibility disagrees")
		}
		if !f.HideNavigation && ui.worldBounds(button) != want.Navigation[i] {
			t.Fatalf("navigation %d bounds=%+v browser=%+v", delta, ui.worldBounds(button), want.Navigation[i])
		}
	}
	theme := NeutralLight()
	if want.Theme == "dark" {
		theme = NeutralDark()
	}
	labels := calendarPaintLabels(t, ui, w, theme)
	expected := append(append(append([]calendarBrowserLabel{}, want.Weekdays...), want.Weeks...), want.Days...)
	if len(labels) != len(expected)+1 || labels[0].label != want.Caption {
		t.Fatalf("caption/count=%+v/%d", labels[0], len(labels))
	}
	for i, label := range expected {
		if labels[i+1].label != label.Text || labels[i+1].bounds != label.Bounds {
			t.Fatalf("label %d=%+v browser=%+v", i, labels[i+1], label)
		}
	}
	for i, day := range want.Days {
		x, y := day.Bounds.X+day.Bounds.W/2, day.Bounds.Y+day.Bounds.H/2
		if part := w.Calendar.partAt(ui.worldBounds(w), x, y, f.Direction); part != i {
			t.Fatalf("day %s hit=%d want=%d", day.Date, part, i)
		}
	}
	for _, week := range want.Weeks {
		if part := w.Calendar.partAt(ui.worldBounds(w), week.Bounds.X+week.Bounds.W/2, week.Bounds.Y+week.Bounds.H/2, f.Direction); part != calendarNoPart {
			t.Fatal("week number is an interactive day")
		}
	}
}

func TestCalendarVariantValidationAndFormatters(t *testing.T) {
	for _, options := range []CalendarOptions{{CellSize: -1}, {CellSize: 513}, {CellSize: math.Inf(1)}, {CellSize: math.NaN()}, {FirstWeekContainsDate: -1}, {FirstWeekContainsDate: 8}} {
		if err := NewUI().AddTree(idNewCalendar("bad", CalendarProps{Options: options})); err == nil {
			t.Fatalf("accepted invalid calendar: %+v", options)
		}
	}
	legacy := CalendarOptions{FormatMonth: func(time.Time) string { return "legacy month" }, FormatWeekday: func(time.Weekday) string { return "legacy weekday" }, FormatDay: func(time.Time) string { return "legacy day" }, WeekNumber: func(time.Time) string { return "legacy week" }}
	date := testDate(2026, 10, 1)
	if got := fmt.Sprint(legacy.monthLabel(date), legacy.weekdayLabel(time.Thursday), legacy.dayLabel(date), legacy.weekLabel(date)); got != "legacy monthlegacy weekdaylegacy daylegacy week" {
		t.Fatal(got)
	}
	legacy.Formatters = CalendarFormatters{Caption: func(time.Time) string { return "" }, Weekday: func(time.Weekday) string { return "" }, Day: func(time.Time) string { return "" }, WeekNumber: func(time.Time) string { return "" }}
	if legacy.monthLabel(date)+legacy.weekdayLabel(time.Thursday)+legacy.dayLabel(date)+legacy.weekLabel(date) != "" {
		t.Fatal("grouped formatters did not take precedence")
	}
}
