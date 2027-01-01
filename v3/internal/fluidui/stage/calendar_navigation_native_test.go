package stage

import (
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image"
	"image/color"
	"math"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
)

type calendarNavigationNativeCase struct {
	Name, Month, Selected, Min, Max string
	Direction                       fluidui.Direction
	AllDisabled                     bool
	Keys                            []string
}

type calendarNavigationNativeState struct {
	Name, Theme, Key, Focus, Day, Caption string
	Index                                 int
	PreviousEnabled, NextEnabled          bool
	Selected, VisibleDays                 []string
}

type calendarNavigationNativeProbe struct {
	uihost.Backend[fluidui.Rect]
	rings []fluidui.Rect
}

func (p *calendarNavigationNativeProbe) Border(b fluidui.Rect, radius, width float64, ink color.Color) {
	if width == 3 {
		p.rings = append(p.rings, b)
	}
	p.Backend.Border(b, radius, width, ink)
}

func TestCalendarNavigationNativeBrowserPaths(t *testing.T) {
	var cases []calendarNavigationNativeCase
	var states []calendarNavigationNativeState
	readCarouselSizingNativeJSON(t, "../../../pkg/fluidui/testdata/calendar-navigation.json", &cases)
	readCarouselSizingNativeJSON(t, "../../../pkg/fluidui/testdata/calendar-navigation-browser.json", &states)
	if len(cases) != 7 || len(states) != 120 {
		t.Fatalf("fixture contract changed: %d cases, %d states", len(cases), len(states))
	}
	for _, tc := range cases {
		t.Run(tc.Name, func(t *testing.T) {
			runCalendarDirectionNative(t, func(t *testing.T, g *Stage, scope *fluidui.Widget) {
				replayCalendarNavigationNative(t, g, scope, tc, states)
			})
		})
	}
}

func replayCalendarNavigationNative(t *testing.T, g *Stage, scope *fluidui.Widget, tc calendarNavigationNativeCase, states []calendarNavigationNativeState) {
	t.Helper()
	w := newCalendarNavigationNativeFixture(t, g, scope, tc)
	paint := recordCalendarDirectionNative(t, g)
	focus := &calendarNavigationNativeProbe{Backend: paint.Backend}
	paint.Backend = focus
	theme := "light"
	if g.Renderer.Theme.Dark {
		theme = "dark"
	}
	seen := 0
	for _, want := range states {
		if want.Name != tc.Name || want.Theme != theme {
			continue
		}
		if want.Index != seen || want.Key != tc.Keys[seen] {
			t.Fatalf("unordered browser step %+v", want)
		}
		calendarNavigationNativeKey(t, g, want.Key)
		paint.text, paint.paths, focus.rings = nil, nil, nil
		paintCalendarDirectionNative(t, g)
		checkCalendarNavigationNativeState(t, g, w, paint, focus, want, tc.Direction == fluidui.RightToLeft)
		seen++
	}
	if seen != len(tc.Keys) {
		t.Fatalf("checked %d of %d browser steps", seen, len(tc.Keys))
	}
}

func newCalendarNavigationNativeFixture(t *testing.T, g *Stage, scope *fluidui.Widget, tc calendarNavigationNativeCase) *fluidui.Widget {
	t.Helper()
	scope.Direction = tc.Direction
	// Rebuild in DOM order: the shared GPU helper initially inserts scope first.
	g.UI = fluidui.NewUI()
	addCalendarNavigationNativeSentinel(t, g, "before", 5)
	if err := g.UI.Add(scope); err != nil {
		t.Fatal(err)
	}
	options := fluidui.CalendarOptions{Month: calendarDirectionNativeDate(t, tc.Month)}
	if tc.Selected != "" {
		options.Selected = []time.Time{calendarDirectionNativeDate(t, tc.Selected)}
	}
	if tc.Min != "" {
		options.MinDate = calendarDirectionNativeDate(t, tc.Min)
	}
	if tc.Max != "" {
		options.MaxDate = calendarDirectionNativeDate(t, tc.Max)
	}
	if tc.AllDisabled {
		options.DisabledDate = func(time.Time) bool { return true }
	}
	w := addCalendarDirectionNative(t, g, "calendar", scope.ID, options)
	w.Flex.Top = fluidui.Px(40)
	addCalendarNavigationNativeSentinel(t, g, "after", 380)
	resizeCalendarNavigationNative(t, g, 400, 440)
	if !g.UI.FocusWidget("before") {
		t.Fatal("sentinel did not accept focus")
	}
	return w
}

