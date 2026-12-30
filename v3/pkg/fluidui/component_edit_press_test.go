package fluidui

import (
	"context"
	"image"
	"image/color"
	"slices"
	"testing"

	geomap "github.com/wailsapp/wails/v3/pkg/fluidui/maps"
)

func TestReplaceKeepsThePressedControl(t *testing.T) {
	clicks := 0
	row := func(kind Kind, x float64, disabled bool) []*Widget {
		return []*Widget{
			{ID: "row", Kind: FlexKind, Bounds: Rect{X: x, Y: 10, W: 200, H: 40}},
			{ID: "open", Parent: "row", Kind: kind, Text: "Open", Disabled: disabled, Bounds: Rect{X: 0, Y: 0, W: 100, H: 32},
				OnEvent: func(e Event) {
					if e.Type == Click {
						clicks++
					}
				}},
		}
	}
	fixture := func(t *testing.T, kind Kind) *UI {
		t.Helper()
		clicks = 0
		app := NewUI()
		if err := app.AddWidgets(row(kind, 10, false)...); err != nil {
			t.Fatal(err)
		}
		if err := app.Layout(Rect{W: 400, H: 300}); err != nil {
			t.Fatal(err)
		}
		return app
	}
	replace := func(t *testing.T, app *UI, widgets []*Widget) {
		t.Helper()
		if err := app.Replace("row", widgets...); err != nil {
			t.Fatal(err)
		}
	}
	const x, y = 60, 26
	for _, kind := range []Kind{ButtonKind, CheckboxKind} {
		t.Run("the release clicks the new "+string(kind), func(t *testing.T) {
			app := fixture(t, kind)
			app.PointerMove(x, y)
			app.PointerDown(x, y)
			replace(t, app, row(kind, 10, false))
			if w := app.byID["open"]; app.captured != "open" || !app.pointerPressed || app.hover != "open" {
				t.Fatalf("%q does not look pressed", w.ID)
			}
			app.PointerUp(x, y)
			app.PointerUp(x, y)
			if clicks != 1 {
				t.Fatalf("%d clicks, want 1", clicks)
			}
		})
	}
	t.Run("a tap clicks it", func(t *testing.T) {
		app := fixture(t, ButtonKind)
		app.TouchDown(x, y)
		replace(t, app, row(ButtonKind, 10, false))
		app.TouchUp(x, y)
		if clicks != 1 {
			t.Fatalf("%d clicks, want 1", clicks)
		}
	})
	t.Run("a pointer handler gets the release", func(t *testing.T) {
		var phases []PointerPhase
		card := func() []*Widget {
			widgets := row(CardKind, 10, false)
			widgets[1].OnPointer = func(e PointerEvent) bool {
				phases = append(phases, e.Phase)
				return false
			}
			return widgets
		}
		app := fixture(t, ButtonKind)
		replace(t, app, card())
		app.PointerDown(x, y)
		replace(t, app, card())
		app.PointerUp(x, y)
		if want := []PointerPhase{PointerPress, PointerRelease}; !slices.Equal(phases, want) || clicks != 1 {
			t.Fatalf("phases %v and %d clicks, want %v and 1", phases, clicks, want)
		}
	})
	t.Run("a slider follows the pointer", func(t *testing.T) {
		slider := func() []*Widget {
			widgets := row(SliderKind, 10, false)
			widgets[1].Max, widgets[1].Step = 100, 1
			return widgets
		}
		app := fixture(t, ButtonKind)
		replace(t, app, slider())
		app.PointerDown(x, y)
		replace(t, app, slider())
		app.PointerMove(900, y)
		if value := app.byID["open"].Value; value != 100 {
			t.Fatalf("value %v, want 100", value)
		}
	})
	t.Run("a drag can still start", func(t *testing.T) {
		draggable := func() []*Widget {
			widgets := row(ButtonKind, 10, false)
			widgets[1].Draggable = true
			return widgets
		}
		app := fixture(t, ButtonKind)
		replace(t, app, draggable())
		app.PointerDown(x, y)
		replace(t, app, draggable())
		app.PointerMove(x+10, y)
		if drag, ok := app.DragState(); !ok || drag.Source != "open" || drag.StartX != x {
			t.Fatalf("drag %+v, %v", drag, ok)
		}
		app.PointerUp(x+10, y)
		if clicks != 0 {
			t.Fatalf("%d clicks, want 0", clicks)
		}
	})
	t.Run("a control that moved away is not hovered", func(t *testing.T) {
		app := fixture(t, ButtonKind)
		app.PointerMove(x, y)
		app.PointerDown(x, y)
		replace(t, app, row(ButtonKind, 180, false))
		if app.hover != "" {
			t.Fatalf("hovered %q", app.hover)
		}
	})
	for name, test := range map[string]struct {
		widgets  []*Widget
		releaseX float64
	}{
		"a release outside it":       {row(ButtonKind, 10, false), 150},
		"a control that moved away":  {row(ButtonKind, 180, false), x},
		"a disabled control":         {row(ButtonKind, 10, true), x},
		"another kind of control":    {row(SwitchKind, 10, false), x},
		"a control that is not back": {row(ButtonKind, 10, false)[:1], x},
	} {
		t.Run("no click from "+name, func(t *testing.T) {
			app := fixture(t, ButtonKind)
			app.PointerDown(x, y)
			replace(t, app, test.widgets)
			app.PointerUp(test.releaseX, y)
			if clicks != 0 {
				t.Fatalf("%d clicks, want 0", clicks)
			}
		})
	}
	t.Run("no click from a swipe in a carousel", func(t *testing.T) {
		app, button := carouselDragButtonFixture(t)
		clicks = 0
		app.PointerDown(200, 140)
		if app.captured != button.ID {
			t.Fatalf("captured %q", app.captured)
		}
		if err := app.Replace(button.ID, &Widget{Kind: ButtonKind, Bounds: button.Bounds, Flex: button.Flex, OnEvent: func(e Event) {
			if e.Type == Click {
				clicks++
			}
		}}); err != nil {
			t.Fatal(err)
		}
		app.PointerMove(150, 140)
		app.PointerUp(150, 140)
		if clicks != 0 {
			t.Fatalf("%d clicks, want 0", clicks)
		}
	})
	t.Run("no click after a removal hook cancels the pointer", func(t *testing.T) {
		app := fixture(t, ButtonKind)
		app.byID["open"].component = &componentHooks{removed: func(ui *UI, _ *Widget) { ui.CancelPointer() }}
		app.PointerDown(x, y)
		replace(t, app, row(ButtonKind, 10, false))
		app.PointerUp(x, y)
		if clicks != 0 {
			t.Fatalf("%d clicks, want 0", clicks)
		}
	})
	// Each keeps the press in its controller, and a new widget has a new controller.
	for name, root := range map[string]func() *Widget{
		"map": func() *Widget {
			tiles := geomap.TileProviderFunc(func(context.Context, geomap.TileID) (image.Image, error) {
				return mapTestImage(color.NRGBA{A: 255}), nil
			})
			return NewMap("canvas", MapProps{TileProvider: tiles}).Root()
		},
		"flow":       func() *Widget { return NewFlow("canvas", FlowProps{}).Root() },
		"pixel grid": func() *Widget { return idNewPixelGrid("canvas", PixelGridOptions{Rows: 8, Cols: 8}).Widget },
	} {
		t.Run("no click from a new "+name, func(t *testing.T) {
			clicks = 0
			canvas := func() *Widget {
				w := root()
				w.Bounds = Rect{W: 300, H: 300}
				w.OnEvent = func(e Event) {
					if e.Type == Click {
						clicks++
					}
				}
				return w
			}
			app := NewUI()
			if err := app.AddWidgets(canvas()); err != nil {
				t.Fatal(err)
			}
			if err := app.Layout(Rect{W: 400, H: 300}); err != nil {
				t.Fatal(err)
			}
			app.PointerDown(60, 60)
			if app.captured != "canvas" {
				t.Fatalf("captured %q", app.captured)
			}
			if err := app.Replace("canvas", canvas()); err != nil {
				t.Fatal(err)
			}
			app.PointerUp(60, 60)
			if clicks != 0 {
				t.Fatalf("%d clicks, want 0", clicks)
			}
		})
	}
	t.Run("no date from a new calendar", func(t *testing.T) {
		app := NewUI()
		calendar := func() *Widget {
			return &Widget{ID: "calendar", Kind: CalendarKind, Bounds: Rect{X: 0, Y: 0, W: 280, H: 300}, Calendar: &CalendarOptions{}}
		}
		if err := app.AddWidgets(calendar()); err != nil {
			t.Fatal(err)
		}
		if err := app.Layout(Rect{W: 400, H: 300}); err != nil {
			t.Fatal(err)
		}
		app.PointerDown(140, 150)
		if err := app.Replace("calendar", calendar()); err != nil {
			t.Fatal(err)
		}
		if app.captured != "" {
			t.Fatalf("captured %q", app.captured)
		}
	})
}
