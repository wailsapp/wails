package stage

import (
	"errors"
	"github.com/wailsapp/wails/v3/internal/fluidui/testrender"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"math"
	"testing"
)

func TestDensityTransitionsWithoutLogicalResize(t *testing.T) {
	g, legacyCalls := newResizeTestGame(t, 1)
	g.OnDemand = true
	pane := &fluidui.Widget{ID: "pane", Kind: fluidui.ScrollAreaKind, Bounds: fluidui.Rect{W: 300, H: 200}, ContentHeight: 800}
	editor := &fluidui.Widget{ID: "editor", Parent: "pane", Kind: fluidui.InputKind, Text: "abcdefgh", Bounds: fluidui.Rect{X: 12, Y: 150, W: 180, H: 36}}
	for _, widget := range []*fluidui.Widget{pane, editor} {
		if err := g.UI.Add(widget); err != nil {
			t.Fatal(err)
		}
	}
	if err := g.UI.Layout(fluidui.Rect{W: 320, H: 240}); err != nil {
		t.Fatal(err)
	}
	if err := g.UI.ScrollTo("pane", 0, 100); err != nil {
		t.Fatal(err)
	}
	bounds, _ := g.UI.Bounds("editor")
	g.UI.PointerDown(bounds.X+20, bounds.Y+18)
	g.UI.PointerUp(bounds.X+20, bounds.Y+18)
	if err := g.UI.SetSelection("editor", 2, 5); err != nil {
		t.Fatal(err)
	}
	density := 1.0
	g.monitorScale = func() float64 { return density }
	var scales []float64
	g.ResizeRendererWithScale = func(w, h int, scale float64) (*fluidui.Renderer, error) {
		scales = append(scales, scale)
		r, err := testrender.New(int(math.Ceil(float64(w)*scale)), int(math.Ceil(float64(h)*scale)), scale, g.Renderer.Theme)
		if err == nil {
			t.Cleanup(r.Close)
		}
		return r, err
	}
	for _, next := range []float64{1.25, 1.5, 2, 1} {
		density = next
		before := len(scales)
		g.layout(320, 240)
		if g.layoutError != nil {
			t.Fatal(g.layoutError)
		}
		if len(scales) != before+1 || scales[before] != next || !g.needsRasterize() {
			t.Fatalf("density %g did not rebuild and invalidate: %v", next, scales)
		}
		if g.Width != 320 || g.Height != 240 || g.UI.Viewport != (fluidui.Rect{W: 320, H: 240}) {
			t.Fatal("display transition changed logical coordinates")
		}
		if a, c, _ := g.UI.Selection("editor"); a != 2 || c != 5 || pane.ScrollY != 100 {
			t.Fatal("density transition lost selection or scroll")
		}
		if got, _ := g.UI.Bounds("editor"); got != bounds {
			t.Fatal("density transition changed logical hit coordinates")
		}
		g.frameValid = true
		g.layout(320, 240)
		if len(scales) != before+1 || g.needsRasterize() {
			t.Fatal("unchanged density repeated work")
		}
	}
	if len(*legacyCalls) != 0 {
		t.Fatal("scale-aware callback did not take precedence")
	}
	g.UI.TextInput("X")
	if editor.Text != "abXfgh" {
		t.Fatal("density transition lost input focus")
	}
}

func TestDensitySelectionFallbackAndOverride(t *testing.T) {
	for _, tc := range []struct {
		name                           string
		monitor, previous, fixed, want float64
	}{
		{"fractional", 1.25, 1, 0, 1.25},
		{"missing at startup", 0, 0, 0, 1},
		{"missing after move", 0, 2, 0, 2},
		{"invalid", math.NaN(), 1.5, 0, 1.5},
		{"infinite", math.Inf(1), 1.5, 0, 1.5},
		{"negative", -1, 2, 0, 2},
		{"allocation bound", 3, 1, 0, 2},
		{"fixed", 2, 1, 1.25, 1.25},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := Stage{RenderScale: tc.fixed, scaleState: scaleState{renderScale: tc.previous, monitorScale: func() float64 {
				if tc.fixed != 0 {
					t.Fatal("fixed scale queried the monitor")
				}
				return tc.monitor
			}}}
			if got := g.targetRenderScale(); got != tc.want {
				t.Fatalf("scale=%g, want %g", got, tc.want)
			}
		})
	}
}

func TestDensityFailureAndCombinedResize(t *testing.T) {
	g, _ := newResizeTestGame(t, 1)
	g.renderScale = 1
	g.monitorScale = func() float64 { return 2 }
	old := g.Renderer
	failure := errors.New("allocation failed")
	calls := 0
	g.ResizeRendererWithScale = func(w, h int, scale float64) (*fluidui.Renderer, error) {
		calls++
		if w != 400 || h != 300 || scale != 2 {
			t.Fatalf("request=%dx%d @%g", w, h, scale)
		}
		return nil, failure
	}
	g.queueResize(350, 250)
	g.queueResize(400, 300)
	if err := g.flushResize(); !errors.Is(err, failure) {
		t.Fatal(err)
	}
	if calls != 1 || g.Renderer != old || g.renderScale != 1 || g.Width != 320 || !g.frameValid {
		t.Fatal("failed replacement changed the valid surface")
	}
	old.Clear() // Still usable after failure.
	// Returning to the original display and size cancels the pending request.
	g.monitorScale = func() float64 { return 1 }
	g.queueResize(320, 240)
	if err := g.flushResize(); err != nil || calls != 1 {
		t.Fatal("cancelled transition allocated")
	}
}
