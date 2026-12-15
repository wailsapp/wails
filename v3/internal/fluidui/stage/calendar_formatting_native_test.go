package stage

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

type calendarFormattingNativeCase struct {
	Name, Month, Digits string
	Direction           fluidui.Direction
	WeekStartsOn        time.Weekday
	Months, Weekdays    []string
}

type calendarFormattingNativeLabel struct {
	Text, Date string
	Bounds     fluidui.Rect
	Selected   bool
}

type calendarFormattingNativeState struct {
	Name, Theme, Step, Caption string
	Weekdays, Days             []calendarFormattingNativeLabel
}

func (tc calendarFormattingNativeCase) formatters() fluidui.CalendarFormatters {
	digits := []rune(tc.Digits)
	number := func(n int) string {
		return strings.Map(func(r rune) rune {
			if len(digits) == 10 && r >= '0' && r <= '9' {
				return digits[r-'0']
			}
			return r
		}, strconv.Itoa(n))
	}
	var f fluidui.CalendarFormatters
	if len(tc.Months) == 12 {
		f.Caption = func(date time.Time) string { return tc.Months[date.Month()-1] + " " + number(date.Year()) }
	}
	if len(tc.Weekdays) == 7 {
		f.Weekday = func(day time.Weekday) string { return tc.Weekdays[day] }
	}
	if len(digits) == 10 {
		f.Day = func(date time.Time) string { return number(date.Day()) }
	}
	return f
}

func TestCalendarFormattingNativeBrowserLabels(t *testing.T) {
	var cases []calendarFormattingNativeCase
	var states []calendarFormattingNativeState
	readCarouselSizingNativeJSON(t, "../../../pkg/fluidui/testdata/calendar-formatting.json", &cases)
	readCarouselSizingNativeJSON(t, "../../../pkg/fluidui/testdata/calendar-formatting-browser.json", &states)
	if len(cases) != 4 || len(states) != 24 {
		t.Fatalf("fixture contract changed: %d cases/%d states", len(cases), len(states))
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			runCalendarDirectionNative(t, func(t *testing.T, g *Stage, scope *fluidui.Widget) {
				replayCalendarFormattingNative(t, g, scope, tc, states)
			})
		})
	}
}

func replayCalendarFormattingNative(t *testing.T, g *Stage, scope *fluidui.Widget, tc calendarFormattingNativeCase, states []calendarFormattingNativeState) {
	t.Helper()
	scope.Direction = tc.Direction
	month := calendarDirectionNativeDate(t, tc.Month)
	selected := month.AddDate(0, 0, 14)
	w := addCalendarDirectionNative(t, g, "calendar", scope.ID, fluidui.CalendarOptions{Month: month, Selected: []time.Time{selected}, WeekStartsOn: tc.WeekStartsOn, Formatters: tc.formatters()})
	resizeCalendarNavigationNative(t, g, 400, 400)
	probe := recordCalendarFormattingNative(t, g)
	theme := "light"
	if g.Renderer.Theme.Dark {
		theme = "dark"
	}
	seen := 0
	for _, state := range states {
		if state.Name != tc.Name || state.Theme != theme {
			continue
		}
		if state.Step != "initial" {
			calendarFormattingNativeNavigate(t, g, state.Step)
		}
		probe.text = nil
		paintCalendarDirectionNative(t, g)
		checkCalendarFormattingNativeState(t, g, w, probe, state)
		seen++
	}
	if seen != 3 || w.Calendar.Month != month {
		t.Fatalf("navigation did not return to original month: states=%d month=%v", seen, w.Calendar.Month)
	}
	assertCalendarDirectionNativeSelection(t, g, w.ID, selected.Format("2006-01-02"))
	if !g.UI.FocusWidget(w.ID) {
		t.Fatal("formatted calendar did not accept grid focus")
	}
	key := fluidui.KeyRight
	if tc.Direction == fluidui.RightToLeft {
		key = fluidui.KeyLeft
	}
	g.UI.KeyDown(key, false)
	g.UI.KeyDown(fluidui.KeyEnter, false)
	assertCalendarDirectionNativeSelection(t, g, w.ID, selected.AddDate(0, 0, 1).Format("2006-01-02"))
	// The fixture's date-tagged bounds provide an independent pointer target.
	for _, state := range states {
		if state.Name == tc.Name && state.Theme == theme && state.Step == "returned" {
			clickCalendarFormattingNativeDay(t, g, state.Days, selected.AddDate(0, 0, 2).Format("2006-01-02"))
		}
	}
}

