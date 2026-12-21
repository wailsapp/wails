package fluidui

import (
	"image/color"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"
)

type calendarNavigationGPU struct {
	recordingGPU
	rings []Rect
}

func (g *calendarNavigationGPU) Border(b Rect, _ float64, width float64, _ color.Color) {
	if width == 3 {
		g.rings = append(g.rings, b)
	}
}

func TestCalendarNavigationFocusPaint(t *testing.T) {
	for _, theme := range []Theme{NeutralLight(), NeutralDark()} {
		ui, w := calendarFixture(t, &CalendarOptions{Month: testDate(2026, 10, 1), MinDate: testDate(2026, 10, 1)})
		gpu := &calendarNavigationGPU{recordingGPU: recordingGPU{opacity: 1}}
		r, err := newGPURenderer(400, 400, 1, theme, gpu)
		if err != nil {
			t.Fatal(err)
		}
		defer r.Close()
		for _, delta := range []int{-1, 1} {
			if err := ui.Focus(calendarNavigationID(w, delta)); err != nil {
				t.Fatal(err)
			}
			gpu.rings = nil
			ui.drawControl(r, w)
			want := []Rect{calendarNavBounds(w.Bounds, delta, LeftToRight).Inset(-3)}
			if !reflect.DeepEqual(gpu.rings, want) {
				t.Fatalf("dark=%v delta=%d: focus rings=%v want=%v", theme.Dark, delta, gpu.rings, want)
			}
		}
	}
}

type calendarNavigationFixture struct {
	Name, Month, Selected, Min, Max string
	Direction                       Direction
	AllDisabled                     bool
	Keys                            []string
}

type calendarNavigationState struct {
	Name, Theme, Key, Focus, Day, Caption string
	Index                                 int
	PreviousEnabled, NextEnabled          bool
	Selected, VisibleDays                 []string
}

func calendarNavigationDate(t *testing.T, value string) time.Time {
	t.Helper()
	if value == "" {
		return time.Time{}
	}
	date, err := time.Parse("2006-01-02", value)
	if err != nil {
		t.Fatal(err)
	}
	return date
}

func newCalendarNavigationFixture(t *testing.T, f calendarNavigationFixture) (*UI, *Widget) {
	t.Helper()
	options := CalendarOptions{Month: calendarNavigationDate(t, f.Month), Today: testDate(2026, 10, 4),
		MinDate: calendarNavigationDate(t, f.Min), MaxDate: calendarNavigationDate(t, f.Max)}
	if f.Selected != "" {
		options.Selected = []time.Time{calendarNavigationDate(t, f.Selected)}
	}
	if f.AllDisabled {
		options.DisabledDate = func(time.Time) bool { return true }
	}
	ui := NewUI()
	calendar := idNewCalendar("calendar", CalendarProps{Options: options}).WithBounds(Rect{20, 40, 248, 331.1875})
	if err := ui.AddTree(idButton("before", "Before").WithBounds(Rect{20, 5, 100, 24}),
		idNewDirection("dir", f.Direction, calendar), idButton("after", "After").WithBounds(Rect{20, 380, 100, 24})); err != nil {
		t.Fatal(err)
	}
	if err := ui.Focus("before"); err != nil {
		t.Fatal(err)
	}
	return ui, calendar.Widget
}

func TestCalendarNavigationBrowserParity(t *testing.T) {
	var fixtures []calendarNavigationFixture
	var states []calendarNavigationState
	readCalendarJSON(t, "testdata/calendar-navigation.json", &fixtures)
	readCalendarJSON(t, "testdata/calendar-navigation-browser.json", &states)
	for _, f := range fixtures {
		for _, theme := range []string{"light", "dark"} {
			t.Run(f.Name+"/"+theme, func(t *testing.T) {
				replayCalendarNavigation(t, f, theme, states)
			})
		}
	}
}

