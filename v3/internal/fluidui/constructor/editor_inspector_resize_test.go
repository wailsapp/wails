package constructor

import (
	"math"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// TestTheInspectorTabsFitThePanelInTheFrameThatResizesIt resizes the window with a look
// that eases what a layout moves. The tab strip is across the panel's width in that same
// frame, not a frame later and then sliding there.
func TestTheInspectorTabsFitThePanelInTheFrameThatResizesIt(t *testing.T) {
	e := editorFixture(t)
	e.UI.Motion = fluidui.DefaultMotion()
	if err := e.Layout(fluidui.Rect{W: 1400, H: 800}); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	if err := e.UI.Layout(e.bounds); err != nil {
		t.Fatal(err)
	}
	before := e.panelWidth("inspector")
	for _, width := range []float64{1000, 1250, 900} {
		if err := e.Layout(fluidui.Rect{W: width, H: 800}); err != nil {
			t.Fatal(err)
		}
		e.UI.AnimationTime += 1. / 60
		e.UI.StepEffects()
		first := editorBounds(t, e, "inspector:tab:Properties")
		last := editorBounds(t, e, "inspector:tab:History")
		track := editorBounds(t, e, inspectorTabHighlight)
		if math.Abs(first.X-track.X) > .5 || math.Abs(last.X+last.W-(track.X+track.W)) > .5 {
			t.Fatalf("at %v wide the tabs run %v to %v on a track %v to %v", width, first.X, last.X+last.W, track.X, track.X+track.W)
		}
		if want := e.panelWidth("inspector"); math.Abs(track.W-want) > .5 {
			t.Fatalf("at %v wide the strip is %v across a panel that has %v", width, track.W, want)
		}
	}
	if e.panelWidth("inspector") == before {
		t.Fatal("the Inspector kept its width as the window changed")
	}
}
