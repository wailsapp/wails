package stage

import (
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestTooltipDelayInvalidatesRetainedFrame(t *testing.T) {
	g, _ := newResizeTestGame(t, 1)
	g.UI.TooltipTiming.OpenDelay = 100 * time.Millisecond
	if err := g.UI.AddTree(fluidui.NewButton("Help", fluidui.ButtonProps{}).ID("help").WithBounds(fluidui.Rect{W: 100, H: 36}).WithTooltip("Tooltip")); err != nil {
		t.Fatal(err)
	}
	g.UI.PointerMove(10, 10)
	g.OnDemand, g.frameValid = true, true
	g.animationStart = time.Now().Add(-150 * time.Millisecond)
	g.FrameLimit, g.frames, g.clipboardBound = 1, 1, true
	if err := g.Update(); err != gpu.Termination {
		t.Fatal(err)
	}
	if !g.needsRasterize() {
		t.Fatal("elapsed tooltip timer did not invalidate retained native frame")
	}
}
