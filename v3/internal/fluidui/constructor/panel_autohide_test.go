package constructor

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

var allStages = []stage{stageDesign, stageCode, stageTest, stageDeploy}

func TestAutoHideIsOffUntilAsked(t *testing.T) {
	e := consoleEditor(t)
	for _, stage := range allStages {
		e.ShowStage(stage)
		e.Tick()
		for _, panel := range e.panelIDs() {
			if e.Workspace.AutoHide(panel) {
				t.Fatalf("%s starts auto-hidden in %s", panel, stage)
			}
		}
	}
}

func TestAutoHideWorksOnEveryPanelInEveryStage(t *testing.T) {
	e := consoleEditor(t)
	layoutEditor(t, e, fluidui.Rect{W: 1280, H: 860})
	for _, name := range allStages {
		e.ShowStage(name)
		e.Tick()
		for _, panel := range stagePanels(e.stage) {
			if !slices.Contains(e.panelIDs(), panel) {
				continue
			}
			if err := e.Workspace.SetAutoHide(panel, true); err != nil {
				t.Fatalf("%s in %s: %v", panel, name, err)
			}
			e.Tick()
			if !e.Workspace.AutoHide(panel) {
				t.Fatalf("%s in %s did not take auto-hide", panel, name)
			}
			if err := e.Workspace.SetAutoHide(panel, false); err != nil {
				t.Fatal(err)
			}
			e.Tick()
		}
		// Everything hidden at once breaks nothing either.
		for _, panel := range stagePanels(e.stage) {
			if slices.Contains(e.panelIDs(), panel) {
				if err := e.Workspace.SetAutoHide(panel, true); err != nil {
					t.Fatal(err)
				}
			}
		}
		e.Tick()
		for _, panel := range stagePanels(e.stage) {
			if slices.Contains(e.panelIDs(), panel) {
				if err := e.Workspace.SetAutoHide(panel, false); err != nil {
					t.Fatal(err)
				}
			}
		}
		e.Tick()
	}
}

func TestAutoHideIsKeptForEachStage(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config", "panels.json")
	first := consoleEditor(t)
	first.KeepPanelLayout(path)
	first.ShowStage(stageDesign)
	first.Tick()
	if err := first.Workspace.SetAutoHide("inspector", true); err != nil {
		t.Fatal(err)
	}
	first.ShowStage(stageCode)
	first.Tick()
	if first.Workspace.AutoHide("inspector") {
		t.Fatal("auto-hide leaked into another stage")
	}
	first.ShowStage(stageDesign)
	first.Tick()
	if !first.Workspace.AutoHide("inspector") {
		t.Fatal("going back to the stage lost it")
	}
	reopened := consoleEditor(t)
	reopened.KeepPanelLayout(path)
	reopened.ShowStage(stageDesign)
	reopened.Tick()
	if !reopened.Workspace.AutoHide("inspector") {
		t.Fatal("a restart lost it")
	}
	if err := reopened.Workspace.Reset(); err != nil {
		t.Fatal(err)
	}
	if reopened.Workspace.AutoHide("inspector") {
		t.Fatal("Reset layout kept it")
	}
}

func TestCanvasRefitsWhenANeighbourHides(t *testing.T) {
	e := canvasEditor(t, fluidui.Rect{W: 1280, H: 860})
	e.fitCanvas()
	e.Tick()
	root := e.canvas.Root()
	width, view := root.Bounds.W, e.canvas.Viewport()
	if !e.canvasFitted {
		t.Fatal("the canvas starts fitted")
	}
	if err := e.Workspace.SetAutoHide("inspector", true); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	if root.Bounds.W <= width+200 {
		t.Fatalf("the canvas did not take the column: %v, was %v", root.Bounds.W, width)
	}
	if !e.canvasFitted || e.canvas.Viewport() == view {
		t.Fatalf("the fitted view did not refit: %+v, was %+v", e.canvas.Viewport(), view)
	}
	if err := e.Workspace.SetAutoHide("inspector", false); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	if root.Bounds.W != width {
		t.Fatalf("the canvas did not give the column back: %v, was %v", root.Bounds.W, width)
	}
}

func TestPanelKeepsItsContentSizeWhenHidden(t *testing.T) {
	e := canvasEditor(t, fluidui.Rect{W: 1280, H: 860})
	e.Tick()
	before, ok := e.Workspace.ContentBounds("inspector")
	if !ok {
		t.Fatal("no inspector")
	}
	if err := e.Workspace.SetAutoHide("inspector", true); err != nil {
		t.Fatal(err)
	}
	e.Tick()
	after, _ := e.Workspace.ContentBounds("inspector")
	if after.W != before.W || after.H != before.H {
		t.Fatalf("the Inspector would lay out again: %+v, was %+v", after, before)
	}
}
