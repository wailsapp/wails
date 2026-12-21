package fluidui

import (
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"
)

type calendarFormatFixture struct {
	Name, Month, Digits string
	Direction           Direction
	WeekStartsOn        time.Weekday
	Months, Weekdays    []string
}

func (f calendarFormatFixture) formatters() CalendarFormatters {
	number := func(n int) string {
		return strings.Map(func(r rune) rune {
			if f.Digits != "" && r >= '0' && r <= '9' {
				return []rune(f.Digits)[r-'0']
			}
			return r
		}, strconv.Itoa(n))
	}
	var formatters CalendarFormatters
	if len(f.Months) != 0 {
		formatters.Caption = func(date time.Time) string { return f.Months[date.Month()-1] + " " + number(date.Year()) }
	}
	if len(f.Weekdays) != 0 {
		formatters.Weekday = func(day time.Weekday) string { return f.Weekdays[day] }
	}
	if f.Digits != "" {
		formatters.Day = func(date time.Time) string { return number(date.Day()) }
	}
	return formatters
}

type calendarBrowserLabel struct {
	Text, Date string
	Bounds     Rect
	Selected   bool
}

type calendarBrowserState struct {
	Name, Theme, Step, Caption string
	Weekdays, Days             []calendarBrowserLabel
}

func readCalendarJSON(t *testing.T, path string, into any) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, into); err != nil {
		t.Fatal(err)
	}
}

func calendarPaintLabels(t *testing.T, ui *UI, w *Widget, theme Theme) []calendarTextRecord {
	t.Helper()
	gpu := &calendarDirectionGPU{recordingGPU: recordingGPU{opacity: 1}}
	r, err := newGPURenderer(400, 400, 1, theme, gpu)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	ui.drawControl(r, w)
	return gpu.text
}

func TestCalendarFormattersBrowserParity(t *testing.T) {
	var fixtures []calendarFormatFixture
	var states []calendarBrowserState
	readCalendarJSON(t, "testdata/calendar-formatting.json", &fixtures)
	readCalendarJSON(t, "testdata/calendar-formatting-browser.json", &states)
	if len(states) != len(fixtures)*6 {
		t.Fatalf("browser states=%d, want light/dark initial/next/returned for %d fixtures", len(states), len(fixtures))
	}
	for _, f := range fixtures {
		for _, theme := range []string{"light", "dark"} {
			t.Run(f.Name+"/"+theme, func(t *testing.T) {
				checkCalendarFormatting(t, f, theme, states)
			})
		}
	}
}

func checkCalendarFormatting(t *testing.T, f calendarFormatFixture, themeName string, states []calendarBrowserState) {
	t.Helper()
	month, err := time.Parse("2006-01-02", f.Month)
	if err != nil {
		t.Fatal(err)
	}
	selected := month.AddDate(0, 0, 14)
	ui := NewUI()
	calendar := idNewCalendar("calendar", CalendarProps{Options: CalendarOptions{
		Month: month, Today: testDate(2026, 10, 4), Selected: []time.Time{selected},
		WeekStartsOn: f.WeekStartsOn, Formatters: f.formatters(),
	}}).WithBounds(Rect{20, 30, 248, 331.1875})
	if err := ui.AddTree(idNewDirection("dir", f.Direction, calendar)); err != nil {
		t.Fatal(err)
	}
	w := calendar.Widget
	theme := NeutralLight()
	if themeName == "dark" {
		theme = NeutralDark()
	}
	for _, state := range states {
		if state.Name != f.Name || state.Theme != themeName {
			continue
		}
		if state.Step != "initial" {
			delta := 1
			if state.Step == "returned" {
				delta = -1
			}
			b := calendarNavBounds(w.Bounds, delta, f.Direction)
			ui.PointerDown(b.X+16, b.Y+16)
			ui.PointerUp(b.X+16, b.Y+16)
		}
		checkCalendarBrowserPaint(t, ui, w, theme, state)
	}
	if !w.Calendar.Month.Equal(month) || len(w.Calendar.Selected) != 1 || !w.Calendar.Selected[0].Equal(selected) {
		t.Fatal("formatters changed month navigation or selected date")
	}
	checkCalendarFormattedSelection(t, ui, w, selected)
}

func checkCalendarFormattedSelection(t *testing.T, ui *UI, w *Widget, selected time.Time) {
	t.Helper()
	if err := ui.Focus(w.ID); err != nil {
		t.Fatal(err)
	}
	key := KeyRight
	if widgetDirection(w) == RightToLeft {
		key = KeyLeft
	}
	ui.KeyDown(key, false)
	ui.KeyDown(KeyEnter, false)
	if len(w.Calendar.Selected) != 1 || !w.Calendar.Selected[0].Equal(selected.AddDate(0, 0, 1)) {
		t.Fatal("localised keyboard selection did not select the 16th")
	}
	clickCalendarDate(t, ui, w, selected.AddDate(0, 0, 2))
	if len(w.Calendar.Selected) != 1 || !w.Calendar.Selected[0].Equal(selected.AddDate(0, 0, 2)) {
		t.Fatal("localised pointer selection did not select the 17th")
	}
}

