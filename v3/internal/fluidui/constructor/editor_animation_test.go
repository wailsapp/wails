package constructor

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestCanvasSelectionTracksWorkspaceAnimationAfterTick(t *testing.T) {
	e := editorFixture(t)
	e.UI.Motion = fluidui.DefaultMotion()
	e.UI.ReducedMotion = false
	e.UI.StepEffects()
	before, _ := e.UI.Bounds("design:role")
	if err := e.Workspace.Zoom("canvas"); err != nil {
		t.Fatal(err)
	}
	changedPosition := false
	for _, now := range []float64{.02, .05, .1, .3} {
		// Match the host: application Tick observes the old animation frame,
		// then effects advance before drawing and pointer dispatch.
		e.UI.AnimationTime = now
		e.Tick()
		e.UI.StepEffects()
		target, _ := e.UI.Bounds("design:role")
		hit, _ := e.UI.Bounds("design-hit:role")
		want := e.canvasHitBounds("role")
		if hit != want {
			t.Fatalf("selection trails target at t=%v: target=%+v hit=%+v want=%+v", now, target, hit, want)
		}
		changedPosition = changedPosition || target.X != before.X
		if hit.W > 0 && hit.H > 0 {
			e.UI.PointerDown(hit.X+hit.W/2, hit.Y+hit.H/2)
			e.UI.PointerUp(hit.X+hit.W/2, hit.Y+hit.H/2)
			if e.Document.Selected != "role" {
				t.Fatalf("animated hit selected %q instead of role", e.Document.Selected)
			}
		}
	}
	if !changedPosition {
		t.Fatal("fixture did not exercise a moving workspace")
	}
}
