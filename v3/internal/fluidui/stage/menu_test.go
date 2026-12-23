package stage

import (
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func TestMenuClockChangesInvalidateCachedFrame(t *testing.T) {
	for _, change := range []string{"hover", "hidden", "unchanged"} {
		t.Run(change, func(t *testing.T) {
			g, _ := newResizeTestGame(t, 1)
			target := &fluidui.Widget{ID: "context", Kind: fluidui.ContextMenuKind, Bounds: fluidui.Rect{W: 100, H: 100}, Options: []fluidui.SelectOption{
				{Value: "more", Label: "More", Children: []fluidui.SelectOption{{Value: "open", Label: "Open"}}},
			}}
			if err := g.UI.Add(target); err != nil {
				t.Fatal(err)
			}
			if err := g.UI.OpenContextMenu(target.ID, 10, 10); err != nil {
				t.Fatal(err)
			}
			switch change {
			case "hover":
				g.UI.PointerMove(20, 26)
			case "hidden":
				target.Hidden = true
			}
			g.OnDemand = true
			g.frameValid = true
			g.animationStart = time.Now().Add(-200 * time.Millisecond)
			// Exit after clock processing, before any native focus/input calls.
			g.FrameLimit, g.frames, g.clipboardBound = 1, 1, true
			if err := g.Update(); err != gpu.Termination {
				t.Fatalf("Update: %v", err)
			}
			if got, want := g.needsRasterize(), change != "unchanged"; got != want {
				t.Fatalf("menu %s: repaint = %v, want %v", change, got, want)
			}
		})
	}
}