func replayCalendarNavigation(t *testing.T, f calendarNavigationFixture, theme string, states []calendarNavigationState) {
	t.Helper()
	ui, w := newCalendarNavigationFixture(t, f)
	seen := 0
	for _, state := range states {
		if state.Name != f.Name || state.Theme != theme {
			continue
		}
		if state.Index != seen || state.Key != f.Keys[seen] {
			t.Fatalf("browser steps out of order: %+v", state)
		}
		key := map[string]Key{"Tab": KeyTab, "Shift+Tab": KeyTab, "Enter": KeyEnter, "Space": KeySpace, "ArrowRight": KeyRight}[state.Key]
		ui.KeyDown(key, strings.HasPrefix(state.Key, "Shift+"))
		checkCalendarNavigationState(t, ui, w, state)
		seen++
	}
	if seen != len(f.Keys) {
		t.Fatalf("checked %d of %d browser steps", seen, len(f.Keys))
	}
}

func checkCalendarNavigationState(t *testing.T, ui *UI, w *Widget, want calendarNavigationState) {
	t.Helper()
	got := want
	got.Focus, got.Day = ui.focused, ""
	switch ui.focused {
	case w.ID:
		got.Focus, got.Day = "day", w.Calendar.focusedDate.Format("2006-01-02")
	case w.ID + "::previous":
		got.Focus = "previous"
	case w.ID + "::next":
		got.Focus = "next"
	}
	got.Caption = w.Calendar.Month.Format("January 2006")
	got.PreviousEnabled, got.NextEnabled = w.Calendar.canNavigate(-1), w.Calendar.canNavigate(1)
	got.Selected = []string{}
	got.VisibleDays = []string{}
	first, rows := w.Calendar.grid()
	for index := 0; index < rows*7; index++ {
		date := first.AddDate(0, 0, index)
		b := calendarCellBounds(w.Bounds, index, widgetDirection(w))
		if hit := w.Calendar.partAt(w.Bounds, b.X+16, b.Y+16, widgetDirection(w)); hit == index {
			got.VisibleDays = append(got.VisibleDays, date.Format("2006-01-02"))
		}
		if selected, _, _, _ := w.Calendar.selected(date); selected {
			got.Selected = append(got.Selected, date.Format("2006-01-02"))
		}
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("step %d %s: got %+v want %+v", want.Index, want.Key, got, want)
	}
	theme := NeutralLight()
	if want.Theme == "dark" {
		theme = NeutralDark()
	}
	labels := calendarPaintLabels(t, ui, w, theme)
	if len(labels) != 8+len(want.VisibleDays) {
		t.Fatalf("painted %d day labels, browser paints %d", len(labels)-8, len(want.VisibleDays))
	}
	for index, day := range want.VisibleDays {
		if labels[index+8].label != strconv.Itoa(calendarNavigationDate(t, day).Day()) {
			t.Fatalf("painted label %d does not match browser date %s", index, day)
		}
	}
}

func TestCalendarNavigationHonorsAncestorsAndTreeRollback(t *testing.T) {
	ui, w := newCalendarNavigationFixture(t, calendarNavigationFixture{Month: "2026-10-01", Direction: LeftToRight})
	parent := ui.byID["dir"]
	for _, hidden := range []bool{false, true} {
		parent.Hidden, parent.Disabled = hidden, !hidden
		if err := ui.Focus("before"); err != nil {
			t.Fatal(err)
		}
		ui.KeyDown(KeyTab, false)
		if ui.focused != "after" {
			t.Fatal("unavailable calendar controls received Tab")
		}
		if err := ui.Focus(w.ID + "::next"); err == nil {
			t.Fatal("unavailable child accepted programmatic focus")
		}
	}
	bad := idNewCalendar("bad", CalendarProps{})
	bad.Children = []Element{idButton("unsupported", "Child")}
	count := len(ui.widgets)
	if err := ui.AddTree(bad); err == nil || len(ui.widgets) != count || ui.byID["bad::previous"] != nil {
		t.Fatal("invalid calendar tree retained generated controls")
	}
}

