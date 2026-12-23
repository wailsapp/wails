package stage

import (
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"image"
	"image/color"
	"math"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// These tests submit calendar painting to real GPU targets, but assert public
// logical geometry and input state. They do not read framebuffer pixels or
// drive a physical desktop resize.
func TestCalendarDirectionNativeInheritedKeys(t *testing.T) {
	runCalendarDirectionNative(t, func(t *testing.T, g *Stage, scope *fluidui.Widget) {
		calendar := addCalendarDirectionNative(t, g, "calendar", "scope", fluidui.CalendarOptions{
			Month:    calendarDirectionNativeDate(t, "2026-10-01"),
			Selected: []time.Time{calendarDirectionNativeDate(t, "2026-10-15")},
		})
		scope.Direction = fluidui.RightToLeft
		paintCalendarDirectionNative(t, g)
		if !g.UI.FocusWidget(calendar.ID) {
			t.Fatal("calendar did not accept focus")
		}
		g.UI.KeyDown(fluidui.KeyLeft, false)
		g.UI.KeyDown(fluidui.KeyEnter, false)
		paintCalendarDirectionNative(t, g)
		assertCalendarDirectionNativeSelection(t, g, calendar.ID, "2026-10-16")
	})
}

func TestCalendarDirectionNativeBrowserKeys(t *testing.T) {
	var cases []struct {
		Name, Month, Selected string
		Direction             fluidui.Direction
		WeekStartsOn          time.Weekday
		Disabled              []string
		Keys                  []struct {
			Key, Want string
			Shift     bool
		}
	}
	readCarouselSizingNativeJSON(t, "../../../pkg/fluidui/testdata/calendar-direction.json", &cases)
	keyCount := 0
	keys := map[string]fluidui.Key{"ArrowLeft": fluidui.KeyLeft, "ArrowRight": fluidui.KeyRight, "ArrowUp": fluidui.KeyUp, "ArrowDown": fluidui.KeyDown, "Home": fluidui.KeyHome, "End": fluidui.KeyEnd, "PageUp": fluidui.KeyPageUp, "PageDown": fluidui.KeyPageDown}
	for _, tc := range cases {
		keyCount += len(tc.Keys)
		t.Run(tc.Name, func(t *testing.T) {
			runCalendarDirectionNative(t, func(t *testing.T, g *Stage, scope *fluidui.Widget) {
				scope.Direction = tc.Direction
				w := addCalendarDirectionNative(t, g, "calendar", scope.ID, fluidui.CalendarOptions{
					Month: calendarDirectionNativeDate(t, tc.Month), Selected: []time.Time{calendarDirectionNativeDate(t, tc.Selected)}, WeekStartsOn: tc.WeekStartsOn,
					DisabledDate: func(d time.Time) bool { return slices.Contains(tc.Disabled, d.Format("2006-01-02")) },
				})
				paintCalendarDirectionNative(t, g)
				if !g.UI.FocusWidget(w.ID) {
					t.Fatal("calendar did not accept focus")
				}
				for _, step := range tc.Keys {
					key, ok := keys[step.Key]
					if !ok {
						t.Fatalf("unknown fixture key %q", step.Key)
					}
					g.UI.KeyDown(key, step.Shift)
					// Commit each focused day through the public input API so no
					// private focusedDate field or reflection is needed to observe it.
					g.UI.KeyDown(fluidui.KeyEnter, false)
					paintCalendarDirectionNative(t, g)
					assertCalendarDirectionNativeSelection(t, g, w.ID, step.Want)
				}
			})
		})
	}
	if len(cases) != 7 || keyCount != 36 {
		t.Fatalf("fixture contract changed: %d cases, %d keys", len(cases), keyCount)
	}
}

func TestCalendarDirectionNativeGeometryAndPointer(t *testing.T) {
	for _, context := range []string{"inherited-rtl", "nested-ltr", "inherited-ltr"} {
		for _, week := range []time.Weekday{time.Sunday, time.Monday} {
			t.Run(fmt.Sprintf("%s/week-%d", context, week), func(t *testing.T) {
				runCalendarDirectionNative(t, func(t *testing.T, g *Stage, scope *fluidui.Widget) {
					checkCalendarDirectionNativeContext(t, g, scope, context, week)
				})
			})
		}
	}
}

func checkCalendarDirectionNativeContext(t *testing.T, g *Stage, scope *fluidui.Widget, context string, week time.Weekday) {
	t.Helper()
	scope.Direction = fluidui.RightToLeft
	nested := &fluidui.Widget{ID: "nested", Parent: scope.ID, Kind: fluidui.FlexKind,
		Flex: &fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Percent(100)}}
	if context == "nested-ltr" {
		nested.Direction = fluidui.LeftToRight
	}
	if context == "inherited-ltr" {
		scope.Direction = fluidui.LeftToRight
	}
	if err := g.UI.Add(nested); err != nil {
		t.Fatal(err)
	}
	rtl := context == "inherited-rtl"
	w := addCalendarDirectionNative(t, g, "calendar", nested.ID, fluidui.CalendarOptions{
		Month: calendarDirectionNativeDate(t, "2026-10-01"), WeekStartsOn: week,
	})
	probe := recordCalendarDirectionNative(t, g)
	paintCalendarDirectionNative(t, g)
	checkCalendarDirectionNativePaint(t, probe, week, rtl)
	checkCalendarDirectionNativePointer(t, g, w, week, rtl)
	probe.text, probe.paths = nil, nil
	// An inherited change reflows; an explicit nearest override stays LTR.
	scope.Direction = fluidui.LeftToRight
	paintCalendarDirectionNative(t, g)
	checkCalendarDirectionNativePaint(t, probe, week, false)
	g.UI.FocusWidget(w.ID)
	g.UI.KeyDown(fluidui.KeyLeft, false)
	g.UI.KeyDown(fluidui.KeyEnter, false)
	assertCalendarDirectionNativeSelection(t, g, w.ID, "2026-10-04")
}

