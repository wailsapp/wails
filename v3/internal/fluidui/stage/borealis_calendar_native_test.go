package stage

import (
	"bytes"
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"os"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type borealisCalendarProbe struct {
	fluidui.Skin
	days map[string]fluidui.Rect
}

func (s *borealisCalendarProbe) PaintPart(r *fluidui.Renderer, part *fluidui.PartPaint) bool {
	if part.Kind == fluidui.PartCalendarDay {
		s.days[part.Day.Date.Format("2006-01-02")] = part.Bounds
	}
	return s.Skin.PaintPart(r, part)
}

func TestBorealisCalendarNativeFramesAndActions(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("native GPU test")
	}
	for _, dark := range []bool{false, true} {
		for _, scale := range []float64{1, 2} {
			for _, direction := range []fluidui.Direction{fluidui.LeftToRight, fluidui.RightToLeft} {
				t.Run(fmt.Sprintf("dark-%t-%gx-%s", dark, scale, direction), func(t *testing.T) {
					checkBorealisCalendarNative(t, dark, scale, direction)
				})
			}
		}
	}
}

func checkBorealisCalendarNative(t *testing.T, dark bool, scale float64, direction fluidui.Direction) {
	t.Helper()
	backend, err := gpudraw.New(int(360*scale), int(420*scale), scale, "../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	theme := borealis.Light()
	if dark {
		theme = borealis.Dark()
	}
	r, err := fluidui.NewGPURenderer(uihost.Key{}, int(360*scale), int(420*scale), scale, theme, backend)
	if err != nil {
		backend.Close()
		t.Fatal(err)
	}
	defer r.Close()
	app := fluidui.NewUI()
	probe := &borealisCalendarProbe{Skin: borealis.Skin(), days: map[string]fluidui.Rect{}}
	app.SetSkin(probe)
	app.MeasureWidget = r.MeasureWidget
	app.Motion = borealis.Skin().Motion()
	month := time.Date(2026, time.October, 1, 0, 0, 0, 0, time.UTC)
	calendar := fluidui.NewCalendar(fluidui.CalendarProps{Options: fluidui.CalendarOptions{Month: month, Today: month.AddDate(0, 0, 14), MinDate: month, Mode: fluidui.CalendarRange, ResetOnSelect: true, FixedWeeks: true}}).ID("calendar").Width(fluidui.Px(280))
	if err := app.AddTree(fluidui.NewDirection(direction, calendar).ID("scope")); err != nil {
		t.Fatal(err)
	}
	frame := 0
	draw := func() []byte {
		t.Helper()
		app.Update(time.Duration(frame) * time.Second / 60)
		frame++
		if err := app.Layout(fluidui.Rect{W: 360, H: 420}); err != nil {
			t.Fatal(err)
		}
		backend.BeginFrame()
		r.Clear()
		app.DrawPrepared(r)
		backend.EndFrame()
		if x, y, n, _ := backend.VerifyFrame(); n != 0 {
			t.Fatalf("calendar retained mismatch %d at %d,%d", n, x, y)
		}
		pixels := make([]byte, int(360*scale)*int(420*scale)*4)
		backend.Image().ReadPixels(pixels)
		return pixels
	}
	click := func(day string) {
		t.Helper()
		b, ok := probe.days[day]
		if !ok {
			t.Fatal("day not painted", day)
		}
		app.PointerDown(b.X+b.W/2, b.Y+b.H/2)
		app.PointerUp(b.X+b.W/2, b.Y+b.H/2)
	}
	assertSelection := func(want ...string) {
		t.Helper()
		selection, err := app.CalendarSelection("calendar")
		if err != nil || len(selection.Dates) != len(want) {
			t.Fatalf("selection=%v err=%v want=%v", selection, err, want)
		}
		for i, date := range selection.Dates {
			if date.Format("2006-01-02") != want[i] {
				t.Fatalf("selection=%v want=%v", selection.Dates, want)
			}
		}
	}
	draw()
	click("2026-10-10")
	draw()
	assertSelection("2026-10-10")
	click("2026-10-16")
	draw()
	assertSelection("2026-10-10", "2026-10-16")
	if !app.FocusWidget("calendar") {
		t.Fatal("calendar did not focus")
	}
	app.KeyDown(fluidui.KeyRight, false)
	draw()
	assertSelection("2026-10-10", "2026-10-16")
	for _, days := range [][]time.Time{{month.AddDate(0, 0, 11), month.AddDate(0, 0, 11)}, {month.AddDate(0, 0, 29), month.AddDate(0, 1, 1)}} {
		if err := app.SetCalendarSelection("calendar", days...); err != nil {
			t.Fatal(err)
		}
		draw()
	}
	if _, visible := probe.days["2026-11-02"]; !visible {
		t.Fatal("outside range endpoint was not painted")
	}
	scope, _ := app.Lookup("scope")
	scope.Disabled = true
	draw()
	click("2026-10-10")
	draw()
	assertSelection("2026-10-30", "2026-11-02")
	scope.Disabled = false
	w, _ := app.Lookup("calendar")
	w.Flex.Width = fluidui.Px(248)
	draw()
	custom := 0
	for _, disabled := range []bool{false, true} {
		scope.Disabled = disabled
		w.Calendar.PaintDay = nil
		w.Calendar.FormatDay = func(time.Time) string { return "" }
		backing := draw()
		w.Calendar.PaintDay = func(*fluidui.Renderer, fluidui.Rect, fluidui.CalendarDayState) { custom++ }
		w.Calendar.FormatDay = func(time.Time) string { t.Fatal("custom day also used the label formatter"); return "" }
		if !bytes.Equal(backing, draw()) {
			t.Fatal("custom content changed themed backing", disabled)
		}
	}
	if custom == 0 {
		t.Fatal("custom day painter was suppressed")
	}
	scope.Disabled = false
	w.Calendar.PaintDay = func(r *fluidui.Renderer, b fluidui.Rect, day fluidui.CalendarDayState) {
		r.Text(b, "d", 13, 400, r.Theme.Foreground, true)
	}
	draw()
	app.ReducedMotion = true
	settled := draw()
	if !bytes.Equal(settled, draw()) {
		t.Fatal("reduced-motion calendar did not settle")
	}
}