func addCalendarNavigationNativeSentinel(t *testing.T, g *Stage, id string, y float64) {
	t.Helper()
	if err := g.UI.Add(&fluidui.Widget{ID: id, Kind: fluidui.ButtonKind, Text: id, Bounds: fluidui.Rect{X: 20, Y: y, W: 100, H: 24}}); err != nil {
		t.Fatal(err)
	}
}

func calendarNavigationNativeKey(t *testing.T, g *Stage, key string) {
	t.Helper()
	keys := map[string]fluidui.Key{"Tab": fluidui.KeyTab, "Shift+Tab": fluidui.KeyTab, "Enter": fluidui.KeyEnter, "Space": fluidui.KeySpace, "ArrowRight": fluidui.KeyRight}
	k, ok := keys[key]
	if !ok {
		t.Fatalf("unknown navigation fixture key %q", key)
	}
	g.UI.KeyDown(k, strings.HasPrefix(key, "Shift+"))
}

func checkCalendarNavigationNativeState(t *testing.T, g *Stage, w *fluidui.Widget, paint *calendarDirectionNativeProbe, focus *calendarNavigationNativeProbe, want calendarNavigationNativeState, rtl bool) {
	t.Helper()
	wantID := map[string]string{"before": "before", "previous": "calendar::previous", "next": "calendar::next", "day": "calendar", "after": "after"}[want.Focus]
	if got := carouselFocusNativeID(g.UI); got != wantID || w.Calendar.Month.Format("January 2006") != want.Caption {
		t.Fatalf("%s step%d %s: focus=%s caption=%s, want=%s/%s", want.Name, want.Index, want.Key, got, w.Calendar.Month.Format("January 2006"), wantID, want.Caption)
	}
	visible := calendarNavigationNativePaintedDays(t, g, w, paint, rtl)
	if !slices.Equal(visible, want.VisibleDays) {
		t.Fatalf("%s step%d painted days=%v want=%v", want.Name, want.Index, visible, want.VisibleDays)
	}
	selection, err := g.UI.CalendarSelection(w.ID)
	if err != nil {
		t.Fatal(err)
	}
	var selected []string
	for _, date := range selection.Dates {
		day := date.Format("2006-01-02")
		if slices.Contains(visible, day) {
			selected = append(selected, day)
		}
	}
	if !slices.Equal(selected, want.Selected) {
		t.Fatalf("%s step%d visible selection=%v want=%v", want.Name, want.Index, selected, want.Selected)
	}
	focus.checkFocusRing(t, g, w, want, rtl)
}

func (p *calendarNavigationNativeProbe) checkFocusRing(t *testing.T, g *Stage, w *fluidui.Widget, want calendarNavigationNativeState, rtl bool) {
	t.Helper()
	if want.Day != "" {
		cell := calendarNavigationNativeDayBounds(t, g, w, want.Day, rtl)
		if !slices.Contains(p.rings, cell.Inset(-3)) {
			t.Fatalf("%s step%d focused day %s has no GPU ring at %+v: %v", want.Name, want.Index, want.Day, cell, p.rings)
		}
	} else if want.Focus == "previous" || want.Focus == "next" {
		arrow, ok := g.UI.Bounds(w.ID + "::" + want.Focus)
		if !ok || !slices.Contains(p.rings, arrow.Inset(-3)) {
			t.Fatalf("%s step%d focused arrow has no GPU ring at %+v: %v", want.Name, want.Index, arrow, p.rings)
		}
	}
}