func checkCalendarDirectionNativePointer(t *testing.T, g *Stage, w *fluidui.Widget, week time.Weekday, rtl bool) {
	t.Helper()
	// October 5 is Monday in the second visual row for either week start.
	column := 1 - int(week)
	if rtl {
		column = 6 - column
	}
	x, y := 48+float64(column)*32, 173.1875
	g.UI.PointerDown(x, y)
	g.UI.PointerUp(x, y)
	assertCalendarDirectionNativeSelection(t, g, w.ID, "2026-10-05")
	g.UI.PointerDown(x, y)
	g.UI.PointerUp(x, y)
	selection, _ := g.UI.CalendarSelection(w.ID)
	if len(selection.Dates) != 0 {
		t.Fatal("second pointer click did not toggle the date")
	}
	previousX, nextX := 48., 240.
	if rtl {
		previousX, nextX = nextX, previousX
	}
	g.UI.PointerDown(previousX, 58)
	g.UI.PointerUp(previousX, 58)
	if w.Calendar.Month.Format("2006-01-02") != "2026-09-01" {
		t.Fatal("previous control did not retain chronological meaning")
	}
	g.UI.PointerDown(nextX, 58)
	g.UI.PointerUp(nextX, 58)
	if w.Calendar.Month.Format("2006-01-02") != "2026-10-01" {
		t.Fatal("next control did not retain chronological meaning")
	}
}

func TestCalendarDirectionNativeDatePickerReveal(t *testing.T) {
	runCalendarDirectionNative(t, func(t *testing.T, g *Stage, scope *fluidui.Widget) {
		scope.Direction = fluidui.RightToLeft
		picker := &fluidui.Widget{ID: "date", Parent: scope.ID, Kind: fluidui.DatePickerKind,
			Flex:       &fluidui.FlexStyle{Position: fluidui.Absolute, Left: fluidui.Px(20), Top: fluidui.Px(40), Width: fluidui.Px(130), Height: fluidui.Px(36)},
			DatePicker: &fluidui.DatePickerOptions{Calendar: fluidui.CalendarOptions{Month: calendarDirectionNativeDate(t, "2026-10-01"), Today: calendarDirectionNativeDate(t, "2026-10-04"), Selected: []time.Time{calendarDirectionNativeDate(t, "2026-10-04")}}},
		}
		if err := g.UI.Add(picker); err != nil {
			t.Fatal(err)
		}
		old := g.Renderer

		g.layout(165, 210)
		g.layout(165, 210)
		if g.Renderer == old || g.GPUFrame().Bounds().Size() != image.Pt(int(165*g.RenderScale), int(210*g.RenderScale)) {
			t.Fatal("narrow logical viewport did not replace the GPU target")
		}
		if err := g.UI.OpenDatePicker(picker.ID); err != nil {
			t.Fatal(err)
		}
		paintCalendarDirectionNative(t, g)
		assertCalendarDirectionNativeRevealed(t, g, "2026-10-04", true)
		if carouselFocusNativeID(g.UI) != "date::calendar" {
			t.Fatal("opening picker did not focus the retained calendar")
		}
		for _, step := range []struct {
			key  fluidui.Key
			want string
		}{{fluidui.KeyLeft, "2026-10-05"}, {fluidui.KeyEnd, "2026-10-10"}, {fluidui.KeyHome, "2026-10-04"}, {fluidui.KeyDown, "2026-10-11"}, {fluidui.KeyDown, "2026-10-18"}} {
			g.UI.KeyDown(step.key, false)
			paintCalendarDirectionNative(t, g)
			assertCalendarDirectionNativeRevealed(t, g, step.want, true)
		}
		// Same date/viewport with a changed inherited direction must invalidate
		// reveal caching and scroll to the opposite physical weekday column.
		scope.Direction = fluidui.LeftToRight
		paintCalendarDirectionNative(t, g)
		assertCalendarDirectionNativeRevealed(t, g, "2026-10-18", false)
		scope.Direction = fluidui.RightToLeft
		paintCalendarDirectionNative(t, g)
		assertCalendarDirectionNativeRevealed(t, g, "2026-10-18", true)
		g.UI.KeyDown(fluidui.KeyEnter, false)
		selection, err := g.UI.DatePickerSelection(picker.ID)
		if err != nil || len(selection.Dates) != 1 || selection.Dates[0].Format("2006-01-02") != "2026-10-18" || picker.Open || carouselFocusNativeID(g.UI) != picker.ID {
			t.Fatalf("picker did not commit/close/restore focus: selection=%+v open=%t focus=%s err=%v", selection, picker.Open, carouselFocusNativeID(g.UI), err)
		}
		paintCalendarDirectionNative(t, g)
	})
}

