package main

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/fluidui/automation"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// splitBetweenPanels is the divider that runs across the window, above the Console.
func splitBetweenPanels(t *testing.T, state []fluidui.WidgetInfo) fluidui.WidgetInfo {
	t.Helper()
	for _, w := range state {
		if strings.HasSuffix(w.ID, "::split") && w.Bounds.W > w.Bounds.H && !w.Hidden {
			return w
		}
	}
	t.Fatal("no splitter across the window")
	return fluidui.WidgetInfo{}
}

// TestLiveDeploySplitterLeavesTheFormAlone holds the splitter under the Deploy panel and
// moves it in steps, looking at the form all the way. A splitter sits at the panel's edge,
// where a drag of something being carried scrolls what is out of sight.
func TestLiveDeploySplitterLeavesTheFormAlone(t *testing.T) {
	wails3 := liveWails3Path()
	if wails3 == "" {
		t.Skip("set FLUIDUI_CONSTRUCTOR_WAILS3 to an absolute wails3 binary path")
	}
	root := newLiveProject(t, wails3)
	for name, height := range map[string]string{"overflowing": "720", "fitting": "1000"} {
		t.Run(name, func(t *testing.T) {
			app := launchProject(t, filepath.Join(root, "views", "preferences.view.json"), "--wails3="+wails3, "--width=1200", "--height="+height)
			app.settled()
			app.showStage("deploy")
			state := app.settled()
			start := app.widget(state, "deploy:form").Bounds
			split := splitBetweenPanels(t, state).Bounds
			x, y := split.X+split.W/2, split.Y+split.H/2
			app.input(automation.InputEvent{Type: "move", X: x, Y: y}, automation.InputEvent{Type: "down", X: x, Y: y})
			for step := 1; step <= 8; step++ {
				y := y - float64(step*12)
				app.input(automation.InputEvent{Type: "move", X: x, Y: y, DurationMS: 60})
				time.Sleep(100 * time.Millisecond)
				if form := app.widget(app.inspect(), "deploy:form").Bounds; form != start {
					t.Fatalf("%d points into the drag the form moved from %+v to %+v", step*12, start, form)
				}
			}
			app.screenshot(name + "-mid-drag.png")
			app.input(automation.InputEvent{Type: "up", X: x, Y: y - 96})
			if form := app.widget(app.settled(), "deploy:form").Bounds; form != start {
				t.Fatalf("the drag ended with the form at %+v, from %+v", form, start)
			}
			app.screenshot(name + "-after.png")
		})
	}
}
