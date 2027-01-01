package stage

import (
	"errors"
	"image"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/testrender"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func newResizeTestGame(t *testing.T, scale int) (*Stage, *[]image.Point) {
	t.Helper()
	renderer := func(width, height int) (*fluidui.Renderer, error) {
		r, err := testrender.New(width*scale, height*scale, float64(scale), fluidui.NeutralLight())
		if err == nil {
			t.Cleanup(r.Close)
		}
		return r, err
	}
	r, err := renderer(320, 240)
	if err != nil {
		t.Fatal(err)
	}
	g := &Stage{Width: 320, Height: 240, Renderer: r, UI: fluidui.NewUI(), frameState: frameState{frameValid: true}}
	g.UI.MeasureWidget = r.MeasureWidget
	var calls []image.Point
	g.ResizeRenderer = func(width, height int) (*fluidui.Renderer, error) {
		calls = append(calls, image.Pt(width, height))
		return renderer(width, height)
	}
	g.layout(320, 240)
	return g, &calls
}

func TestResizeAppliesEveryLatestSizeWithoutDelay(t *testing.T) {
	g, calls := newResizeTestGame(t, 1)
	g.OnDemand = true
	for _, size := range []image.Point{{330, 250}, {340, 255}, {360, 270}} {
		w, h := g.layout(size.X, size.Y)
		if w != size.X || h != size.Y || g.Width != w || g.Height != h || g.UI.Viewport != (fluidui.Rect{W: float64(w), H: float64(h)}) {
			t.Fatalf("resize did not update renderer and hit-test layout immediately: %dx%d %+v", w, h, g.UI.Viewport)
		}
		if !g.needsRasterize() {
			t.Fatal("resize retained a stale frame")
		}
		g.frameValid = true
	}
	if len(*calls) != 3 {
		t.Fatalf("resize calls = %v", *calls)
	}
	g.layout(360, 270)
	if len(*calls) != 3 || g.needsRasterize() {
		t.Fatal("unchanged size repeated resize work")
	}
}

func TestResizeQueueKeepsLatestAndCanCancel(t *testing.T) {
	g, calls := newResizeTestGame(t, 1)
	g.queueResize(400, 300)
	g.queueResize(410, 310)
	if err := g.flushResize(); err != nil {
		t.Fatal(err)
	}
	if len(*calls) != 1 || (*calls)[0] != image.Pt(410, 310) {
		t.Fatalf("queued resize = %v", *calls)
	}
	g.queueResize(500, 400)
	g.queueResize(410, 310)
	if err := g.flushResize(); err != nil {
		t.Fatal(err)
	}
	if len(*calls) != 1 {
		t.Fatal("cancelled resize allocated")
	}
}

func TestResizeReturningSameRendererDoesNotCloseIt(t *testing.T) {
	g, _ := newResizeTestGame(t, 1)
	retained := g.Renderer
	// A retained backend updates its target in this callback. This fixture, which
	// draws nothing, exercises adapter ownership independently of native GPU execution.
	g.ResizeRenderer = func(int, int) (*fluidui.Renderer, error) { return retained, nil }
	g.layout(400, 300)
	if !retained.GPU() || g.Renderer != retained { // a closed renderer has let its backend go
		t.Fatal("adapter closed retained renderer")
	}
}

func TestResizeFrameStaysAtTopLeftAtEveryScale(t *testing.T) {
	for _, scale := range []int{1, 2} {
		g, _ := newResizeTestGame(t, scale)
		for _, size := range []image.Point{{600, 240}, {320, 600}, {240, 180}, {450, 300}} {
			g.layout(size.X, size.Y)
			g.frameSize = size // A completed frame was submitted at this logical size.
			matrix := g.textureTransform(size.X*scale, size.Y*scale)
			for _, logical := range []image.Point{{0, 0}, {40, 60}, size} {
				x, y := matrix.Apply(float64(logical.X*scale), float64(logical.Y*scale))
				if x != float64(logical.X) || y != float64(logical.Y) {
					t.Fatalf("%dx marker %v moved to %g,%g", scale, logical, x, y)
				}
			}
		}
	}
}

func TestResizeErrorsPreserveLastValidSurfaceAndReachUpdate(t *testing.T) {
	for _, nilSurface := range []bool{false, true} {
		t.Run(map[bool]string{false: "factory-error", true: "nil-surface"}[nilSurface], func(t *testing.T) {
			g, _ := newResizeTestGame(t, 1)
			old := g.Renderer
			failure := errors.New("surface allocation failed")
			g.ResizeRenderer = func(int, int) (*fluidui.Renderer, error) {
				if nilSurface {
					return nil, nil
				}
				return nil, failure
			}
			g.layout(400, 300)
			g.layout(400, 300)
			if g.layoutError == nil || !nilSurface && !errors.Is(g.layoutError, failure) {
				t.Fatalf("resize failure was not retained: %v", g.layoutError)
			}
			if g.Renderer != old || g.Width != 320 || g.Height != 240 || g.UI.Viewport != (fluidui.Rect{W: 320, H: 240}) {
				t.Fatal("failed resize replaced the last valid renderer or layout")
			}
			if err := g.Update(); err != g.layoutError {
				t.Fatalf("Update did not report resize error before input: %v", err)
			}
			old.Clear()
			if testrender.Size(old) != image.Pt(320, 240) {
				t.Fatal("failed resize closed the existing surface")
			}
		})
	}
}