func assertCalendarDirectionNativeRevealed(t *testing.T, g *Stage, day string, rtl bool) {
	t.Helper()
	d := calendarDirectionNativeDate(t, day)
	calendar, _ := g.UI.Bounds("date::calendar")
	viewport, _ := g.UI.Bounds("date::viewport")
	// October 2026 starts Thursday, with September 27 in the first Sunday cell.
	index := int(d.Sub(calendarDirectionNativeDate(t, "2026-09-27")) / (24 * time.Hour))
	column := index % 7
	if rtl {
		column = 6 - column
	}
	cell := fluidui.Rect{X: calendar.X + 12 + float64(column)*32, Y: calendar.Y + 87.1875 + float64(index/7)*40, W: 32, H: 32}
	if cell.X < viewport.X-.001 || cell.Y < viewport.Y-.001 || cell.X+cell.W > viewport.X+viewport.W+.001 || cell.Y+cell.H > viewport.Y+viewport.H+.001 {
		t.Fatalf("focused %s cell %+v is outside clipped viewport %+v (calendar %+v rtl=%t)", day, cell, viewport, calendar, rtl)
	}
}

type calendarDirectionNativeText struct {
	label  string
	bounds fluidui.Rect
}
type calendarDirectionNativeProbe struct {
	uihost.Backend[fluidui.Rect]
	text  []calendarDirectionNativeText
	paths [][][2]float64
}

func (p *calendarDirectionNativeProbe) Text(b fluidui.Rect, text string, size float64, weight int, c color.Color, center bool, tracking float64) {
	p.text = append(p.text, calendarDirectionNativeText{text, b})
	p.Backend.Text(b, text, size, weight, c, center, tracking)
}

func (p *calendarDirectionNativeProbe) Line(points [][2]float64, width float64, c color.Color) {
	p.paths = append(p.paths, slices.Clone(points))
	p.Backend.Line(points, width, c)
}

func recordCalendarDirectionNative(t *testing.T, g *Stage) *calendarDirectionNativeProbe {
	t.Helper()
	pw, ph := int(math.Ceil(float64(g.Width)*g.RenderScale)), int(math.Ceil(float64(g.Height)*g.RenderScale))
	backend, err := gpudraw.New(pw, ph, g.RenderScale, "")
	if err != nil {
		t.Fatal(err)
	}
	probe := &calendarDirectionNativeProbe{Backend: backend}
	r, err := fluidui.NewGPURenderer(uihost.Key{}, pw, ph, g.RenderScale, g.Renderer.Theme, probe)
	if err != nil {
		backend.Close()
		t.Fatal(err)
	}
	g.Renderer.Close()
	g.Renderer, g.GPUFrame = r, backend.Image
	return probe
}

