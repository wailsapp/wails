package stage

import (
	"fmt"
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// An inactive window still scrolls under the pointer, as every desktop app does:
// native scroll events are delivered only to the window they happened over.
func TestNativeScrollReachesAnUnfocusedWindow(t *testing.T) {
	view := fluidui.NewUI()
	var rows []fluidui.Element
	for i := range 40 {
		rows = append(rows, fluidui.Text("row").ID(fmt.Sprintf("row-%d", i)).Height(fluidui.Px(30)).NoShrink())
	}
	if err := view.AddTree(fluidui.ScrollArea(fluidui.FlexColumn(rows...).ID("rows")).ID("list").Size(300, 200)); err != nil {
		t.Fatal(err)
	}
	if err := view.Layout(fluidui.Rect{W: 300, H: 200}); err != nil {
		t.Fatal(err)
	}
	g := &Stage{UI: view, Width: 300, Height: 200}
	gesture := []gpu.ScrollEvent{
		{Precise: true, Phase: 1},              // began
		{DeltaY: -40, Precise: true, Phase: 4}, // changed
		{DeltaY: -40, Precise: true, Phase: 4}, // changed
		{Precise: true, Phase: 8},              // ended
	}
	if !g.dispatchScroll(gesture, 0, 0, 100, 100, false, false) {
		t.Fatal("native scroll events were dropped while unfocused")
	}
	for range 60 {
		view.StepScroll(1.0 / 60)
	}
	if state, err := view.ScrollState("list"); err != nil || state.Offset.Y <= 0 {
		t.Fatalf("the list did not scroll: %+v", state)
	}
	// A bare wheel delta has no position of its own, so it still needs focus.
	if g.dispatchScroll(nil, 0, -1, 100, 100, false, false) {
		t.Fatal("a wheel tick was taken while unfocused")
	}
}