func TestCalendarNavigationPointerFocusAndCancellation(t *testing.T) {
	ui, w := calendarFixture(t, &CalendarOptions{Month: testDate(2026, 10, 1), Today: testDate(2026, 10, 4),
		Selected: []time.Time{testDate(2026, 10, 15)}, MinDate: testDate(2026, 10, 1)})
	previous := calendarNavBounds(w.Bounds, -1, LeftToRight)
	ui.PointerDown(previous.X+16, previous.Y+16)
	ui.PointerUp(previous.X+16, previous.Y+16)
	if ui.focused != w.ID+"::previous" || w.Calendar.Month != testDate(2026, 10, 1) {
		t.Fatal("unavailable arrow must keep pointer focus without navigating")
	}
	ui.KeyDown(KeyEnter, false)
	ui.KeyDown(KeySpace, false)
	if w.Calendar.Month != testDate(2026, 10, 1) || ui.tabStop(ui.byID[ui.focused]) {
		t.Fatal("unavailable arrow navigated or entered tab order")
	}
	next := calendarNavBounds(w.Bounds, 1, LeftToRight)
	ui.PointerDown(next.X+16, next.Y+16)
	ui.PointerUp(previous.X+16, previous.Y+16)
	if w.Calendar.Month != testDate(2026, 10, 1) {
		t.Fatal("cancelled pointer activation changed month")
	}
	ui.PointerDown(next.X+16, next.Y+16)
	ui.PointerUp(next.X+16, next.Y+16)
	if ui.focused != w.ID+"::next" || w.Calendar.Month != testDate(2026, 11, 1) || w.Calendar.Selected[0] != testDate(2026, 10, 15) {
		t.Fatal("month button did not keep focus and selection")
	}
	if err := ui.Focus(w.ID); err != nil {
		t.Fatal(err)
	}
	ui.KeyDown(KeyRight, false)
	if w.Calendar.focusedDate != testDate(2026, 11, 2) {
		t.Fatal("programmatic calendar focus did not target the date grid")
	}
}

func TestCalendarLayoutCancellationRefreshesMeasuredSibling(t *testing.T) {
	for _, mode := range []string{"change", "remove", "replace"} {
		t.Run(mode, func(t *testing.T) {
			ui := NewUI()
			ui.MeasureWidget = func(w *Widget) (float64, float64) {
				if w.Text == "changed" {
					return 50, 60
				}
				return 50, 20
			}
			calendar := &Widget{ID: "calendar", Parent: "root", Kind: CalendarKind,
				Calendar: &CalendarOptions{Month: testDate(2026, 10, 1)},
				Flex:     &FlexStyle{Width: Px(200), Height: Px(200)}}
			for _, w := range []*Widget{
				{ID: "root", Kind: FlexKind},
				calendar,
				{ID: "sibling", Parent: "root", Kind: FlexKind, Flex: &FlexStyle{Direction: Column, Width: Px(200), Height: Px(200)}},
				{ID: "nested", Parent: "sibling", Kind: FlexKind, Flex: &FlexStyle{Direction: Column, NoShrink: true}},
				{ID: "leaf", Parent: "nested", Kind: ButtonKind, Text: "original", Flex: &FlexStyle{NoShrink: true}},
			} {
				addWidget(t, ui, w)
			}
			layoutAt(t, ui, 600, 600)
			button := ui.byID[calendarNavigationID(calendar, 1)]
			bounds := ui.worldBounds(button)
			ui.PointerDown(bounds.X+10, bounds.Y+10)
			cancels := 0
			button.OnPointer = func(e PointerEvent) bool {
				if e.Phase != PointerCancel {
					return false
				}
				cancels++
				if mode == "change" {
					ui.byID["leaf"].Text = "changed"
				} else {
					if err := ui.Remove("leaf"); err != nil {
						t.Fatal(err)
					}
					if mode == "replace" {
						addWidget(t, ui, &Widget{ID: "replacement", Parent: "nested", Kind: ButtonKind, Text: "changed", Flex: &FlexStyle{NoShrink: true}})
					}
				}
				return true
			}
			calendar.Calendar.CellSize = 40 // Moving the captured arrow cancels its press during layout.
			layoutAt(t, ui, 600, 600)
			wantHeight := 60.
			if mode == "remove" {
				wantHeight = 0
			}
			if cancels != 1 || ui.byID["nested"].Bounds.H != wantHeight {
				t.Fatalf("cancel callback left stale sibling measurement: cancels=%d bounds=%+v, want height %g", cancels, ui.byID["nested"].Bounds, wantHeight)
			}
		})
	}
}

