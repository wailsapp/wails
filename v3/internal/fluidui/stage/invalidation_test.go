package stage

import (
	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"testing"
)

func TestUpdateDrivenPaintReusesFrameWithoutDelayingInvalidation(t *testing.T) {
	g, _ := newResizeTestGame(t, 1)
	g.PaintOnUpdate = true
	target := gpu.NewImage(g.Width, g.Height)
	t.Cleanup(target.Dispose)
	t.Cleanup(g.Close)
	g.GPUFrame = func() *gpu.Image { return target }
	paints := 0
	g.PaintPrepared = func(*fluidui.Renderer) { paints++ }
	for _, step := range []struct {
		update, width, want int
		invalidate, demand  bool
	}{
		{1, 320, 1, false, false},
		{1, 320, 1, false, false}, // Repeated draw on a faster display.
		{1, 320, 2, true, false},  // Input repaints within the same update.
		{2, 320, 3, false, false},
		{2, 321, 4, false, false}, // Resize does not wait for the next update.
		{3, 321, 4, false, true},  // On-demand mode still waits for changes.
		{3, 321, 5, true, true},
	} {
		g.frames, g.OnDemand = step.update, step.demand
		g.layout(step.width, 240)
		if step.invalidate {
			g.Invalidate()
		}
		g.Draw(nil)
		if g.layoutError != nil || paints != step.want {
			t.Fatalf("step %+v: paints=%d, error=%v", step, paints, g.layoutError)
		}
	}
	g.OnDemand, g.PaintOnUpdate = false, false
	g.Draw(nil)
	g.Draw(nil)
	if paints != 7 {
		t.Fatal("default painter stopped drawing between updates")
	}
}

func TestInvalidationDuringLayoutCallback(t *testing.T) {
	g, _ := newResizeTestGame(t, 1)
	g.OnDemand = true
	root := &fluidui.Widget{ID: "root", Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Direction: fluidui.Column}}
	label := &fluidui.Widget{ID: "label", Kind: fluidui.TextKind, Parent: "root", Text: "a", Flex: &fluidui.FlexStyle{AlignSelf: fluidui.AlignStart}}
	area := &fluidui.Widget{ID: "scroll", Kind: fluidui.ScrollAreaKind, Bounds: fluidui.Rect{W: 100, H: 100}, ContentHeight: 400, ScrollY: 200}
	for _, w := range []*fluidui.Widget{root, label, area} {
		if e := g.UI.Add(w); e != nil {
			t.Fatal(e)
		}
	}
	g.UI.MeasureWidget = func(w *fluidui.Widget) (float64, float64) { return float64(len(w.Text)) * 10, 20 }
	g.Invalidate()
	if e := g.prepareLayout(); e != nil {
		t.Fatal(e)
	}
	area.OnEvent = func(e fluidui.Event) {
		if e.Type == fluidui.Scroll {
			label.Text = "much longer"
			g.Invalidate()
		}
	}
	area.ContentHeight = 100
	g.Invalidate()
	if e := g.prepareLayout(); e != nil {
		t.Fatal(e)
	}
	t.Logf("after callback: text=%q label-width=%g layoutReady=%v", label.Text, label.Bounds.W, g.layoutReady)
	if e := g.prepareLayout(); e != nil {
		t.Fatal(e)
	}
	if label.Bounds.W != 110 {
		t.Errorf("callback invalidation was swallowed: label-width=%g expected110", label.Bounds.W)
	}
}
func TestPaintMutationUpdatesLayoutBeforeWidgetsDraw(t *testing.T) {
	g, _ := newResizeTestGame(t, 1)
	root := &fluidui.Widget{ID: "root", Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Direction: fluidui.Column}}
	label := &fluidui.Widget{ID: "label", Kind: fluidui.TextKind, Parent: "root", Text: "a", Flex: &fluidui.FlexStyle{AlignSelf: fluidui.AlignStart}}
	for _, w := range []*fluidui.Widget{root, label} {
		if e := g.UI.Add(w); e != nil {
			t.Fatal(e)
		}
	}
	g.UI.MeasureWidget = func(w *fluidui.Widget) (float64, float64) { return float64(len(w.Text)) * 10, 20 }
	g.Paint = func(*fluidui.Renderer) { label.Text = "much longer" }
	g.layout(320, 240)
	target := gpu.NewImage(g.Width, g.Height)
	t.Cleanup(target.Dispose)
	t.Cleanup(g.Close)
	g.GPUFrame = func() *gpu.Image { return target }
	g.Draw(nil)
	if g.layoutError != nil {
		t.Fatal(g.layoutError)
	}
	t.Logf("after Paint mutation: text=%q label-width=%g", label.Text, label.Bounds.W)
	if label.Bounds.W != 110 {
		t.Errorf("Paint mutation rendered with stale layout: width=%g expected110", label.Bounds.W)
	}
}

// InvalidatePaint draws the next frame and keeps the layout; Invalidate redoes both.
func TestInvalidatePaintKeepsTheLayout(t *testing.T) {
	g, _ := newResizeTestGame(t, 1)
	g.OnDemand = true
	target := gpu.NewImage(g.Width, g.Height)
	t.Cleanup(target.Dispose)
	t.Cleanup(g.Close)
	g.GPUFrame = func() *gpu.Image { return target }
	g.Invalidate()
	g.Draw(nil)
	if !g.layoutReady || !g.frameValid {
		t.Fatalf("a drawn frame: layout %v, frame %v", g.layoutReady, g.frameValid)
	}
	paints := 0
	g.PaintPrepared = func(*fluidui.Renderer) { paints++ }
	g.Draw(nil)
	if paints != 0 {
		t.Fatal("an on-demand frame with nothing invalidated was drawn")
	}
	g.InvalidatePaint()
	if !g.layoutReady || g.frameValid {
		t.Fatalf("after InvalidatePaint: layout %v, frame %v", g.layoutReady, g.frameValid)
	}
	g.Draw(nil)
	if paints != 1 || !g.layoutReady || !g.frameValid {
		t.Fatalf("a paint-only frame: %d paints, layout %v, frame %v", paints, g.layoutReady, g.frameValid)
	}
	g.Invalidate()
	if g.layoutReady || g.frameValid {
		t.Fatal("Invalidate left the layout")
	}
	g.Draw(nil)
	if paints != 2 || !g.layoutReady {
		t.Fatalf("a full frame: %d paints, layout %v", paints, g.layoutReady)
	}
}