func calendarNavigationNativePaintedDays(t *testing.T, g *Stage, w *fluidui.Widget, p *calendarDirectionNativeProbe, rtl bool) []string {
	t.Helper()
	b, _ := g.UI.Bounds(w.ID)
	start := w.Calendar.Month.AddDate(0, 0, -int(w.Calendar.Month.Weekday()))
	var days []string
	for _, text := range p.text {
		day, err := strconv.Atoi(text.label)
		if err != nil {
			continue
		}
		row := int(math.Round((text.bounds.Y - b.Y - 87.1875) / 40))
		col := int(math.Round((text.bounds.X - b.X - 12) / 32))
		if rtl {
			col = 6 - col
		}
		date := start.AddDate(0, 0, row*7+col)
		if day != date.Day() {
			t.Fatalf("painted label %q at %+v has wrong date %s", text.label, text.bounds, date.Format("2006-01-02"))
		}
		days = append(days, date.Format("2006-01-02"))
	}
	return days
}

func calendarNavigationNativeDayBounds(t *testing.T, g *Stage, w *fluidui.Widget, day string, rtl bool) fluidui.Rect {
	t.Helper()
	b, _ := g.UI.Bounds(w.ID)
	date := calendarDirectionNativeDate(t, day)
	start := w.Calendar.Month.AddDate(0, 0, -int(w.Calendar.Month.Weekday()))
	index := int(date.Sub(start) / (24 * time.Hour))
	column := index % 7
	if rtl {
		column = 6 - column
	}
	return fluidui.Rect{X: b.X + 12 + float64(column)*32, Y: b.Y + 87.1875 + float64(index/7)*40, W: 32, H: 32}
}

func resizeCalendarNavigationNative(t *testing.T, g *Stage, width, height int) {
	t.Helper()

	g.layout(width, height)
	g.layout(width, height)
	paintCalendarDirectionNative(t, g)
	if got := g.GPUFrame().Bounds().Size(); got != image.Pt(int(math.Ceil(float64(width)*g.RenderScale)), int(math.Ceil(float64(height)*g.RenderScale))) {
		t.Fatalf("GPU allocation=%v at %gx", got, g.RenderScale)
	}
}

// Input and logical bounds are asserted while real GPU targets paint. This
// does not compare framebuffer pixels or drive a physical desktop resize.
func TestCalendarNavigationNativeRetainedButtons(t *testing.T) {
	runCalendarDirectionNative(t, func(t *testing.T, g *Stage, scope *fluidui.Widget) {
		w := addCalendarDirectionNative(t, g, "calendar", scope.ID, fluidui.CalendarOptions{
			Month:    calendarDirectionNativeDate(t, "2026-10-01"),
			Selected: []time.Time{calendarDirectionNativeDate(t, "2026-10-15")},
		})
		paintCalendarDirectionNative(t, g)
		if !g.UI.FocusWidget(w.ID + "::next") {
			t.Fatal("calendar month arrow has no retained focus target")
		}
		g.UI.KeyDown(fluidui.KeyEnter, false)
		paintCalendarDirectionNative(t, g)
		if w.Calendar.Month.Format("2006-01-02") != "2026-11-01" || carouselFocusNativeID(g.UI) != "calendar::next" {
			t.Fatalf("month navigation lost chronology or button focus: month=%v focus=%s", w.Calendar.Month, carouselFocusNativeID(g.UI))
		}
		assertCalendarDirectionNativeSelection(t, g, w.ID, "2026-10-15")
	})
}

func TestCalendarNavigationNativeUnavailableAndAncestors(t *testing.T) {
	for _, allDisabled := range []bool{false, true} {
		t.Run(fmt.Sprintf("all-disabled-%t", allDisabled), func(t *testing.T) {
			runCalendarDirectionNative(t, func(t *testing.T, g *Stage, scope *fluidui.Widget) {
				w := newCalendarNavigationNativeFixture(t, g, scope, calendarNavigationNativeCase{Month: "2026-10-01", Min: "2026-10-01", Max: "2026-10-31", AllDisabled: allDisabled})
				g.UI.KeyDown(fluidui.KeyTab, false)
				want := "calendar"
				if allDisabled {
					want = "after"
				}
				if got := carouselFocusNativeID(g.UI); got != want {
					t.Fatalf("unavailable controls did not skip Tab: %s want %s", got, want)
				}
				for _, suffix := range []string{"::previous", "::next"} {
					if !g.UI.FocusWidget(w.ID + suffix) {
						t.Fatal("unavailable arrow lost programmatic focus")
					}
					g.UI.KeyDown(fluidui.KeyEnter, false)
					g.UI.KeyDown(fluidui.KeySpace, false)
					paintCalendarDirectionNative(t, g)
					if w.Calendar.Month.Format("2006-01-02") != "2026-10-01" || carouselFocusNativeID(g.UI) != w.ID+suffix {
						t.Fatal("unavailable arrow navigated or lost focus")
					}
				}
				checkCalendarNavigationNativeAncestors(t, g, scope)
			})
		})
	}
}