func calendarFormattingNativeNavigate(t *testing.T, g *Stage, step string) {
	t.Helper()
	id := "calendar::next"
	if step == "returned" {
		id = "calendar::previous"
	} else if step != "next" {
		t.Fatalf("unknown formatting step %q", step)
	}
	if !g.UI.FocusWidget(id) {
		t.Fatalf("formatted arrow %s did not accept focus", id)
	}
	g.UI.KeyDown(fluidui.KeyEnter, false)
	if carouselFocusNativeID(g.UI) != id {
		t.Fatal("formatted navigation lost retained focus")
	}
}

func checkCalendarFormattingNativeState(t *testing.T, g *Stage, w *fluidui.Widget, p *calendarDirectionNativeProbe, want calendarFormattingNativeState) {
	t.Helper()
	labels := append(slices.Clone(want.Weekdays), want.Days...)
	if len(p.text) != 1+len(labels) || p.text[0].label != want.Caption {
		t.Fatalf("%s caption/count=%v/%d want=%s/%d", want.Step, p.text, len(p.text), want.Caption, 1+len(labels))
	}
	selection, err := g.UI.CalendarSelection(w.ID)
	if err != nil {
		t.Fatal(err)
	}
	for i, label := range labels {
		if got := p.text[i+1]; got.label != label.Text || got.bounds != label.Bounds {
			t.Fatalf("%s label %d=%+v want=%+v", want.Step, i, got, label)
		}
		if label.Date != "" {
			date := calendarDirectionNativeDate(t, label.Date)
			if slices.Contains(selection.Dates, date) != label.Selected {
				t.Fatalf("%s selection differs from browser", label.Date)
			}
		}
	}
}

func clickCalendarFormattingNativeDay(t *testing.T, g *Stage, days []calendarFormattingNativeLabel, date string) {
	t.Helper()
	for _, day := range days {
		if day.Date != date {
			continue
		}
		b := day.Bounds
		g.UI.PointerDown(b.X+b.W/2, b.Y+b.H/2)
		g.UI.PointerUp(b.X+b.W/2, b.Y+b.H/2)
		assertCalendarDirectionNativeSelection(t, g, "calendar", date)
		paintCalendarDirectionNative(t, g)
		return
	}
	t.Fatalf("fixture has no pointer target for %s", date)
}

// GPU commands and public retained state are checked without framebuffer
// readback. Unicode text is submitted, but glyph/font pixel parity is not claimed.
func TestCalendarFormattingNativeCaption(t *testing.T) {
	runCalendarDirectionNative(t, func(t *testing.T, g *Stage, scope *fluidui.Widget) {
		called := false
		addCalendarDirectionNative(t, g, "calendar", scope.ID, fluidui.CalendarOptions{
			Month: time.Date(2026, time.October, 15, 0, 30, 0, 0, time.FixedZone("civil-east", 14*60*60)),
			Formatters: fluidui.CalendarFormatters{Caption: func(date time.Time) string {
				called = true
				if date != time.Date(2026, time.October, 1, 0, 0, 0, 0, time.UTC) {
					t.Errorf("caption callback received non-civil month %v", date)
				}
				return "Localized October"
			}},
		})
		probe := recordCalendarFormattingNative(t, g)
		paintCalendarDirectionNative(t, g)
		if !called || len(probe.text) == 0 || probe.text[0].label != "Localized October" {
			t.Fatalf("custom caption was not forwarded to GPU: called=%t text=%v", called, probe.text)
		}
	})
}

