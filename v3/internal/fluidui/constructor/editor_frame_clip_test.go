package constructor

import (
	"math"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// The page is where the viewport says, whatever is around it and at any zoom, so that
// the frame painted from the same viewport fits it.
func TestThePageSitsInItsFrameAtEveryZoom(t *testing.T) {
	skipSlow(t)
	for _, platform := range []fluidui.FramePlatform{fluidui.FrameMacOS, fluidui.FrameWindows, fluidui.FrameLinux, fluidui.FrameIOS, fluidui.FrameAndroid, fluidui.FrameNone} {
		for _, zoom := range []float64{.25, .64, 1, 2} {
			e := canvasEditor(t, fluidui.Rect{W: 1024, H: 768})
			choosePlatform(e, platform)
			e.setCanvasZoom(zoom)
			_ = e.UI.Layout(e.bounds)
			view, _ := e.UI.Bounds(canvasScroll)
			page, ok := e.UI.Bounds(e.canvasRoot)
			if !ok {
				t.Fatal("no page")
			}
			at := e.canvas.Viewport()
			if math.Abs(page.X-(view.X+at.X)) > .01 || math.Abs(page.Y-(view.Y+at.Y)) > .01 {
				t.Fatalf("%q at %v: page %+v, viewport %+v in %+v", platform, zoom, page, at, view)
			}
		}
	}
}

func TestADesktopFrameGivesTheDesignItsCorners(t *testing.T) {
	for _, platform := range []fluidui.FramePlatform{fluidui.FrameMacOS, fluidui.FrameWindows, fluidui.FrameLinux} {
		e := canvasEditor(t, fluidui.Rect{W: 1024, H: 768})
		choosePlatform(e, platform)
		e.Tick()
		_ = e.UI.Layout(e.bounds)
		box, _ := e.UI.Lookup(canvasWindow)
		if !box.ClipContent || box.Surface == nil || box.Surface.Radius != e.canvasFrame().Outline(1).Radius {
			t.Fatalf("%s: %+v, content to %v", platform, box.Surface, e.canvasContentBottom())
		}
	}
}

// A device's page stops short of its corners, and there is nothing to round with no frame.
func TestOnlyADesktopFrameClips(t *testing.T) {
	for _, platform := range []fluidui.FramePlatform{fluidui.FrameIOS, fluidui.FrameAndroid, fluidui.FrameNone} {
		e := canvasEditor(t, fluidui.Rect{W: 1024, H: 768})
		choosePlatform(e, platform)
		e.Tick()
		_ = e.UI.Layout(e.bounds)
		if box, _ := e.UI.Lookup(canvasWindow); box.ClipContent || box.Surface != nil {
			t.Fatalf("%s: %+v", platform, box.Surface)
		}
	}
}

// What runs past the window stays on the canvas, where it can be reached.
func TestAPageThatRunsPastItsWindowIsNotClipped(t *testing.T) {
	e := canvasEditor(t, fluidui.Rect{W: 1024, H: 768})
	choosePlatform(e, fluidui.FrameMacOS)
	_, height := e.canvasPage()
	w := e.canvasNodes[e.canvasRoot]
	last := &fluidui.Widget{ID: "design:past", Parent: w.ID, Kind: fluidui.FlexKind, Flex: &fluidui.FlexStyle{Position: fluidui.Absolute, Top: fluidui.Px(float64(height) + 200), Width: fluidui.Px(10), Height: fluidui.Px(10)}}
	if err := e.UI.Add(last); err != nil {
		t.Fatal(err)
	}
	e.canvasNodes[last.ID] = last
	_ = e.UI.Layout(e.bounds)
	e.syncHits()
	if box, _ := e.UI.Lookup(canvasWindow); box.ClipContent {
		t.Fatalf("clipped with content to %v of %d", e.canvasContentBottom(), height)
	}
}