func checkCalendarNavigationNativeAncestors(t *testing.T, g *Stage, scope *fluidui.Widget) {
	t.Helper()
	for _, hidden := range []bool{true, false} {
		scope.Hidden, scope.Disabled = hidden, !hidden
		paintCalendarDirectionNative(t, g)
		if !g.UI.FocusWidget("before") {
			t.Fatal("unrelated sentinel lost focusability")
		}
		g.UI.KeyDown(fluidui.KeyTab, false)
		if carouselFocusNativeID(g.UI) != "after" || g.UI.FocusWidget("calendar::next") {
			t.Fatal("unavailable ancestor exposed a calendar focus stop")
		}
	}
	scope.Hidden, scope.Disabled = false, false
}

func TestCalendarNavigationNativeDirectionChangesCancelPress(t *testing.T) {
	runCalendarDirectionNative(t, func(t *testing.T, g *Stage, scope *fluidui.Widget) {
		w := newCalendarNavigationNativeFixture(t, g, scope, calendarNavigationNativeCase{Month: "2026-10-01", Selected: "2026-10-15", Direction: fluidui.LeftToRight})
		for _, direction := range []fluidui.Direction{fluidui.RightToLeft, fluidui.LeftToRight} {
			if !g.UI.FocusWidget("calendar::next") {
				t.Fatal("next month did not accept focus")
			}
			before, _ := g.UI.Bounds("calendar::next")
			g.UI.PointerDown(before.X+16, before.Y+16)
			scope.Direction = direction
			paintCalendarDirectionNative(t, g)
			after, _ := g.UI.Bounds("calendar::next")
			if before.X == after.X || carouselFocusNativeID(g.UI) != "calendar::next" {
				t.Fatal("direction change lost arrow identity or failed to reposition it")
			}
			g.UI.PointerUp(after.X+16, after.Y+16)
			if w.Calendar.Month.Format("2006-01-02") != "2026-10-01" {
				t.Fatal("stale press activated a repositioned arrow")
			}
		}
		next, _ := g.UI.Bounds("calendar::next")
		g.UI.PointerDown(next.X+16, next.Y+16)
		g.UI.PointerUp(next.X+16, next.Y+16)
		if w.Calendar.Month.Format("2006-01-02") != "2026-11-01" {
			t.Fatal("fresh arrow activation failed after direction changes")
		}
		assertCalendarDirectionNativeSelection(t, g, w.ID, "2026-10-15")
		paintCalendarDirectionNative(t, g)
	})
}

func TestCalendarNavigationNativePickerScopeAndReplacement(t *testing.T) {
	for _, direction := range []fluidui.Direction{fluidui.LeftToRight, fluidui.RightToLeft} {
		t.Run(string(direction), func(t *testing.T) {
			runCalendarDirectionNative(t, func(t *testing.T, g *Stage, scope *fluidui.Widget) {
				checkCalendarNavigationNativePickerScope(t, g, scope, direction)
			})
		})
	}
}

func checkCalendarNavigationNativePickerScope(t *testing.T, g *Stage, scope *fluidui.Widget, direction fluidui.Direction) {
	t.Helper()
	picker := newCalendarNavigationNativePicker(t, g, scope, direction)
	for _, step := range []struct {
		reverse bool
		suffix  string
	}{{true, "::next"}, {true, "::previous"}, {true, ""}, {false, "::previous"}, {false, "::next"}, {false, ""}} {
		g.UI.KeyDown(fluidui.KeyTab, step.reverse)
		paintCalendarDirectionNative(t, g)
		id := "date::calendar" + step.suffix
		if carouselFocusNativeID(g.UI) != id {
			t.Fatalf("popup Tab reverse=%t reached %s instead of %s", step.reverse, carouselFocusNativeID(g.UI), id)
		}
		if step.suffix != "" {
			assertCalendarNavigationNativeClipped(t, g, id)
		} else {
			assertCalendarDirectionNativeRevealed(t, g, "2026-10-04", direction == fluidui.RightToLeft)
		}
	}
	checkCalendarNavigationNativePickerResize(t, g, scope, direction)
	g.UI.KeyDown(fluidui.KeyEscape, false)
	paintCalendarDirectionNative(t, g)
	if picker.Open || carouselFocusNativeID(g.UI) != picker.ID {
		t.Fatal("Escape did not dismiss popup and restore trigger focus")
	}
	if err := g.UI.Remove(picker.ID); err != nil {
		t.Fatal(err)
	}
	if g.UI.FocusWidget("date::calendar::next") || g.UI.FocusWidget("date::calendar::previous") {
		t.Fatal("removed date picker retained generated navigation controls")
	}
}