func TestCalendarFormattingNativeEmptyCivilAndReplacement(t *testing.T) {
	for _, direction := range []fluidui.Direction{fluidui.LeftToRight, fluidui.RightToLeft} {
		t.Run(string(direction), func(t *testing.T) {
			runCalendarDirectionNative(t, func(t *testing.T, g *Stage, scope *fluidui.Widget) {
				checkCalendarFormattingNativeEmpty(t, g, scope, direction)
			})
		})
	}
}

func checkCalendarFormattingNativeEmpty(t *testing.T, g *Stage, scope *fluidui.Widget, direction fluidui.Direction) {
	t.Helper()
	scope.Direction = direction
	var caption time.Time
	var days []time.Time
	var weekdays []time.Weekday
	w := addCalendarDirectionNative(t, g, "calendar", scope.ID, fluidui.CalendarOptions{
		Month:    time.Date(2026, time.October, 31, 23, 30, 0, 0, time.FixedZone("civil-west", -10*60*60)),
		Selected: []time.Time{calendarDirectionNativeDate(t, "2026-10-15")},
		Formatters: fluidui.CalendarFormatters{
			Caption: func(date time.Time) string { caption = date; return "" },
			Weekday: func(day time.Weekday) string { weekdays = append(weekdays, day); return "" },
			Day:     func(date time.Time) string { days = append(days, date); return "" },
		},
	})
	p := recordCalendarFormattingNative(t, g)
	if !g.UI.FocusWidget("calendar::next") {
		t.Fatal("empty-label calendar lost its navigation focus stop")
	}
	paintCalendarDirectionNative(t, g)
	checkCalendarFormattingNativeCivil(t, caption, days, weekdays)
	if len(p.text) != 43 {
		t.Fatalf("empty labels changed native geometry: %d commands", len(p.text))
	}
	for _, text := range p.text {
		if text.label != "" {
			t.Fatalf("intentional empty label fell back to %q", text.label)
		}
	}
	empty := slices.Clone(p.text)
	w.Calendar.Formatters = fluidui.CalendarFormatters{}
	p.text, p.paths = nil, nil
	paintCalendarDirectionNative(t, g)
	checkCalendarDirectionNativePaint(t, p, time.Sunday, direction == fluidui.RightToLeft)
	for i, text := range p.text {
		if text.bounds != empty[i].bounds {
			t.Fatal("formatter reset moved a calendar hit target")
		}
	}
	w.Calendar.Formatters.Caption = func(time.Time) string { return "Replacement caption" }
	p.text = nil
	paintCalendarDirectionNative(t, g)
	if p.text[0].label != "Replacement caption" || carouselFocusNativeID(g.UI) != "calendar::next" {
		t.Fatal("callback replacement failed to repaint or lost focus")
	}
	// Unavailable arrows keep their retained focus; labels never enable them.
	w.Calendar.MinDate = calendarDirectionNativeDate(t, "2026-10-01")
	w.Calendar.MaxDate = calendarDirectionNativeDate(t, "2026-10-31")
	g.UI.KeyDown(fluidui.KeyEnter, false)
	if w.Calendar.Month != w.Calendar.MinDate {
		t.Fatal("custom caption bypassed navigation limits")
	}
	assertCalendarDirectionNativeSelection(t, g, w.ID, "2026-10-15")
}

func checkCalendarFormattingNativeCivil(t *testing.T, caption time.Time, days []time.Time, weekdays []time.Weekday) {
	t.Helper()
	if caption != calendarDirectionNativeDate(t, "2026-10-01") || len(days) != 35 || len(weekdays) != 7 {
		t.Fatalf("unexpected civil callback arguments: caption=%v days=%d weekdays=%v", caption, len(days), weekdays)
	}
	start := calendarDirectionNativeDate(t, "2026-09-27")
	for i, date := range days {
		if date != start.AddDate(0, 0, i) {
			t.Fatalf("day callback %d=%v, expected successive civil UTC midnight", i, date)
		}
	}
	for i, day := range weekdays {
		if day != time.Weekday(i) {
			t.Fatalf("weekday callback %d=%v", i, day)
		}
	}
}

