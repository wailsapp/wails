package constructor

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// fakeToolWindow is a window as a host would open it, with its UI laid out at the
// window's size.
type fakeToolWindow struct {
	options     ToolWindowOptions
	title       string
	closed      bool
	invalidated int
}

func (w *fakeToolWindow) SetTitle(title string) { w.title = title }
func (w *fakeToolWindow) Invalidate()           { w.invalidated++ }
func (w *fakeToolWindow) Focus()                {}
func (w *fakeToolWindow) Close()                { w.closed = true }

func (w *fakeToolWindow) press(t *testing.T, id string, at func(fluidui.Rect) (float64, float64), moves ...[2]float64) {
	t.Helper()
	ui := w.options.UI
	if err := ui.Layout(fluidui.Rect{W: float64(w.options.Width), H: float64(w.options.Height)}); err != nil {
		t.Fatal(err)
	}
	b, ok := ui.Bounds(id)
	if !ok {
		t.Fatalf("%s is not in the window", id)
	}
	x, y := at(b)
	ui.PointerDown(x, y)
	for _, m := range moves {
		x, y = b.X+m[0]*b.W, b.Y+m[1]*b.H
		ui.PointerMove(x, y)
	}
	ui.PointerUp(x, y)
}

func lightWindowEditor(t *testing.T) (*Editor, *[]*fakeToolWindow, *[]fluidui.Theme, *int) {
	t.Helper()
	t.Setenv(StateEnv, t.TempDir())
	e := chromeEditor(t)
	layoutEditor(t, e, fluidui.Rect{W: 1400, H: 900})
	var windows []*fakeToolWindow
	var shown []fluidui.Theme
	woken := 0
	e.OpenWindow = func(o ToolWindowOptions) (ToolWindow, error) {
		w := &fakeToolWindow{options: o, title: o.Title}
		windows = append(windows, w)
		return w, nil
	}
	e.ShowThemeNow = func(theme fluidui.Theme) { shown = append(shown, theme) }
	e.Wake = func() { woken++ }
	return e, &windows, &shown, &woken
}

func center(b fluidui.Rect) (float64, float64) { return b.X + b.W/2, b.Y + b.H/2 }

// Where the host opens windows, a light is changed in a window of its own: dragging
// on its pad shows the chrome lit as it goes, and letting go keeps it.
func TestALightIsChangedInItsOwnWindow(t *testing.T) {
	e, windows, shown, woken := lightWindowEditor(t)
	e.openLightPop(e.chromeLights(), 0, fluidui.Rect{})
	if len(*windows) != 1 || e.widgets[lightPopID] != nil {
		t.Fatalf("opened %d windows, popover in the main window %t", len(*windows), e.widgets[lightPopID] != nil)
	}
	w := (*windows)[0]
	if w.title != "Light 1 · Constructor" {
		t.Fatalf("title %q", w.title)
	}
	w.press(t, lightPopID+":pad", center, [2]float64{.7, .5}, [2]float64{.9, .5})
	if len(*shown) == 0 || *woken == 0 {
		t.Fatalf("the drag showed %d themes and woke the main window %d times", len(*shown), *woken)
	}
	if got := (*shown)[len(*shown)-1].Lights[0]; !(got.Angle > 80 && got.Angle < 100) {
		t.Fatalf("the chrome showed a light at %v°, want from the right", got.Angle)
	}
	if got := e.settings.Lights[0].Angle; got != 90 {
		t.Fatalf("kept a light at %v°, want 90", got)
	}
	// A press on the colour keeps it, and the window stays open on the light.
	w.press(t, lightPopID+":color:sv", func(b fluidui.Rect) (float64, float64) { return b.X + b.W*.8, b.Y + b.H*.2 })
	if e.lightPop == nil || e.settings.Lights[0].Color == "" {
		t.Fatalf("open %t, colour %q", e.lightPop != nil, e.settings.Lights[0].Color)
	}
	// Another light opens in the same window.
	e.changeSettings(func(s *Settings) { s.Lights = append(s.Lights, newLight(s.Lights)) })
	e.openLightPop(e.chromeLights(), 1, fluidui.Rect{})
	if len(*windows) != 1 || w.closed || w.title != "Light 2 · Constructor" || e.lightPop.index != 1 {
		t.Fatalf("windows %d, closed %t, title %q", len(*windows), w.closed, w.title)
	}
	// Removing it closes the window.
	w.press(t, lightPopID+":remove", center)
	if !w.closed || e.lightPop != nil || e.lightWindow != nil || len(e.settings.Lights) != 1 {
		t.Fatalf("closed %t, open %t, lights %d", w.closed, e.lightPop != nil, len(e.settings.Lights))
	}
}

// Closing the window lets the panel go, and takes away a light it was showing.
func TestClosingTheLightWindowTakesAwayItsPreview(t *testing.T) {
	e, windows, shown, _ := lightWindowEditor(t)
	e.openLightPop(e.chromeLights(), 0, fluidui.Rect{})
	w := (*windows)[0]
	ui := w.options.UI
	if err := ui.Layout(fluidui.Rect{W: float64(w.options.Width), H: float64(w.options.Height)}); err != nil {
		t.Fatal(err)
	}
	b, _ := ui.Bounds(lightPopID + ":pad")
	ui.PointerDown(center(b))
	ui.PointerMove(b.X+b.W*.9, b.Y+b.H/2)
	if !e.lightPop.showing {
		t.Fatal("the drag shows nothing")
	}
	morphed := 0
	e.MorphTheme = func(fluidui.Theme) error { morphed++; return nil }
	w.options.Closed()
	if e.lightPop != nil || e.lightWindow != nil || morphed == 0 || len(*shown) == 0 {
		t.Fatalf("open %t, preview taken away %t", e.lightPop != nil, morphed != 0)
	}
	if e.settings.Lights[0].Angle != 0 {
		t.Fatalf("kept a light at %v° that was only shown", e.settings.Lights[0].Angle)
	}
	// It opens again.
	e.openLightPop(e.chromeLights(), 0, fluidui.Rect{})
	if len(*windows) != 2 {
		t.Fatalf("opened %d windows, want another", len(*windows))
	}
}
