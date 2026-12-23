package stage

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"os"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/gpudraw"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestAccessibilityNativePaintMutationRefreshesSettledFrame(t *testing.T) {
	if os.Getenv("FLUIDUI_NATIVE_TESTS") != "1" {
		t.Skip("set FLUIDUI_NATIVE_TESTS=1 for native post-paint accessibility publication")
	}
	const width, height = 320, 160
	b, err := gpudraw.New(width, height, 1, "../assets/Inter.ttf")
	if err != nil {
		t.Fatal(err)
	}
	r, err := fluidui.NewGPURenderer(uihost.Key{}, width, height, 1, fluidui.NeutralLight(), b)
	if err != nil {
		b.Close()
		t.Fatal(err)
	}
	view := fluidui.NewUI()
	label := "Before paint"
	button := &fluidui.Widget{ID: "target", Kind: fluidui.ButtonKind, Text: "Visible text", Bounds: fluidui.Rect{X: 20, Y: 20, W: 160, H: 36},
		Accessibility: &fluidui.AccessibilityOptions{Label: &label}}
	paints := 0
	mutator := &fluidui.Widget{ID: "mutator", Kind: fluidui.CustomKind, Bounds: fluidui.Rect{W: 1, H: 1}, Paint: func(*fluidui.Renderer, fluidui.Rect) {
		paints++
		label = "After paint"
	}}
	for _, w := range []*fluidui.Widget{mutator, button} {
		if err := view.Add(w); err != nil {
			r.Close()
			t.Fatal(err)
		}
	}
	adapter := &countedAccessibilityAdapter{}
	g := &Stage{UI: view, Renderer: r, Accessibility: adapter, Width: width, Height: height, OnDemand: true, VerifyPartial: true,
		GPUFrame: func() *gpu.Image { return b.Image() }, UIClock: func() time.Duration { return 0 }, scaleState: scaleState{windowAnchored: true}}
	t.Cleanup(g.Close)
	name := func() string {
		for _, node := range adapter.nodes {
			if node.WidgetID == button.ID {
				return node.Name
			}
		}
		t.Fatal("published snapshot is missing the button")
		return ""
	}
	if err := g.Update(); err != nil {
		t.Fatal(err)
	}
	if got := name(); got != "Before paint" || paints != 0 {
		t.Fatalf("initial publication = %q, paints=%d", got, paints)
	}
	g.Draw(nil)
	if g.layoutError != nil || !g.frameValid || !g.layoutReady || paints != 1 || label != "After paint" {
		t.Fatalf("native draw did not settle after its paint mutation: error=%v valid=%t layout=%t paints=%d label=%q", g.layoutError, g.frameValid, g.layoutReady, paints, label)
	}
	// Only the accessible label changes. Visible content, geometry and the
	// frozen clock stay unchanged, so Update has no independent repaint reason.
	if err := g.Update(); err != nil {
		t.Fatal(err)
	}
	if !g.frameValid || button.Text != "Visible text" {
		t.Fatal("the semantic-only mutation invalidated the rendered frame")
	}
	if got := name(); got != "After paint" {
		t.Fatalf("settled post-paint publication = %q, want After paint", got)
	}
	publications := adapter.captures
	g.Draw(nil)
	if err := g.Update(); err != nil {
		t.Fatal(err)
	}
	if paints != 1 || adapter.captures != publications || g.RetainedStats().Differed != 0 || g.RetainedStats().Verified == 0 {
		t.Fatalf("unchanged frame did not stay cached: paints=%d publications=%d/%d retained=%+v", paints, adapter.captures, publications, g.RetainedStats())
	}
}
