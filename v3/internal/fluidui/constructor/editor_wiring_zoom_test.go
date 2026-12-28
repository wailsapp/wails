package constructor

import (
	"math"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// TestTheGraphIsTheDesignsSizeInEveryFrameOfAZoom zooms with a look that eases what a
// layout moves. The graph is drawn at the canvas's zoom, so the design has to be at that
// zoom in the same frame, or the graph is bigger or smaller than it until it catches up.
func TestTheGraphIsTheDesignsSizeInEveryFrameOfAZoom(t *testing.T) {
	e, _, _ := wiringEditor(t)
	e.UI.Motion = fluidui.DefaultMotion()
	settleWiring(t, e)
	width, _ := e.canvasPage()
	for _, factor := range []float64{1.25, 1.25, .6} {
		e.canvas.ZoomBy(factor)
		for frame := 0; frame < 4; frame++ {
			e.Tick()
			if err := e.UI.Layout(e.bounds); err != nil {
				t.Fatal(err)
			}
			e.UI.AnimationTime += 1. / 60
			e.UI.StepEffects()
			page := editorBounds(t, e, e.canvasRoot)
			if zoom := e.canvas.Viewport().Zoom; math.Abs(page.W-float64(width)*zoom) > .5 {
				t.Fatalf("frame %d of a zoom to %.3f: the page is %.1f wide, which is a zoom of %.3f", frame, zoom, page.W, page.W/float64(width))
			}
		}
	}
}
