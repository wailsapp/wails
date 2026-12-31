package automation

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// TestThePointerIsAnArrowWithItsTipWhereEventsLand: the pointer is drawn as the
// familiar arrow, a shadow, an outline and a white face, with its tip exactly on the
// point the event went to, and a pointer that is still does not keep the app painting.
func TestThePointerIsAnArrowWithItsTipWhereEventsLand(t *testing.T) {
	gpu := &visualsGPU{}
	r, err := fluidui.NewGPURenderer(uihost.Key{}, 500, 400, 1, fluidui.NeutralDark(), gpu)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	var v InputVisuals
	v.Observe(InputEvent{Type: "move", X: 80, Y: 90}, 0)
	v.Draw(r, fluidui.Rect{W: 500, H: 400}, .2, false)
	if len(gpu.polygons) != 3 {
		t.Fatalf("the arrow is %d shapes, not a shadow, an outline and a face", len(gpu.polygons))
	}
	if outline := gpu.polygons[1]; outline[0] != ([2]float64{80, 90}) || len(outline) != len(cursorArrow) {
		t.Fatalf("the arrow's tip is at %v, not where the pointer is", outline[0])
	}
	v.Step(.2, false)
	if v.Step(.3, false) {
		t.Fatal("a pointer at rest keeps the app painting")
	}
}