func checkCalendarDirectionNativePaint(t *testing.T, p *calendarDirectionNativeProbe, week time.Weekday, rtl bool) {
	t.Helper()
	if len(p.text) != 43 || len(p.paths) != 2 {
		t.Fatalf("unexpected calendar draw commands: %d text, %d paths", len(p.text), len(p.paths))
	}
	if p.text[0].label != "October 2026" {
		t.Fatalf("unexpected month heading %q", p.text[0].label)
	}
	checkCalendarDirectionNativeLabels(t, p.text, week, rtl)
	for i, path := range p.paths {
		x, endpoint, tip := 40., 10., 6.
		if (i == 1) != rtl {
			x, endpoint, tip = 232, 6, 10
		}
		want := [][2]float64{{x + endpoint, 54}, {x + tip, 58}, {x + endpoint, 62}}
		if !slices.Equal(path, want) {
			t.Fatalf("navigation %d path=%v want=%v", i, path, want)
		}
	}
}

func checkCalendarDirectionNativeLabels(t *testing.T, textRecords []calendarDirectionNativeText, week time.Weekday, rtl bool) {
	t.Helper()
	start := calendarDirectionNativeDate(t, "2026-09-27").AddDate(0, 0, int(week))
	for i := 0; i < 35; i++ {
		column := i % 7
		if rtl {
			column = 6 - column
		}
		want := fluidui.Rect{X: 32 + float64(column)*32, Y: 117.1875 + float64(i/7)*40, W: 32, H: 32}
		text := textRecords[8+i]
		if text.bounds != want || text.label != strconv.Itoa(start.AddDate(0, 0, i).Day()) {
			t.Fatalf("day %d command=%+v want=%+v", i, text, want)
		}
		if i < 7 {
			weekday := textRecords[1+i]
			want.Y, want.H = 90, 19.1875
			if weekday.bounds != want || weekday.label != time.Weekday((int(week) + i) % 7).String()[:2] {
				t.Fatalf("weekday %d command=%+v want=%+v", i, weekday, want)
			}
		}
	}
}

func runCalendarDirectionNative(t *testing.T, check func(*testing.T, *Stage, *fluidui.Widget)) {
	t.Helper()
	for _, theme := range []fluidui.Theme{fluidui.NeutralLight(), fluidui.NeutralDark()} {
		for _, scale := range []float64{1, 2} {
			t.Run(fmt.Sprintf("dark-%t/%gx", theme.Dark, scale), func(t *testing.T) {
				g, _, _ := newScaleNativeTestGame(t, 320, 400)
				g.Paint, g.RenderScale, g.Renderer.Theme = nil, scale, theme
				create := g.ResizeRendererWithScale
				g.ResizeRendererWithScale = func(w, h int, density float64) (*fluidui.Renderer, error) {
					r, err := create(w, h, density)
					if err == nil {
						r.Theme = theme
					}
					return r, err
				}
				scope := &fluidui.Widget{ID: "scope", Kind: fluidui.FlexKind,
					Flex: &fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Percent(100)}}
				if err := g.UI.Add(scope); err != nil {
					t.Fatal(err)
				}

				g.layout(320, 400)
				g.layout(320, 400)
				if g.layoutError != nil || g.GPUFrame().Bounds().Size() != image.Pt(int(320*scale), int(400*scale)) {
					t.Fatalf("native target initialization: bounds=%v error=%v", g.GPUFrame().Bounds(), g.layoutError)
				}
				check(t, g, scope)
			})
		}
	}
}

func addCalendarDirectionNative(t *testing.T, g *Stage, id, parent string, options fluidui.CalendarOptions) *fluidui.Widget {
	t.Helper()
	options.Today = calendarDirectionNativeDate(t, "2026-10-04")
	w := &fluidui.Widget{ID: id, Parent: parent, Kind: fluidui.CalendarKind, Calendar: &options,
		// Equal inline insets and an explicit width keep the browser fixture's
		// physical left:20 anchor when inherited RTL swaps logical insets.
		Flex: &fluidui.FlexStyle{Position: fluidui.Absolute, Left: fluidui.Px(20), Right: fluidui.Px(20), Top: fluidui.Px(30), Width: fluidui.Px(248), Height: fluidui.Px(331.1875)}}
	if err := g.UI.Add(w); err != nil {
		t.Fatal(err)
	}
	return w
}

func paintCalendarDirectionNative(t *testing.T, g *Stage) {
	t.Helper()
	g.Invalidate()
	g.Draw(nil)
	if g.layoutError != nil {
		t.Fatal(g.layoutError)
	}
}

func calendarDirectionNativeDate(t *testing.T, value string) time.Time {
	t.Helper()
	d, err := time.Parse("2006-01-02", value)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func assertCalendarDirectionNativeSelection(t *testing.T, g *Stage, id, want string) {
	t.Helper()
	selection, err := g.UI.CalendarSelection(id)
	if err != nil || len(selection.Dates) != 1 || selection.Dates[0].Format("2006-01-02") != want {
		t.Fatalf("calendar selection=%+v error=%v, want %s", selection, err, want)
	}
}
