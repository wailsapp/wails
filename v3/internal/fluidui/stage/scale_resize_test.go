package stage

import (
	"errors"
	"github.com/wailsapp/wails/v3/internal/fluidui/testrender"
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"image"
	"math"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type scaleAllocation struct {
	width, height int
	scale         float64
}

func newScaleResizeTestGame(t *testing.T, initial float64) (*Stage, *float64, *[]scaleAllocation) {
	t.Helper()
	g, _ := newResizeTestGame(t, 1)
	create := func(width, height int, scale float64) (*fluidui.Renderer, error) {
		r, err := testrender.New(int(math.Ceil(float64(width)*scale)), int(math.Ceil(float64(height)*scale)), scale, fluidui.NeutralLight())
		if err == nil {
			t.Cleanup(r.Close)
		}
		return r, err
	}
	if initial != 1 {
		r, err := create(g.Width, g.Height, initial)
		if err != nil {
			t.Fatal(err)
		}
		g.Renderer.Close()
		g.Renderer, g.UI.MeasureWidget = r, r.MeasureWidget
		g.renderScale = 0
	}
	density := initial
	var calls []scaleAllocation
	g.DeviceScaleFactor = func() float64 { return density }
	g.ResizeRendererWithScale = func(width, height int, scale float64) (*fluidui.Renderer, error) {
		calls = append(calls, scaleAllocation{width, height, scale})
		return create(width, height, scale)
	}
	g.layout(320, 240)
	return g, &density, &calls
}

func TestScaleResizeSameLogicalSizeRoundTripAndNoUnchangedAllocation(t *testing.T) {
	g, density, calls := newScaleResizeTestGame(t, 1)
	for i, scale := range []float64{2, 1} {

		old := g.Renderer
		*density = scale
		for range 4 {
			g.layout(320, 240)
		}
		if len(*calls) != i+1 || g.Renderer == old {
			t.Fatal("density did not commit immediately")
		}
		g.layout(320, 240)
		if len(*calls) != i+1 || g.Renderer == old || g.Renderer.Scale() != scale {
			t.Fatalf("density did not commit: calls=%v scale=%g", *calls, g.Renderer.Scale())
		}
		if got := testrender.Size(g.Renderer); got != image.Pt(int(320*scale), int(240*scale)) {
			t.Fatalf("wrong physical target: %v", got)
		}
		if g.Width != 320 || g.Height != 240 || g.UI.Viewport != (fluidui.Rect{W: 320, H: 240}) || !g.needsRasterize() {
			t.Fatal("density changed logical layout or failed to invalidate")
		}
		g.layout(320, 240)
		if len(*calls) != i+1 {
			t.Fatal("unchanged density reallocated")
		}
	}
}

func TestScaleResizeFractionalFactoryRoundsPhysicalDimensionsUp(t *testing.T) {
	g, density, calls := newScaleResizeTestGame(t, 1)
	*density = 1.25

	g.layout(321, 241)
	if err := g.flushResize(); err != nil {
		t.Fatal(err)
	}
	if len(*calls) != 1 || (*calls)[0] != (scaleAllocation{321, 241, 1.25}) || testrender.Size(g.Renderer) != image.Pt(402, 302) {
		t.Fatalf("fractional density was rounded before the factory: %v", *calls)
	}
}

func TestScaleResizeFractionalDrawKeepsCommittedLogicalViewport(t *testing.T) {
	g, density, _ := newScaleResizeTestGame(t, 1)
	root := &fluidui.Widget{ID: "root", Kind: fluidui.FlexKind,
		Flex: &fluidui.FlexStyle{Width: fluidui.Percent(100), Height: fluidui.Percent(100)}}
	if err := g.UI.Add(root); err != nil {
		t.Fatal(err)
	}
	*density = 1.25

	g.layout(321, 241)
	if err := g.flushResize(); err != nil {
		t.Fatal(err)
	}
	g.UI.DrawPrepared(g.Renderer)
	g.frameSize = image.Pt(g.Width, g.Height)
	g.frameScale = g.Renderer.Scale()
	if g.texture != nil {
		defer g.texture.Deallocate()
	}
	want := fluidui.Rect{W: 321, H: 241}
	if bounds, _ := g.UI.Bounds("root"); bounds != want || g.UI.Viewport != want {
		t.Fatalf("Draw expanded logical viewport to ceil allocation: root=%+v viewport=%+v", bounds, g.UI.Viewport)
	}
	transform := g.textureTransform(402, 302)
	if x, y := transform.Apply(400, 300); x != 320 || y != 240 {
		t.Fatalf("ceil allocation compressed density: physical(400,300) -> logical(%g,%g)", x, y)
	}
}

func TestScaleResizeAutoClampsOnlyValidMonitorValues(t *testing.T) {
	for _, tc := range []struct{ monitor, want float64 }{{.1, .5}, {4, 2}, {1.25, 1.25}} {
		g, density, calls := newScaleResizeTestGame(t, 1)
		*density = tc.monitor

		g.layout(320, 240)
		if err := g.flushResize(); err != nil {
			t.Fatal(err)
		}
		if len(*calls) != 1 || (*calls)[0].scale != tc.want {
			t.Fatalf("monitor %g became %v; want %g", tc.monitor, *calls, tc.want)
		}
	}
}

func TestScaleResizeInvalidMonitorRetainsLastValidObservation(t *testing.T) {
	for _, invalid := range []float64{0, -1, math.NaN(), math.Inf(1), math.Inf(-1)} {
		g, density, calls := newScaleResizeTestGame(t, 1)

		*density = 1.5
		g.layout(320, 240)
		*density = invalid
		g.layout(320, 240)
		if err := g.flushResize(); err != nil || len(*calls) != 1 || (*calls)[0].scale != 1.5 {
			t.Fatalf("invalid monitor %g replaced/postponed last valid observation: %v %v", invalid, *calls, err)
		}
	}
}

func TestScaleResizeInvalidInitialMonitorUsesRendererScaleOrOne(t *testing.T) {
	for _, noRenderer := range []bool{false, true} {
		initial, _, calls := newScaleResizeTestGame(t, 1.25)
		// Start a fresh observer: no valid monitor value has been sampled.
		g := &Stage{Width: 320, Height: 240, UI: fluidui.NewUI(), Renderer: initial.Renderer,
			DeviceScaleFactor: func() float64 { return 0 }, ResizeRendererWithScale: initial.ResizeRendererWithScale}
		want := 1.25
		if noRenderer {
			g.Renderer = nil
			want = 1
		}

		g.layout(321, 240)
		if err := g.flushResize(); err != nil || len(*calls) != 1 || (*calls)[0].scale != want {
			t.Fatalf("initial invalid density lost fallback %g: %v %v", want, *calls, err)
		}
	}
}

func TestScaleResizeFixedOverrideAndFactoryPrecedence(t *testing.T) {
	g, _, calls := newScaleResizeTestGame(t, 1)
	g.RenderScale = 3
	g.DeviceScaleFactor = func() float64 { t.Fatal("fixed density queried monitor"); return 0 }
	g.ResizeRenderer = func(int, int) (*fluidui.Renderer, error) {
		t.Fatal("legacy factory took precedence")
		return nil, nil
	}

	g.layout(320, 240)
	if err := g.flushResize(); err != nil || len(*calls) != 1 || (*calls)[0].scale != 2 {
		t.Fatalf("fixed override did not respect the allocation bound: %v %v", *calls, err)
	}
}

func TestScaleResizeInvalidFixedOverrideFailsBeforeAllocation(t *testing.T) {
	for _, invalid := range []float64{-1, math.NaN(), math.Inf(1), math.Inf(-1)} {
		g, _, calls := newScaleResizeTestGame(t, 1)
		old := g.Renderer
		g.RenderScale = invalid
		g.DeviceScaleFactor = func() float64 { t.Fatal("invalid fixed density fell through to monitor"); return 1 }
		g.layout(330, 250)
		if g.layoutError == nil || len(*calls) != 0 || g.Renderer != old {
			t.Fatalf("invalid fixed density %g was accepted: %v", invalid, g.layoutError)
		}
		if err := g.Update(); err != g.layoutError {
			t.Fatalf("invalid override did not reach Update: %v", err)
		}
	}
}

func TestScaleResizeLegacyFactoryIgnoresScaleFields(t *testing.T) {
	g, calls := newResizeTestGame(t, 1)
	g.RenderScale = math.NaN()
	g.DeviceScaleFactor = func() float64 { t.Fatal("legacy mode queried monitor"); return 2 }

	g.layout(330, 250)
	if err := g.flushResize(); err != nil || len(*calls) != 1 || (*calls)[0] != image.Pt(330, 250) || g.Renderer.Scale() != 1 {
		t.Fatalf("new density fields changed legacy behavior: %v %v", *calls, err)
	}
}

func TestScaleResizeUpdateObservesDensityAndFlushesBeforeInput(t *testing.T) {
	g, density, calls := newScaleResizeTestGame(t, 1)
	*density = 2
	g.FrameLimit, g.frames, g.clipboardBound = 1, 1, true
	if err := g.Update(); err != gpu.Termination {
		t.Fatal(err)
	}
	if len(*calls) != 1 || g.Renderer.Scale() != 2 {
		t.Fatal("Update did not flush density before input/frame-limit handling")
	}
}

func TestScaleResizeUpdateMergesDensityWithoutLosingPendingLogicalSize(t *testing.T) {
	g, density, calls := newScaleResizeTestGame(t, 1)
	g.layout(400, 300)
	*density = 2
	g.FrameLimit, g.frames, g.clipboardBound = 1, 1, true
	if err := g.Update(); err != gpu.Termination {
		t.Fatal(err)
	}
	if len(*calls) != 2 || (*calls)[1] != (scaleAllocation{400, 300, 2}) {
		t.Fatalf("Update lost the immediately committed logical dimensions: %v", *calls)
	}
}

func TestScaleResizeFailurePreservesUsableRendererAndReports(t *testing.T) {
	for _, nilSurface := range []bool{false, true} {
		g, density, _ := newScaleResizeTestGame(t, 1)
		old := g.Renderer
		failure := errors.New("density allocation failed")
		g.ResizeRendererWithScale = func(int, int, float64) (*fluidui.Renderer, error) {
			if nilSurface {
				return nil, nil
			}
			return nil, failure
		}
		*density = 2

		g.layout(320, 240)
		g.layout(320, 240)
		if g.layoutError == nil || !nilSurface && !errors.Is(g.layoutError, failure) || g.Renderer != old || g.Renderer.Scale() != 1 {
			t.Fatalf("failed density discarded committed renderer: %v", g.layoutError)
		}
		if err := g.Update(); err != g.layoutError {
			t.Fatal("density allocation error did not reach Update")
		}
		old.Clear()
		if testrender.Size(old) != image.Pt(320, 240) {
			t.Fatal("density allocation failure closed the old surface")
		}
	}
}

type scaleCloseProbe struct {
	uihost.Backend[fluidui.Rect]
	closed int
}

func (b *scaleCloseProbe) Close() { b.closed++ }

func TestScaleResizeRejectsReusedOrWrongScaleRenderer(t *testing.T) {
	for _, reuse := range []bool{true, false} {
		g, density, _ := newScaleResizeTestGame(t, 1)
		old, candidate := g.Renderer, g.Renderer
		probe := &scaleCloseProbe{}
		if !reuse {
			var err error
			candidate, err = fluidui.NewGPURenderer(uihost.Key{}, 320, 240, 1, fluidui.NeutralLight(), probe)
			if err != nil {
				t.Fatal(err)
			}
			defer candidate.Close()
		}
		g.ResizeRendererWithScale = func(int, int, float64) (*fluidui.Renderer, error) { return candidate, nil }
		*density = 2

		g.layout(320, 240)
		g.layout(320, 240)
		if g.layoutError == nil || g.Renderer != old || !reuse && probe.closed != 1 {
			t.Fatalf("malformed factory result was accepted or leaked: reused=%v error=%v closes=%d", reuse, g.layoutError, probe.closed)
		}
		if err := g.Update(); err != g.layoutError {
			t.Fatal("malformed factory error did not reach Update")
		}
		old.Clear()
		if testrender.Size(old) != image.Pt(320, 240) {
			t.Fatal("rejecting a malformed factory result closed the old renderer")
		}
	}
}

func TestScaleResizePreservesFocusSelectionScrollAndPointerMapping(t *testing.T) {
	g, density, _ := newScaleResizeTestGame(t, 1)
	area := &fluidui.Widget{ID: "scroll", Kind: fluidui.ScrollAreaKind, Bounds: fluidui.Rect{W: 280, H: 200}, ContentHeight: 800}
	editor := &fluidui.Widget{ID: "editor", Parent: "scroll", Kind: fluidui.InputKind, Text: "abcdefgh", Bounds: fluidui.Rect{X: 10, Y: 150, W: 120, H: 36}}
	for _, widget := range []*fluidui.Widget{area, editor} {
		if err := g.UI.Add(widget); err != nil {
			t.Fatal(err)
		}
	}
	if err := g.UI.ScrollTo("scroll", 0, 100); err != nil {
		t.Fatal(err)
	}
	before, _ := g.UI.Bounds("editor")
	g.UI.PointerDown(before.X+20, before.Y+18)
	g.UI.PointerUp(before.X+20, before.Y+18)
	if err := g.UI.SetSelection("editor", 2, 5); err != nil {
		t.Fatal(err)
	}
	var focusEvents int
	g.UI.OnEvent = func(e fluidui.Event) {
		if e.Type == fluidui.Focus || e.Type == fluidui.Blur {
			focusEvents++
		}
	}
	*density = 2

	g.layout(320, 240)
	if got, _ := g.UI.Bounds("editor"); got != before {
		t.Fatal("pending density changed logical hit coordinates")
	}
	if err := g.flushResize(); err != nil {
		t.Fatal(err)
	}
	if a, c, _ := g.UI.Selection("editor"); a != 2 || c != 5 || area.ScrollY != 100 || focusEvents != 0 {
		t.Fatalf("density lost interaction state: selection=%d,%d scroll=%g focus events=%d", a, c, area.ScrollY, focusEvents)
	}
	after, _ := g.UI.Bounds("editor")
	g.frameSize = image.Pt(g.Width, g.Height)
	g.frameScale = g.Renderer.Scale()
	transform := g.textureTransform(640, 480)
	x, y := transform.Apply((before.X+20)*2, (before.Y+18)*2)
	if after != before || x != before.X+20 || y != before.Y+18 {
		t.Fatal("density changed logical pointer mapping")
	}
	g.UI.TextInput("X")
	if editor.Text != "abXfgh" {
		t.Fatal("density lost keyboard focus")
	}
	g.UI.Draw(g.Renderer) // Measurement must use the replacement after old.Close.
}