func TestCalendarNavigationValidationAndRemoval(t *testing.T) {
	for _, kind := range []Kind{CalendarKind, DatePickerKind} {
		for _, suffix := range []string{"::previous", "::next"} {
			t.Run(string(kind)+suffix, func(t *testing.T) {
				ui := NewUI()
				child := "date" + suffix
				if kind == DatePickerKind {
					child = "date::calendar" + suffix
				}
				addWidget(t, ui, &Widget{ID: child, Kind: LabelKind})
				if err := ui.Add(&Widget{ID: "date", Kind: kind}); err == nil || len(ui.widgets) != 1 {
					t.Fatal("generated-ID collision left a partial component")
				}
			})
		}
	}
	ui, w := calendarFixture(t, nil)
	if err := ui.Focus(w.ID + "::next"); err != nil {
		t.Fatal(err)
	}
	if err := ui.Remove(w.ID); err != nil {
		t.Fatal(err)
	}
	if len(ui.widgets) != 0 || ui.focused != "" || len(ui.byID) != 0 {
		t.Fatal("calendar removal left focused navigation controls")
	}
}

func TestDatePickerNavigationFocusAndScroll(t *testing.T) {
	for _, direction := range []Direction{LeftToRight, RightToLeft} {
		t.Run(string(direction), func(t *testing.T) {
			ui := NewUI()
			element := idNewDatePicker("date", DatePickerProps{Options: DatePickerOptions{Calendar: CalendarOptions{
				Today: testDate(2026, 10, 4), Selected: []time.Time{testDate(2026, 10, 29)},
			}}}).WithBounds(Rect{32, 70, 172, 36})
			if err := ui.AddTree(idNewDirection("dir", direction, element)); err != nil {
				t.Fatal(err)
			}
			picker := element.Widget
			ui.Viewport = Rect{W: 190, H: 190}
			if err := ui.OpenDatePicker(picker.ID); err != nil {
				t.Fatal(err)
			}
			calendar := ui.byID[picker.ID+"::calendar"]
			viewport := ui.byID[picker.ID+"::viewport"]
			want := []string{calendar.ID + "::next", calendar.ID + "::previous", calendar.ID, calendar.ID + "::previous", calendar.ID + "::next", calendar.ID}
			for index, reverse := range []bool{true, true, true, false, false, false} {
				ui.KeyDown(KeyTab, reverse)
				if !picker.Open || ui.focused != want[index] {
					t.Fatalf("Tab focus=%q want=%q (open=%v)", ui.focused, want[index], picker.Open)
				}
				checkCalendarFocusVisible(t, ui, calendar, viewport)
			}
			ui.KeyDown(KeyEscape, false)
			if picker.Open || ui.focused != picker.ID {
				t.Fatal("Escape did not restore date-picker trigger focus")
			}
		})
	}
}

func checkCalendarFocusVisible(t *testing.T, ui *UI, calendar, viewport *Widget) {
	t.Helper()
	b := ui.worldBounds(ui.byID[ui.focused])
	if ui.focused == calendar.ID {
		first, _ := calendar.Calendar.grid()
		i := int(calendar.Calendar.focusedDate.Sub(first).Hours() / 24)
		b = calendarCellBounds(b, i, widgetDirection(calendar))
	}
	view := ui.worldBounds(viewport)
	if b.X < view.X || b.Y < view.Y || b.X+b.W > view.X+view.W || b.Y+b.H > view.Y+view.H {
		t.Fatalf("focused %s is clipped after Tab: bounds=%+v viewport=%+v", ui.focused, b, view)
	}
}