func TestCalendarFormattingNativePopupReplacement(t *testing.T) {
	for _, direction := range []fluidui.Direction{fluidui.LeftToRight, fluidui.RightToLeft} {
		t.Run(string(direction), func(t *testing.T) {
			runCalendarDirectionNative(t, func(t *testing.T, g *Stage, scope *fluidui.Widget) {
				checkCalendarFormattingNativePopup(t, g, scope, direction)
			})
		})
	}
}

func checkCalendarFormattingNativePopup(t *testing.T, g *Stage, scope *fluidui.Widget, direction fluidui.Direction) {
	t.Helper()
	picker := newCalendarNavigationNativePicker(t, g, scope, direction)
	picker.DatePicker.Format = func(selection fluidui.CalendarSelection) string {
		return "Picked " + strconv.Itoa(selection.Dates[0].Day())
	}
	picker.DatePicker.Calendar.Formatters = fluidui.CalendarFormatters{
		Caption: func(date time.Time) string { return "Popup " + date.Month().String() },
		Day:     func(date time.Time) string { return "#" + strconv.Itoa(date.Day()) },
	}
	// The probe installs its own target. Restore the factory's frame provider
	// before replacement so the new factory-owned GPU target is presented.
	factoryFrame := g.GPUFrame
	p := recordCalendarFormattingNative(t, g)
	if !g.UI.FocusWidget("date::calendar::next") {
		t.Fatal("formatted popup arrow did not accept focus")
	}
	paintCalendarDirectionNative(t, g)
	assertCalendarFormattingNativeLabels(t, p, "Picked 4", "Popup October", "#4")
	g.UI.KeyDown(fluidui.KeyEnter, false)
	p.text = nil
	paintCalendarDirectionNative(t, g)
	assertCalendarFormattingNativeLabels(t, p, "Picked 4", "Popup November", "#1")
	picker.DatePicker.Calendar.Formatters.Caption = func(date time.Time) string { return "Changed " + date.Month().String() }
	old := g.GPUFrame()
	g.GPUFrame = factoryFrame
	g.RenderScale = 3 - g.RenderScale
	resizeCalendarNavigationNative(t, g, 180, 220)
	if g.GPUFrame() == old || carouselFocusNativeID(g.UI) != "date::calendar::next" {
		t.Fatal("popup target replacement lost its focused retained arrow")
	}
	p = recordCalendarFormattingNative(t, g)
	paintCalendarDirectionNative(t, g)
	assertCalendarFormattingNativeLabels(t, p, "Picked 4", "Changed November", "#1")
	assertCalendarNavigationNativeClipped(t, g, "date::calendar::next")
	if !g.UI.FocusWidget("date::calendar") {
		t.Fatal("formatted popup lost the grid focus target")
	}
	g.UI.KeyDown(fluidui.KeyEnter, false)
	p.text = nil
	paintCalendarDirectionNative(t, g)
	selection, err := g.UI.DatePickerSelection(picker.ID)
	if err != nil || len(selection.Dates) != 1 || selection.Dates[0] != calendarDirectionNativeDate(t, "2026-11-01") || picker.Open || carouselFocusNativeID(g.UI) != picker.ID {
		t.Fatalf("formatted popup selection/dismissal failed: %+v open=%t err=%v", selection, picker.Open, err)
	}
	assertCalendarFormattingNativeLabels(t, p, "Picked 1")
}

func assertCalendarFormattingNativeLabels(t *testing.T, p *calendarDirectionNativeProbe, labels ...string) {
	t.Helper()
	for _, label := range labels {
		if !slices.ContainsFunc(p.text, func(text calendarDirectionNativeText) bool { return text.label == label }) {
			t.Fatalf("GPU text commands missing %q: %v", label, p.text)
		}
	}
}

// Installing a recording renderer bypasses Game's normal replacement hook;
// retarget the layout measurement callback along with this test-only swap.
func recordCalendarFormattingNative(t *testing.T, g *Stage) *calendarDirectionNativeProbe {
	t.Helper()
	p := recordCalendarDirectionNative(t, g)
	g.UI.MeasureWidget = g.Renderer.MeasureWidget
	return p
}
