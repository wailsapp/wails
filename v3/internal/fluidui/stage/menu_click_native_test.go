package stage

import (
	"fmt"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"os"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/borealis"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/internal/fluidui/internal/fluiduidemo"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type menuClickSkin struct {
	fluidui.Skin
	rows map[string]fluidui.Rect
}

func (s *menuClickSkin) PaintMenuItem(r *fluidui.Renderer, item fluidui.MenuItemPaint) bool {
	s.rows[item.Option.Value] = item.Bounds
	return s.Skin.PaintMenuItem(r, item)
}

// Click the rows actually submitted to the renderer, including menus escaping
// a scroll area's clipping, with updates and layout between press and release.
func TestMenuNativeClicksAtPaintedRows(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("set FLUIDUI_NATIVE_TESTS=1 to run inside the graphics test loop")
	}
	for _, dark := range []bool{false, true} {
		for _, scale := range []float64{1, 2} {
			t.Run(fmt.Sprintf("dark-%t-%gx", dark, scale), func(t *testing.T) {
				theme := borealis.Light()
				if dark {
					theme = borealis.Dark()
				}
				backend, err := gpudraw.New(int(600*scale), int(500*scale), scale, "../assets/Inter.ttf")
				if err != nil {
					t.Fatal(err)
				}
				r, err := fluidui.NewGPURenderer(uihost.Key{}, int(600*scale), int(500*scale), scale, theme, backend)
				if err != nil {
					backend.Close()
					t.Fatal(err)
				}
				defer r.Close()
				app := fluidui.NewUI()
				app.MeasureWidget = r.MeasureWidget
				app.Motion = borealis.Skin().Motion()
				skin := &menuClickSkin{Skin: borealis.Skin(), rows: make(map[string]fluidui.Rect)}
				app.SetSkin(skin)
				options := []fluidui.SelectOption{{Value: "one", Label: "First"}, {Value: "disabled", Label: "Disabled", Disabled: true}, {Value: "two", Label: "Second"}, {Value: "three", Label: "Third"}}
				selected := fluidui.NewSelect(fluidui.SelectProps{Options: options, Value: "one"}).ID("select")
				action := ""
				dropdown := fluidui.NewDropdownMenu("Actions", fluidui.DropdownMenuProps{Options: options, OnAction: func(v string) { action = v }}).ID("dropdown")
				body := fluidui.NewFlex(fluidui.FlexStyle{Direction: fluidui.Column, Gap: 12, Padding: fluidui.AllEdges(10), Height: fluidui.Px(600)}, selected, dropdown).ID("body")
				root := fluidui.NewScrollArea(fluidui.ScrollAreaProps{}, body).ID("scroll").WithFlex(fluidui.FlexStyle{Width: fluidui.Px(260), Height: fluidui.Px(110)})
				if err := app.AddTree(root); err != nil {
					t.Fatal(err)
				}
				frame := 0
				draw := func() {
					t.Helper()
					app.Update(time.Duration(frame) * time.Second / 60)
					frame++
					if err := app.Layout(fluidui.Rect{W: 600, H: 500}); err != nil {
						t.Fatal(err)
					}
					clear(skin.rows)
					backend.BeginFrame()
					r.Clear()
					app.DrawPrepared(r)
					backend.EndFrame()
					if x, y, n, _ := backend.VerifyFrame(); n != 0 {
						t.Fatalf("retained mismatch %d at %d,%d", n, x, y)
					}
				}
				draw()
				for _, w := range []*fluidui.Widget{selected.Widget, dropdown.Widget} {
					for _, value := range []string{"three", "two", "one", "two", "three"} {
						if w.Kind == fluidui.SelectKind {
							err = app.OpenSelect(w.ID)
						} else {
							err = app.OpenMenu(w.ID)
						}
						if err != nil {
							t.Fatal(err)
						}
						draw()
						row, ok := skin.rows[value]
						if !ok {
							t.Fatal("row was not drawn", value)
						}
						x, y := row.X+row.W/2, row.Y+row.H/2
						app.PointerMove(x, y)
						app.PointerDown(x, y)
						draw()
						draw()
						app.PointerUp(x, y)
						draw()
						got := action
						if w.Kind == fluidui.SelectKind {
							got = w.Choice
						}
						if got != value {
							t.Fatalf("%s: got %q want %q", w.ID, got, value)
						}
						if _, open := app.PopupPresence(w.ID); open {
							t.Fatalf("%s stayed open", w.ID)
						}
					}
				}
			})
		}
	}
}

func TestStudioNativeDropdownClicks(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("set FLUIDUI_NATIVE_TESTS=1 to run inside the graphics test loop")
	}
	d, err := fluiduidemo.NewTransitions(true)
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	backend, err := gpudraw.New(1440, 1000, 1, "../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	r, err := fluidui.NewGPURenderer(uihost.Key{}, 1440, 1000, 1, fluiduidemo.ApplicationTheme(true), backend)
	if err != nil {
		backend.Close()
		t.Fatal(err)
	}
	defer r.Close()
	app := d.UI
	app.MeasureWidget = r.MeasureWidget
	app.TransitionShaderValidator = r.ValidateTransitionShader
	skin := &menuClickSkin{Skin: borealis.Skin(), rows: make(map[string]fluidui.Rect)}
	app.SetSkin(skin)
	frame := 0
	draw := func() {
		t.Helper()
		app.Update(time.Duration(frame) * time.Second / 60)
		frame++
		if err := app.Layout(fluidui.Rect{W: 1440, H: 1000}); err != nil {
			t.Fatal(err)
		}
		clear(skin.rows)
		backend.BeginFrame()
		r.Clear()
		app.DrawPrepared(r)
		backend.EndFrame()
		if x, y, n, _ := backend.VerifyFrame(); n != 0 {
			t.Fatalf("retained mismatch %d at %d,%d", n, x, y)
		}
	}
	draw()
	for repeat := 0; repeat < 3; repeat++ {
		for _, entry := range []struct{ id, value string }{{"effect", "slide"}, {"effect", "fade"}, {"mode", "spring"}, {"mode", "timed"}, {"ease", "1"}, {"ease", "0"}, {"channel", "layout"}, {"channel", "appearance"}} {
			id := "motion-editor-" + entry.id
			w, ok := app.Lookup(id)
			if !ok {
				t.Fatal(id)
			}
			if err := app.Focus(id); err != nil {
				t.Fatal(err)
			}
			draw()
			trigger, _ := app.Bounds(id)
			x, y := trigger.X+trigger.W/2, trigger.Y+trigger.H/2
			app.PointerMove(x, y)
			app.PointerDown(x, y)
			draw()
			app.PointerUp(x, y)
			draw()
			row, ok := skin.rows[entry.value]
			if !ok {
				t.Fatalf("%s option %s not drawn; choice=%s rows=%v", id, entry.value, w.Choice, skin.rows)
			}
			x, y = row.X+row.W/2, row.Y+row.H/2
			app.PointerMove(x, y)
			app.PointerDown(x, y)
			draw()
			draw()
			app.PointerUp(x, y)
			draw()
			if w.Choice != entry.value {
				t.Fatalf("%s got %s want %s", id, w.Choice, entry.value)
			}
			if _, open := app.PopupPresence(id); open {
				t.Fatalf("%s stayed open", id)
			}
		}
	}
}
