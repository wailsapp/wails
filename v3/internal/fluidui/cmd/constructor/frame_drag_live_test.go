package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// The frame moves by its chrome, as a window does. The page in it is the design: a
// press there selects, and a drag from it leaves the frame where it is.
func TestLiveFrameMovesByItsChrome(t *testing.T) {
	directory := filepath.Join(t.TempDir(), "views")
	if err := os.Mkdir(directory, 0o755); err != nil {
		t.Fatal(err)
	}
	view := filepath.Join(directory, "notes.view.json")
	if err := os.WriteFile(view, fmt.Appendf(nil, liveQuickView, "borealis", "light"), 0o644); err != nil {
		t.Fatal(err)
	}
	app := launchProject(t, view, "--width=1440", "--height=900")
	page := app.widget(app.settled(), "design-hit:content").Bounds

	moved := func(from fluidui.Rect) (dx, dy float64) {
		t.Helper()
		start := from
		app.drag(fluidui.Rect{X: start.X, Y: start.Y, W: 1, H: 1}, start.X+70, start.Y+40)
		now := app.widget(app.settled(), "design-hit:content").Bounds
		dx, dy = now.X-page.X, now.Y-page.Y
		page = now
		return dx, dy
	}

	// Well inside the page, clear of the heading at its top.
	body := fluidui.Rect{X: page.X + page.W/2, Y: page.Y + page.H - 60}
	if dx, dy := moved(body); math.Abs(dx) > 1 || math.Abs(dy) > 1 {
		t.Errorf("a drag from the page moved the frame by %.1f, %.1f", dx, dy)
	}

	// The title bar, just above the page.
	chrome := fluidui.Rect{X: page.X + page.W/2, Y: page.Y - 12}
	if dx, dy := moved(chrome); math.Abs(dx-70) > 2 || math.Abs(dy-40) > 2 {
		t.Errorf("a drag from the chrome moved the frame by %.1f, %.1f, not 70, 40", dx, dy)
	}
}
