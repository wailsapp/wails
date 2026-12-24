//go:build gpu_pixels

package gpudraw

import (
	"bytes"
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func TestCalendarVariantsGPU(t *testing.T) {
	for _, scale := range []float64{1, 2} {
		for _, theme := range []fluidui.Theme{fluidui.NeutralLight(), fluidui.NeutralDark()} {
			t.Run(fmt.Sprintf("%gx/dark=%t", scale, theme.Dark), func(t *testing.T) {
				b, err := New(int(520*scale), int(560*scale), scale, "../assets/Inter.ttf")
				if err != nil {
					t.Fatal(err)
				}
				r, err := fluidui.NewGPURenderer(uihost.Key{}, b.width, b.height, scale, theme, b)
				if err != nil {
					b.Close()
					t.Fatal(err)
				}
				defer r.Close()
				app := fluidui.NewUI()
				date := time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)
				calendar := fluidui.NewCalendar(fluidui.CalendarProps{Options: fluidui.CalendarOptions{Month: date, Today: date.AddDate(0, 0, 3), Selected: []time.Time{date.AddDate(0, 0, 14)}, CellSize: 40, ShowWeekNumbers: true}}).ID("calendar").WithFlex(fluidui.FlexStyle{Width: fluidui.Px(344), NoShrink: true})
				root := fluidui.NewDirection(fluidui.RightToLeft, calendar).ID("dir").WithBounds(fluidui.Rect{X: 20, Y: 30}).WithFlex(fluidui.FlexStyle{Direction: fluidui.Column, Width: fluidui.Px(344), Height: fluidui.Px(500)})
				if err := app.AddTree(root); err != nil {
					t.Fatal(err)
				}
				paint := func() []byte {
					if err := app.Layout(fluidui.Rect{W: 520, H: 560}); err != nil {
						t.Fatal(err)
					}
					r.Clear()
					app.Draw(r)
					return textImagePixels(b.Image())
				}
				before := paint()
				uploads := b.Stats().TextureUploads
				if !bytes.Equal(before, paint()) || uploads != b.Stats().TextureUploads {
					t.Fatal("unchanged calendar changed pixels or uploaded glyphs")
				}
				if b.Stats().DrawCalls == 0 {
					t.Fatal("calendar did not submit GPU draws")
				}
				saveCalendarFrame(t, b, before, "calendar-variants", scale, theme.Dark)
				if err := app.SetCalendarMonth("calendar", date.AddDate(0, 1, 0)); err != nil {
					t.Fatal(err)
				}
				if bytes.Equal(before, paint()) {
					t.Fatal("month navigation left stale pixels")
				}
				if err := app.SetCalendarMonth("calendar", date); err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(before, paint()) {
					t.Fatal("returning to the original month did not restore its frame")
				}
				checkCalendarDayPaintClip(t, calendar.Widget, b, paint, before)
			})
		}
	}
}

func checkCalendarDayPaintClip(t *testing.T, w *fluidui.Widget, b *Backend, paint func() []byte, before []byte) {
	t.Helper()
	marker := color.NRGBA{R: 241, G: 45, B: 162, A: 255}
	var target fluidui.Rect
	w.Calendar.PaintDay = func(r *fluidui.Renderer, box fluidui.Rect, state fluidui.CalendarDayState) {
		if state.Date.Month() == time.October && state.Date.Day() == 15 {
			if !state.Selected {
				t.Fatal("custom painter lost selected state")
			}
			target = box
			r.Fill(fluidui.Rect{W: 520, H: 560}, 0, marker)
			return
		}
		r.Text(box, strconv.Itoa(state.Date.Day()), 14, 400, r.Theme.Foreground, true)
	}
	got := paint()
	x, y := int((target.X+target.W/2)*b.scale), int((target.Y+target.H/2)*b.scale)
	at := (y*b.width + x) * 4
	if target.W == 0 || !bytes.Equal(got[at:at+4], []byte{marker.R, marker.G, marker.B, 255}) {
		t.Fatal("custom day paint missing")
	}
	for _, point := range [][2]int{{1, 1}, {int(30 * b.scale), int(80 * b.scale)}, {b.width - 2, b.height - 2}} {
		at := (point[1]*b.width + point[0]) * 4
		if !bytes.Equal(got[at:at+4], before[at:at+4]) {
			t.Fatal("custom day paint escaped its cell")
		}
	}
}

func saveCalendarFrame(t *testing.T, b *Backend, pixels []byte, name string, scale float64, dark bool) {
	t.Helper()
	dir := os.Getenv("FLUIDUI_CALENDAR_CAPTURE_DIR")
	if dir == "" {
		return
	}
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(dir, fmt.Sprintf("%s-%gx-%t.png", name, scale, dark)))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, &image.RGBA{Pix: pixels, Stride: b.width * 4, Rect: image.Rect(0, 0, b.width, b.height)}); err != nil {
		t.Fatal(err)
	}
}

func TestCalendarControlsGPU(t *testing.T) {
	for _, scale := range []float64{1, 2} {
		for _, theme := range []fluidui.Theme{fluidui.NeutralLight(), fluidui.NeutralDark()} {
			t.Run(fmt.Sprintf("%gx/dark=%t", scale, theme.Dark), func(t *testing.T) {
				b, err := New(int(380*scale), int(530*scale), scale, "../assets/Inter.ttf")
				if err != nil {
					t.Fatal(err)
				}
				r, err := fluidui.NewGPURenderer(uihost.Key{}, b.width, b.height, scale, theme, b)
				if err != nil {
					b.Close()
					t.Fatal(err)
				}
				defer r.Close()
				app := fluidui.NewUI()
				app.MeasureWidget = r.MeasureWidget
				date := time.Date(2026, 10, 15, 0, 0, 0, 0, time.UTC)
				controls := fluidui.NewCalendarControls(fluidui.CalendarControlsProps{StartYear: 2025, EndYear: 2027, CalendarProps: fluidui.CalendarProps{Options: fluidui.CalendarOptions{Today: date, Selected: []time.Time{date}, ShowWeekNumbers: true, ISOWeek: true}}}).ID("date").WithBounds(fluidui.Rect{X: 20, Y: 20}).WithFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 8, Width: fluidui.Px(320), Height: fluidui.Px(490)})
				if err := app.AddTree(controls); err != nil {
					t.Fatal(err)
				}
				paint := func() []byte {
					if err := app.Layout(fluidui.Rect{W: 380, H: 530}); err != nil {
						t.Fatal(err)
					}
					r.Clear()
					app.Draw(r)
					return textImagePixels(b.Image())
				}
				before := paint()
				saveCalendarFrame(t, b, before, "calendar-controls", scale, theme.Dark)
				if err := app.OpenSelect("date::year"); err != nil {
					t.Fatal(err)
				}
				opened := paint()
				if bytes.Equal(before, opened) {
					t.Fatal("year selector did not render its popup")
				}
				app.KeyDown(fluidui.KeyEnd, false)
				app.KeyDown(fluidui.KeyEnter, false)
				app.Blur()
				calendar, _ := app.Lookup("date::calendar")
				year, _ := app.SelectValue("date::year")
				if calendar.Calendar.Month.Year() != 2027 || year != "2027" || bytes.Equal(before, paint()) {
					t.Fatal("year selection did not update the rendered calendar")
				}
				if err := app.SetCalendarMonth(calendar.ID, date); err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(before, paint()) {
					t.Fatal("programmatic month restoration left stale selector/calendar pixels")
				}
			})
		}
	}
}
