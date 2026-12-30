package stage

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"testing"
)

func TestResizeRefreshesStationaryHoverWithoutRepeatingLayout(t *testing.T) {
	for _, tc := range []struct {
		name  string
		width int
		scale float64
		hover string
	}{
		{"logical-size", 400, 1, "first"},
		{"density", 320, 2, "second"},
		{"size-and-density", 400, 1.25, "first"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, density, _ := newScaleResizeTestGame(t, 1)
			g.OnDemand = true
			var hovered string
			paint := func(_ *fluidui.Renderer, w *fluidui.Widget, state fluidui.ControlState) bool {
				if state.Hovered {
					hovered = w.ID
				}
				return true
			}
			for _, w := range []*fluidui.Widget{
				{ID: "root", Kind: fluidui.FlexKind},
				{ID: "first", Parent: "root", Kind: fluidui.ButtonKind, Flex: &fluidui.FlexStyle{Grow: 1}, PaintControl: paint},
				{ID: "second", Parent: "root", Kind: fluidui.ButtonKind, Flex: &fluidui.FlexStyle{Grow: 1}, PaintControl: paint},
			} {
				if err := g.UI.Add(w); err != nil {
					t.Fatal(err)
				}
			}
			g.Invalidate()
			g.layout(320, 240)
			g.updatePointer(180, 20)
			g.noteInput(180, 20, false, false)
			g.UI.DrawPrepared(g.Renderer)
			if hovered != "second" {
				t.Fatalf("initial hover = %q, want second", hovered)
			}

			*density = tc.scale
			g.layout(tc.width, 240)
			if g.layoutError != nil {
				t.Fatal(g.layoutError)
			}
			g.frameValid = true
			g.updatePointer(180, 20)
			g.noteInput(180, 20, false, false)
			if !g.layoutReady || !g.needsRasterize() {
				t.Fatal("resize hover refresh must repaint without discarding the prepared layout")
			}
			hovered = ""
			g.UI.DrawPrepared(g.Renderer)
			if hovered != tc.hover {
				t.Fatalf("resized hover = %q, want %q", hovered, tc.hover)
			}
			g.frameValid = true
			g.updatePointer(180, 20)
			g.noteInput(180, 20, false, false)
			if g.needsRasterize() {
				t.Fatal("settled stationary pointer repainted again")
			}
			g.updatePointer(181, 20)
			g.noteInput(181, 20, false, false)
			if g.layoutReady || !g.needsRasterize() {
				t.Fatal("actual pointer movement must still invalidate layout and painting")
			}
		})
	}
}

func TestResizeWheelInvalidatesCachedHitTargetsWithoutAllocating(t *testing.T) {
	g, calls := newResizeTestGame(t, 1)
	for _, w := range []*fluidui.Widget{
		{ID: "area", Kind: fluidui.ScrollAreaKind, Bounds: fluidui.Rect{W: 300, H: 180}, ContentHeight: 400},
		{ID: "visible", Parent: "area", Kind: fluidui.ButtonKind, Bounds: fluidui.Rect{X: 10, Y: 10, W: 100, H: 40}},
		{ID: "below", Parent: "area", Kind: fluidui.ButtonKind, Bounds: fluidui.Rect{X: 10, Y: 70, W: 100, H: 40}},
	} {
		if err := g.UI.Add(w); err != nil {
			t.Fatal(err)
		}
	}
	g.layout(320, 240)
	g.noteInput(20, 20, false, false)
	g.frameValid = true
	g.layout(450, 320)
	old := g.Renderer
	g.OnDemand, g.frameValid = true, true
	before, _ := g.UI.Bounds("visible")
	g.UI.Wheel(20, 20, 0, 60)
	g.UI.StepScroll(1)
	g.noteInput(20, 20, false, true)
	if !g.needsRasterize() {
		t.Fatal("wheel changed hit targets without invalidating the displayed frame")
	}
	if len(*calls) != 1 || g.Renderer != old || g.Width != 450 || g.Height != 320 {
		t.Fatal("wheel allocated or committed the pending renderer")
	}
	if after, _ := g.UI.Bounds("below"); after != before {
		t.Fatalf("wheel did not move the next button into the former hit target: %+v -> %+v", before, after)
	}
	var clicked string
	g.UI.OnEvent = func(e fluidui.Event) {
		if e.Type == fluidui.Click {
			clicked = e.ID
		}
	}
	g.UI.PointerDown(20, 20)
	g.UI.PointerUp(20, 20)
	if clicked != "below" {
		t.Fatalf("scrolled hit target = %q, want below", clicked)
	}
}

func TestResizeCacheDistinguishesWindowEdgesFromCapturedDrags(t *testing.T) {
	g, calls := newResizeTestGame(t, 1)
	g.layout(280, 200)
	g.OnDemand, g.frameValid = true, true
	// Window-edge motion stays outside the resized client area.
	for _, p := range [][2]int{{290, 40}, {300, 50}, {320, 60}} {
		g.noteInput(p[0], p[1], true, false)
		if g.needsRasterize() {
			t.Fatal("outside window-edge movement invalidated the cached frame")
		}
	}
	g.noteInput(20, 20, false, false)
	if !g.needsRasterize() {
		t.Fatal("entering visible content did not refresh its hover state")
	}
	g.frameValid = true
	g.noteInput(20, 20, true, true)
	if !g.needsRasterize() {
		t.Fatal("press inside content did not refresh its pressed state")
	}
	g.frameValid = true
	g.noteInput(350, 250, true, false)
	if !g.needsRasterize() {
		t.Fatal("captured drag outside content did not refresh its selection")
	}
	g.frameValid = true
	g.noteInput(350, 250, true, false)
	if !g.needsRasterize() {
		t.Fatal("stationary captured drag suppressed autoscroll repainting")
	}
	g.noteInput(350, 250, false, true)
	g.frameValid = true
	g.noteInput(360, 260, false, false)
	if g.needsRasterize() || len(*calls) != 1 {
		t.Fatal("released outside movement repainted or allocated a renderer")
	}
}

func TestResizeSteadyAbsoluteLayoutClampsChangedScrollExtent(t *testing.T) {
	g, calls := newResizeTestGame(t, 1)
	area := &fluidui.Widget{ID: "area", Kind: fluidui.ScrollAreaKind, Bounds: fluidui.Rect{W: 300, H: 100}, ContentHeight: 1000, ScrollY: 900}
	if err := g.UI.Add(area); err != nil {
		t.Fatal(err)
	}
	g.layout(320, 240)
	if area.ScrollY != 900 {
		t.Fatalf("initial scroll position = %g, want 900", area.ScrollY)
	}
	area.ContentHeight = 200
	g.layout(320, 240)
	if area.ScrollY != 100 {
		t.Fatalf("steady layout left ScrollY=%g beyond the new maximum 100", area.ScrollY)
	}
	if len(*calls) != 0 {
		t.Fatal("steady layout unnecessarily rebuilt its surface")
	}
}
