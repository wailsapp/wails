package stage

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// A demand-driven game with a Paint callback used to repaint for ever under a
// focused window: Paint forces a layout, the layout refreshes the pointer, and that
// invalidates the frame Paint has just drawn.
func TestDemandDrivenPaintSettles(t *testing.T) {
	g, _ := newResizeTestGame(t, 1)
	target := gpu.NewImage(320, 240)
	t.Cleanup(target.Dispose)
	g.GPUFrame = func() *gpu.Image { return target }
	g.PaintOnDemand = true
	g.Paint = func(*fluidui.Renderer) {}
	g.updatePointer(20, 20)
	g.noteInput(20, 20, false, false)
	g.Invalidate()
	if err := g.renderFrame(); err != nil {
		t.Fatal(err)
	}
	g.updatePointer(20, 20)
	g.noteInput(20, 20, false, false)
	if err := g.renderFrame(); err != nil { // the frame the pointer refresh asked for
		t.Fatal(err)
	}
	g.updatePointer(20, 20)
	g.noteInput(20, 20, false, false)
	if g.needsRasterize() {
		t.Fatal("a stationary pointer keeps repainting a demand-driven Paint game")
	}
}

func TestFramePendingIgnoresPaintUnlessContinuous(t *testing.T) {
	g, _ := newResizeTestGame(t, 1)
	g.PaintPrepared = func(*fluidui.Renderer) {}
	g.PaintOnDemand = true
	if g.FramePending() {
		t.Fatal("a settled demand-driven game with a paint callback is still pending")
	}
	g.PaintOnDemand = false
	if !g.FramePending() {
		t.Fatal("a continuous game with a paint callback must keep advancing")
	}
}
