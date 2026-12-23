package fluidui

import (
	"encoding/json"
	"image/color"
	"os"
	"slices"
	"strconv"
	"testing"
	"time"
)

func TestCalendarDirectionBrowserKeys(t *testing.T) {
	data, err := os.ReadFile("testdata/calendar-direction.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		Name, Month, Selected string
		Direction             Direction
		WeekStartsOn          time.Weekday
		Disabled              []string
		Keys                  []struct {
			Key, Want string
			Shift     bool
		}
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			parse := func(value string) time.Time {
				date, err := time.Parse("2006-01-02", value)
				if err != nil {
					t.Fatal(err)
				}
				return date
			}
			disabled := make(map[string]bool)
			for _, date := range tc.Disabled {
				disabled[date] = true
			}
			ui := NewUI()
			calendar := idNewCalendar("calendar", CalendarProps{Options: CalendarOptions{
				Month: parse(tc.Month), Today: testDate(2026, 10, 4), Selected: []time.Time{parse(tc.Selected)}, WeekStartsOn: tc.WeekStartsOn,
				DisabledDate: func(date time.Time) bool { return disabled[date.Format("2006-01-02")] },
			}}).WithBounds(Rect{20, 30, 248, 331.1875})
			if err := ui.AddTree(idNewDirection("dir", tc.Direction, calendar)); err != nil {
				t.Fatal(err)
			}
			checkCalendarDirectionPaint(t, ui, calendar.Widget, tc.Direction)
			if err := ui.Focus("calendar"); err != nil {
				t.Fatal(err)
			}
			keys := map[string]Key{"ArrowLeft": KeyLeft, "ArrowRight": KeyRight, "ArrowUp": KeyUp, "ArrowDown": KeyDown, "Home": KeyHome, "End": KeyEnd, "PageUp": KeyPageUp, "PageDown": KeyPageDown}
			for _, step := range tc.Keys {
				ui.KeyDown(keys[step.Key], step.Shift)
				if got := calendar.Widget.Calendar.focusedDate.Format("2006-01-02"); got != step.Want {
					t.Fatalf("%s shift=%v: focused=%s want=%s", step.Key, step.Shift, got, step.Want)
				}
			}
		})
	}
}

type calendarTextRecord struct {
	label  string
	bounds Rect
}

type calendarDirectionGPU struct {
	recordingGPU
	text  []calendarTextRecord
	paths [][][2]float64
	radii []float64
}

func (g *calendarDirectionGPU) Fill(_ Rect, radius float64, _ color.Color) {
	g.radii = append(g.radii, radius)
}

func (g *calendarDirectionGPU) Text(b Rect, text string, _ float64, _ int, _ color.Color, _ bool, _ float64) {
	g.text = append(g.text, calendarTextRecord{text, b})
}

func (g *calendarDirectionGPU) Line(points [][2]float64, _ float64, _ color.Color) {
	g.paths = append(g.paths, append([][2]float64{}, points...))
}

// Coordinates are checked independently of calendarCellBounds against the
// pinned browser fixture, including the primitives dispatched to the GPU.
func checkCalendarDirectionPaint(t *testing.T, ui *UI, w *Widget, direction Direction) {
	t.Helper()
	gpu := &calendarDirectionGPU{recordingGPU: recordingGPU{opacity: 1}}
	r, err := newGPURenderer(400, 400, 1, NeutralLight(), gpu)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	ui.drawControl(r, w)
	first, rows := w.Calendar.grid()
	if len(gpu.text) != 8+7*rows || len(gpu.paths) != 2 {
		t.Fatalf("calendar paint: %d labels and %d icons", len(gpu.text), len(gpu.paths))
	}
	for index := 0; index < 7*rows; index++ {
		column := index % 7
		if direction == RightToLeft {
			column = 6 - column
		}
		want := Rect{32 + float64(column)*32, 117.1875 + float64(index/7)*40, 32, 32}
		date := first.AddDate(0, 0, index)
		if gpu.text[8+index].bounds != want || gpu.text[8+index].label != strconv.Itoa(date.Day()) {
			t.Fatalf("day %s: GPU bounds=%+v text=%q want=%+v", date, gpu.text[8+index].bounds, gpu.text[8+index].label, want)
		}
		if part := w.Calendar.partAt(w.Bounds, want.X+16, want.Y+16, direction); part != index {
			t.Fatalf("day %s: pointer hit=%d want=%d", date, part, index)
		}
		if index < 7 {
			weekday := time.Weekday((int(w.Calendar.WeekStartsOn) + index) % 7)
			if gpu.text[1+index].bounds != (Rect{want.X, 90, 32, 19.1875}) || gpu.text[1+index].label != weekday.String()[:2] {
				t.Fatalf("weekday %s is not aligned with its column", weekday)
			}
		}
	}
	for index, path := range gpu.paths {
		right := (index == 1) != (direction == RightToLeft)
		x, endpoint, tip := 40., 10., 6.
		if right {
			x, endpoint, tip = 232, 6, 10
		}
		want := [][2]float64{{x + endpoint, 54}, {x + tip, 58}, {x + endpoint, 62}}
		if len(path) != 3 || path[0] != want[0] || path[1] != want[1] || path[2] != want[2] {
			t.Fatalf("navigation %d path=%v want=%v", index, path, want)
		}
	}
}