func checkCalendarBrowserPaint(t *testing.T, ui *UI, w *Widget, theme Theme, state calendarBrowserState) {
	t.Helper()
	labels := calendarPaintLabels(t, ui, w, theme)
	if len(labels) != 1+len(state.Weekdays)+len(state.Days) || labels[0].label != state.Caption {
		t.Fatalf("%s caption/count: got %q/%d want %q/%d", state.Step, labels[0].label, len(labels), state.Caption, 1+len(state.Weekdays)+len(state.Days))
	}
	want := append(append([]calendarBrowserLabel{}, state.Weekdays...), state.Days...)
	for i, label := range want {
		if labels[i+1].label != label.Text || labels[i+1].bounds != label.Bounds {
			t.Fatalf("%s label %d: got %+v want %+v", state.Step, i, labels[i+1], label)
		}
		if label.Date == "" {
			continue
		}
		date, err := time.Parse("2006-01-02", label.Date)
		if err != nil {
			t.Fatal(err)
		}
		if selected, _, _, _ := w.Calendar.selected(date); selected != label.Selected {
			t.Fatalf("%s selected=%v, want %v", label.Date, selected, label.Selected)
		}
		b := label.Bounds
		if hit := w.Calendar.partAt(w.Bounds, b.X+b.W/2, b.Y+b.H/2, widgetDirection(w)); hit != i-7 {
			t.Fatalf("%s browser day bounds hit native cell %d instead of %d", label.Date, hit, i-7)
		}
	}
}

func TestCalendarFormattersCivilDatesAndRepaint(t *testing.T) {
	var caption time.Time
	var days []time.Time
	month := time.Date(2026, 10, 31, 23, 30, 0, 0, time.FixedZone("west", -10*60*60))
	ui, w := calendarFixture(t, &CalendarOptions{Month: month, Formatters: CalendarFormatters{
		Caption: func(date time.Time) string { caption = date; return "" },
		Weekday: func(time.Weekday) string { return "" },
		Day:     func(date time.Time) string { days = append(days, date); return "" },
	}})
	labels := calendarPaintLabels(t, ui, w, NeutralLight())
	for _, label := range labels {
		if label.label != "" {
			t.Fatalf("explicit empty formatter fell back to %q", label.label)
		}
	}
	if caption != testDate(2026, 10, 1) || len(days) != 35 || days[0] != testDate(2026, 9, 27) || days[34] != testDate(2026, 10, 31) {
		t.Fatalf("callbacks did not receive civil dates: caption=%s days=%v", caption, days)
	}
	for _, day := range days {
		if day.Location() != time.UTC || day.Hour() != 0 || day.Minute() != 0 || day.Second() != 0 || day.Nanosecond() != 0 {
			t.Fatalf("non-UTC-midnight callback: %s", day)
		}
	}
	w.Calendar.Formatters = CalendarFormatters{}
	labels = calendarPaintLabels(t, ui, w, NeutralLight())
	if labels[0].label != "October 2026" || labels[1].label != "Su" || labels[8].label != "27" {
		t.Fatal("reset formatters did not restore defaults on repaint")
	}
}

func TestDatePickerCalendarFormattersAndTriggerFormat(t *testing.T) {
	selected := testDate(2026, 10, 15)
	options := CalendarOptions{Today: selected, Selected: []time.Time{selected}, Formatters: CalendarFormatters{
		Caption: func(date time.Time) string { return date.Format("2006/01") },
		Day:     func(date time.Time) string { return fmt.Sprintf("[%d]", date.Day()) },
	}}
	picker := idNewDatePicker("date", DatePickerProps{Options: DatePickerOptions{Calendar: options}}).WithBounds(Rect{32, 70, 172, 36})
	standalone := idNewCalendar("calendar", CalendarProps{Options: options}).WithBounds(Rect{300, 20, 248, 331.1875})
	options.Formatters.Caption = func(time.Time) string { return "mutated" }
	options.Selected[0] = testDate(2000, 1, 1)
	ui := NewUI()
	ui.Viewport = Rect{W: 772, H: 636}
	if err := ui.AddTree(picker, standalone); err != nil {
		t.Fatal(err)
	}
	if got := datePickerLabel(picker.Widget); got != "October 15, 2026" {
		t.Fatalf("calendar formatting changed trigger: %q", got)
	}
	if err := ui.OpenDatePicker(picker.Widget.ID); err != nil {
		t.Fatal(err)
	}
	popup := ui.byID["date::calendar"]
	for _, w := range []*Widget{popup, standalone.Widget} {
		labels := calendarPaintLabels(t, ui, w, NeutralDark())
		if labels[0].label != "2026/10" || labels[1].label != "Su" || labels[8].label != "[27]" || w.Calendar.Selected[0] != selected {
			t.Fatalf("%s did not preserve independent constructor options", w.ID)
		}
	}
	picker.Widget.DatePicker.Format = func(selection CalendarSelection) string { return selection.Dates[0].Format("02/01/2006") }
	clickCalendarDate(t, ui, popup, selected.AddDate(0, 0, 1))
	if picker.Widget.Open || datePickerLabel(picker.Widget) != "16/10/2026" || standalone.Widget.Calendar.Selected[0] != selected {
		t.Fatal("localised picker did not select/close/update its independent trigger")
	}
}