func newCalendarNavigationNativePicker(t *testing.T, g *Stage, scope *fluidui.Widget, direction fluidui.Direction) *fluidui.Widget {
	t.Helper()
	scope.Direction = direction
	picker := &fluidui.Widget{ID: "date", Parent: scope.ID, Kind: fluidui.DatePickerKind,
		Flex:       &fluidui.FlexStyle{Position: fluidui.Absolute, Left: fluidui.Px(20), Top: fluidui.Px(40), Width: fluidui.Px(130), Height: fluidui.Px(36)},
		DatePicker: &fluidui.DatePickerOptions{Calendar: fluidui.CalendarOptions{Month: calendarDirectionNativeDate(t, "2026-10-01"), Today: calendarDirectionNativeDate(t, "2026-10-04"), Selected: []time.Time{calendarDirectionNativeDate(t, "2026-10-04")}}},
	}
	if err := g.UI.Add(picker); err != nil {
		t.Fatal(err)
	}
	resizeCalendarNavigationNative(t, g, 165, 210)
	if err := g.UI.OpenDatePicker(picker.ID); err != nil {
		t.Fatal(err)
	}
	paintCalendarDirectionNative(t, g)
	if carouselFocusNativeID(g.UI) != "date::calendar" {
		t.Fatal("picker did not open on its day-grid focus stop")
	}
	return picker
}

func checkCalendarNavigationNativePickerResize(t *testing.T, g *Stage, scope *fluidui.Widget, direction fluidui.Direction) {
	t.Helper()
	if !g.UI.FocusWidget("date::calendar::next") {
		t.Fatal("picker arrow did not accept programmatic focus")
	}
	paintCalendarDirectionNative(t, g)
	assertCalendarNavigationNativeClipped(t, g, "date::calendar::next")
	scope.Direction = fluidui.RightToLeft
	if direction == fluidui.RightToLeft {
		scope.Direction = fluidui.LeftToRight
	}
	paintCalendarDirectionNative(t, g)
	assertCalendarNavigationNativeClipped(t, g, "date::calendar::next")
	old := g.GPUFrame()
	g.RenderScale = 3 - g.RenderScale
	resizeCalendarNavigationNative(t, g, 180, 220)
	if g.GPUFrame() == old || carouselFocusNativeID(g.UI) != "date::calendar::next" {
		t.Fatal("target replacement lost the focused retained arrow")
	}
	assertCalendarNavigationNativeClipped(t, g, "date::calendar::next")
	g.UI.KeyDown(fluidui.KeyEnter, false)
	paintCalendarDirectionNative(t, g)
	selection, err := g.UI.DatePickerSelection("date")
	if err != nil || len(selection.Dates) != 1 || selection.Dates[0].Format("2006-01-02") != "2026-10-04" || carouselFocusNativeID(g.UI) != "date::calendar::next" {
		t.Fatalf("replacement/navigation lost selection or focus: selection=%+v err=%v", selection, err)
	}
}

func assertCalendarNavigationNativeClipped(t *testing.T, g *Stage, id string) {
	t.Helper()
	b, ok := g.UI.Bounds(id)
	v, _ := g.UI.Bounds("date::viewport")
	if !ok || b.X < v.X-.001 || b.Y < v.Y-.001 || b.X+b.W > v.X+v.W+.001 || b.Y+b.H > v.Y+v.H+.001 {
		t.Fatalf("focused %s bounds=%+v outside popup viewport=%+v", id, b, v)
	}
}
