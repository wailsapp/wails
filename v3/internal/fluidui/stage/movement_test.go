package stage

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"testing"
)

func TestOnDemandSteadyLayoutReusesFrame(t *testing.T) {
	g, calls := newResizeTestGame(t, 1)
	g.OnDemand = true
	root := &fluidui.Widget{ID: "root", Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Direction: fluidui.Column}}
	label := &fluidui.Widget{ID: "label", Parent: "root", Kind: fluidui.TextKind, Text: "Stable layout"}
	for _, w := range []*fluidui.Widget{root, label} {
		if err := g.UI.Add(w); err != nil {
			t.Fatal(err)
		}
	}
	measurements := 0
	g.UI.MeasureWidget = func(w *fluidui.Widget) (float64, float64) { measurements++; return g.Renderer.MeasureWidget(w) }
	g.Invalidate()
	g.layout(320, 240)
	before := measurements
	if before == 0 {
		t.Fatal("fixture did not measure flex content")
	}
	g.frameValid = true
	for range 20 {
		g.layout(320, 240)
	}
	if g.needsRasterize() || measurements != before || len(*calls) != 0 {
		t.Fatal("unchanged frames repeated layout or target allocation")
	}
	label.Text = "Updated content"
	g.Invalidate()
	g.layout(320, 240)
	if !g.needsRasterize() || measurements == before {
		t.Fatal("explicit invalidation did not refresh layout")
	}
	before = measurements
	g.UI.DrawPrepared(g.Renderer)
	if measurements != before {
		t.Fatal("drawing repeated the prepared layout")
	}
}

func TestContinuousPaintIsNeverMovementThrottled(t *testing.T) {
	g, _ := newResizeTestGame(t, 1)
	for range 20 {
		g.frameValid = true
		g.layout(320, 240)
		if !g.needsRasterize() {
			t.Fatal("continuous animation was throttled")
		}
	}
}

func TestOnDemandInputInvalidationOverridesFrameReuse(t *testing.T) {
	g, calls := newResizeTestGame(t, 1)
	g.OnDemand, g.frameValid = true, true
	for _, point := range [][2]int{{-10, -20}, {-20, -20}} {
		g.noteInput(point[0], point[1], true, false)
		if g.needsRasterize() {
			t.Fatal("title-bar movement unnecessarily repainted content")
		}
	}
	for _, event := range []struct {
		name       string
		x, y       int
		down, edit bool
	}{
		{"enter-hover", 20, 20, false, false},
		{"content-press", 20, 20, true, true},
		{"captured-drag-outside", -20, -20, true, false},
		{"stationary-selection-autoscroll", -20, -20, true, false},
		{"content-release", -20, -20, false, true},
		{"wheel-key-text-action", -20, -20, false, true},
	} {
		g.frameValid = true
		g.noteInput(event.x, event.y, event.down, event.edit)
		if !g.needsRasterize() || len(*calls) != 0 {
			t.Fatalf("%s did not refresh the existing surface independently of movement", event.name)
		}
	}
	g.frameValid = true
	g.noteInput(-30, -20, false, false)
	if g.needsRasterize() {
		t.Fatal("released pointer outside content prevented movement caching")
	}
}

func TestLayoutRefreshesStationaryPointerWithoutAnotherLayout(t *testing.T) {
	g, _ := newResizeTestGame(t, 1)
	g.OnDemand = true
	g.updatePointer(20, 20)
	g.noteInput(20, 20, false, false)
	g.layout(320, 240)
	g.frameValid = true
	g.updatePointer(20, 20)
	if !g.needsRasterize() || !g.layoutReady {
		t.Fatal("relayout did not refresh stationary hover without repeating layout")
	}
	g.frameValid = true
	g.updatePointer(20, 20)
	if g.needsRasterize() {
		t.Fatal("unchanged stationary pointer repainted again")
	}
}