func TestCalendarDirectionPointerAndNestedOverride(t *testing.T) {
	for _, direction := range []Direction{LeftToRight, RightToLeft} {
		t.Run(string(direction), func(t *testing.T) {
			ui := NewUI()
			calendar := idNewCalendar("calendar", CalendarProps{Options: CalendarOptions{
				Month: testDate(2026, 10, 1), Today: testDate(2026, 10, 4), WeekStartsOn: time.Monday,
			}}).WithBounds(Rect{20, 30, 248, 331.1875})
			if err := ui.AddTree(idNewDirection("outer", RightToLeft, idNewDirection("inner", direction, calendar))); err != nil {
				t.Fatal(err)
			}
			checkCalendarDirectionPaint(t, ui, calendar.Widget, direction)
			// October 5 is the first weekday in the second row.
			x := 48.
			if direction == RightToLeft {
				x = 240
			}
			ui.PointerDown(x, 173.1875)
			ui.PointerUp(x, 173.1875)
			selection, err := ui.CalendarSelection("calendar")
			if err != nil || len(selection.Dates) != 1 || !selection.Dates[0].Equal(testDate(2026, 10, 5)) {
				t.Fatalf("mirrored pointer selection=%+v err=%v", selection, err)
			}
			ui.PointerDown(x, 58)
			ui.PointerUp(x, 58)
			if calendar.Widget.Calendar.Month != testDate(2026, 9, 1) {
				t.Fatal("previous button did not navigate to September")
			}
			ui.PointerDown(288-x, 58)
			ui.PointerUp(288-x, 58)
			if calendar.Widget.Calendar.Month != testDate(2026, 10, 1) {
				t.Fatal("next button did not navigate back to October")
			}
			if ui.focused != "calendar::next" {
				t.Fatal("month navigation did not retain button focus")
			}
			ui.KeyDown(KeyTab, false)
			ui.KeyDown(KeyLeft, false)
			want := testDate(2026, 10, 4)
			if direction == RightToLeft {
				want = testDate(2026, 10, 6)
			}
			if calendar.Widget.Calendar.focusedDate != want {
				t.Fatalf("nested direction key: got=%s want=%s", calendar.Widget.Calendar.focusedDate, want)
			}
		})
	}
}

func TestDatePickerRTLRevealsMirroredWeekday(t *testing.T) {
	ui := NewUI()
	ui.Viewport = Rect{10, 20, 165, 210}
	picker := idNewDatePicker("date", DatePickerProps{Options: DatePickerOptions{Calendar: CalendarOptions{
		Today: testDate(2026, 10, 4), Selected: []time.Time{testDate(2026, 10, 4)},
	}}}).WithBounds(Rect{20, 40, 130, 36})
	if err := ui.AddTree(idNewDirection("rtl", RightToLeft, picker)); err != nil {
		t.Fatal(err)
	}
	if err := ui.OpenDatePicker("date"); err != nil {
		t.Fatal(err)
	}
	calendar, viewport := ui.byID["date::calendar"], ui.byID["date::viewport"]
	if viewport.ScrollX <= 0 {
		t.Fatal("opening RTL Sunday did not reveal the rightmost weekday")
	}
	for _, key := range []Key{KeyLeft, KeyEnd, KeyHome, KeyDown, KeyDown} {
		ui.KeyDown(key, false)
		ui.layoutDatePickers()
		date := calendar.Calendar.focusedDate
		// Sunday is the rightmost column; derive this independently of the
		// geometry helper used by revealDatePickerDate.
		b := ui.worldBounds(calendar)
		x := b.X + 12 + float64(6-int(date.Weekday()))*32
		view := ui.scrollViewport(viewport)
		if x < view.X || x+32 > view.X+view.W {
			t.Fatalf("%s clipped focused weekday: x=%g viewport=%+v", key, x, view)
		}
	}
	if viewport.ScrollY <= 0 {
		t.Fatal("moving to lower weeks did not scroll vertically")
	}
	ui.KeyDown(KeyEnter, false)
	if picker.Widget.Open || ui.Focused() != "date" {
		t.Fatal("selection did not dismiss the RTL date picker and restore focus")
	}
}

func TestCalendarRangeRadiusMatchesBrowser(t *testing.T) {
	ui, w := calendarFixture(t, &CalendarOptions{Mode: CalendarRange, Selected: []time.Time{testDate(2026, 10, 8), testDate(2026, 10, 20)}})
	gpu := &calendarDirectionGPU{recordingGPU: recordingGPU{opacity: 1}}
	r, err := newGPURenderer(400, 400, 1, NeutralLight(), gpu)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	for _, tc := range []struct {
		day, column int
		want        []float64
	}{
		{8, 3, []float64{8, 0, 8}},
		{20, 1, []float64{8, 0, 8}},
		{12, 0, []float64{8, 0}},
		{18, 6, []float64{8, 0}},
		{15, 3, []float64{0}},
	} {
		gpu.radii = nil
		ui.drawCalendarDay(r, w, Rect{0, 0, 32, 32}, testDate(2026, 10, tc.day), tc.column)
		if !slices.Equal(gpu.radii, tc.want) {
			t.Fatalf("October %d corner radii=%v want=%v", tc.day, gpu.radii, tc.want)
		}
	}
}