func TestResizeUpdateFlushesBeforeFocusAndInput(t *testing.T) {
	g, calls := newResizeTestGame(t, 1)
	g.queueResize(400, 300)
	// The frame limit exits Update before querying focus or any OS input. The
	// latest renderer dimensions must already have been applied by this point.
	g.FrameLimit, g.frames, g.clipboardBound = 1, 1, true
	if err := g.Update(); err != gpu.Termination {
		t.Fatalf("Update returned %v", err)
	}
	if len(*calls) != 1 || g.Width != 400 || g.Height != 300 {
		t.Fatal("Update left the final resize pending without another Layout callback")
	}
}

func TestResizePreservesFocusSelectionScrollAndHitCoordinates(t *testing.T) {
	g, _ := newResizeTestGame(t, 1)
	app := g.UI
	widgets := []*fluidui.Widget{
		{ID: "root", Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Direction: fluidui.Column, Padding: fluidui.AllEdges(12)}},
		{ID: "scroll", Parent: "root", Kind: fluidui.ScrollAreaKind, Bounds: fluidui.Rect{W: 280, H: 140}, ContentHeight: 800, Flex: &fluidui.FlexStyle{Grow: 1}},
		{ID: "editor", Parent: "scroll", Kind: fluidui.InputKind, Text: "abcdefgh", Bounds: fluidui.Rect{X: 10, Y: 150, W: 120, H: 36}},
	}
	for _, w := range widgets {
		if err := app.Add(w); err != nil {
			t.Fatal(err)
		}
	}
	if err := app.Layout(fluidui.Rect{W: 320, H: 240}); err != nil {
		t.Fatal(err)
	}
	if err := app.ScrollTo("scroll", 0, 100); err != nil {
		t.Fatal(err)
	}
	before, _ := app.Bounds("editor")
	app.PointerDown(before.X+20, before.Y+18)
	app.PointerUp(before.X+20, before.Y+18)
	if err := app.SetSelection("editor", 2, 5); err != nil {
		t.Fatal(err)
	}
	var focusEvents int
	app.OnEvent = func(e fluidui.Event) {
		if e.Type == fluidui.Focus || e.Type == fluidui.Blur {
			focusEvents++
		}
	}
	g.layout(500, 300)
	if got, _ := app.Bounds("editor"); got != before || app.Viewport.W != 500 {
		t.Fatal("resize changed top-left hit coordinates or failed to update viewport")
	}
	if err := g.flushResize(); err != nil {
		t.Fatal(err)
	}
	if a, c, _ := app.Selection("editor"); a != 2 || c != 5 || widgets[1].ScrollY != 100 || focusEvents != 0 {
		t.Fatalf("resize changed interaction state: selection=%d,%d scroll=%g events=%d", a, c, widgets[1].ScrollY, focusEvents)
	}
	if got, _ := app.Bounds("editor"); got != before {
		t.Fatalf("top-left/scroll anchoring moved editor: %+v -> %+v", before, got)
	}
	root, _ := app.Bounds("root")
	if root.W != 500 || root.H != 300 {
		t.Fatalf("committed resize did not reflow: %+v", root)
	}
	app.TextInput("X")
	if widgets[2].Text != "abXfgh" {
		t.Fatal("resize lost keyboard focus")
	}
	// This also verifies that the measurement callback targets the replacement
	// renderer after the old native surface has closed.
	app.Draw(g.Renderer)
}

func TestResizeClampsNativeDimensionsAndPreservesFixedMode(t *testing.T) {
	g, calls := newResizeTestGame(t, 1)
	if w, h := g.layout(0, -20); w != 1 || h != 1 {
		t.Fatalf("Layout returned nonpositive dimensions: %dx%d", w, h)
	}
	if err := g.flushResize(); err != nil || len(*calls) != 1 || (*calls)[0] != image.Pt(1, 1) {
		t.Fatalf("renderer received invalid dimensions: %v %v", *calls, err)
	}
	fixed, fixedCalls := newResizeTestGame(t, 1)
	fixed.queueResize(450, 300)
	fixed.ResizeRenderer = nil
	if w, h := fixed.layout(800, 600); w != 320 || h != 240 {
		t.Fatal("fixed-size renderer changed its logical size")
	}
	if err := fixed.flushResize(); err != nil || len(*fixedCalls) != 0 || !fixed.needsRasterize() {
		t.Fatal("switching to fixed mode left pending work or a frozen frame")
	}
}
