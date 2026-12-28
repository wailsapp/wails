package fluidui

import (
	"bytes"
	"math"
	"testing"
	"time"
)

func animatedDock(t *testing.T) (*DockWorkspace, *UI) {
	t.Helper()
	w, ui := mountedDockFixture(t)
	w.AnimationDuration = 180 * time.Millisecond
	return w, ui
}
func TestDockMotionInterpolatesAndSettlesAtEveryRefreshRate(t *testing.T) {
	for _, hz := range []int{30, 60, 120, 144, 240} {
		t.Run(time.Duration(hz).String(), func(t *testing.T) {
			w, ui := animatedDock(t)
			old := w.view.groups["documents"].Bounds
			if err := w.Dock("editor", DockTarget{Node: "tools", Edge: DockBottom}); err != nil {
				t.Fatal(err)
			}
			group := dockLocate(&w.layout, "editor").ID
			if got := w.view.groups[group].Bounds; got != old {
				t.Fatalf("new group jumped from source: got %+v want %+v", got, old)
			}
			saved, _ := w.SaveJSON()
			g, _ := w.Geometry(Rect{W: 1200, H: 800})
			target := g.Nodes[group]
			previous := old
			for i := 1; i <= int(math.Ceil(.18*float64(hz))); i++ {
				elapsed := time.Duration(float64(i) / float64(hz) * float64(time.Second))
				if !ui.Update(elapsed) {
					t.Fatal("animation did not request repaint")
				}
				b := w.view.groups[group].Bounds
				if math.Abs(target.X-b.X) > math.Abs(target.X-previous.X)+1e-8 {
					t.Fatal("animation reversed direction")
				}
				if !ui.pointVisible(w.view.panels["editor"].trigger, b.X+5, b.Y+10) {
					t.Fatal("visible animated tab lost hit-test clipping")
				}
				previous = b
			}
			if w.view.motion != nil || previous != target {
				t.Fatalf("animation did not settle exactly: %+v vs %+v", previous, target)
			}
			if ui.Update(time.Second) {
				t.Fatal("settled workspace kept requesting frames")
			}
			after, _ := w.SaveJSON()
			if !bytes.Equal(saved, after) {
				t.Fatal("animation mutated persisted layout")
			}
		})
	}
}
func TestDockMotionRetargetsWithoutJump(t *testing.T) {
	w, ui := animatedDock(t)
	if err := w.ToggleMaximize("documents"); err != nil {
		t.Fatal(err)
	}
	ui.Update(70 * time.Millisecond)
	before := w.view.groups["documents"].Bounds
	if err := w.ToggleMaximize("documents"); err != nil {
		t.Fatal(err)
	}
	if w.view.groups["documents"].Bounds != before {
		t.Fatal("interrupted animation jumped")
	}
	ui.Update(250 * time.Millisecond)
	g, _ := w.Geometry(Rect{W: 1200, H: 800})
	if w.view.groups["documents"].Bounds != g.Nodes["documents"] {
		t.Fatal("retarget failed to reach restored layout")
	}
}
func TestDockMotionResizeReducedMotionAndKeyboardAreImmediate(t *testing.T) {
	for _, mode := range []string{"window", "divider", "reduced", "ui-reduced", "disabled", "keyboard"} {
		t.Run(mode, func(t *testing.T) {
			w, ui := animatedDock(t)
			if err := w.ToggleMaximize("documents"); err != nil {
				t.Fatal(err)
			}
			ui.Update(50 * time.Millisecond)
			switch mode {
			case "window":
				if err := ui.Layout(Rect{W: 700, H: 450}); err != nil {
					t.Fatal(err)
				}
			case "divider":
				if err := w.ResizeSplit("root", .4); err != nil {
					t.Fatal(err)
				}
			case "reduced":
				w.ReducedMotion = true
				ui.Update(60 * time.Millisecond)
			case "ui-reduced":
				ui.ReducedMotion = true
				ui.Update(60 * time.Millisecond)
			case "disabled":
				w.AnimationDuration = 0
				ui.Update(60 * time.Millisecond)
			case "keyboard":
				if err := ui.Focus(w.view.panels["editor"].trigger.ID); err != nil {
					t.Fatal(err)
				}
				ui.KeyDown(KeyEscape, false)
			}
			if w.view.motion != nil {
				t.Fatal("immediate action retained animation")
			}
			g, _ := w.Geometry(Rect{W: w.view.root.Bounds.W, H: w.view.root.Bounds.H})
			if w.view.groups["documents"].Bounds != g.Nodes["documents"] {
				t.Fatal("immediate action retained stale bounds")
			}
		})
	}
}
func TestDockTabReorderAnimatesWithinGroup(t *testing.T) {
	w, ui := animatedDock(t)
	tab := w.view.panels["editor"].trigger
	original := tab.Bounds
	if err := w.Dock("editor", DockTarget{Node: "documents", Edge: DockCenter, Index: 1}); err != nil {
		t.Fatal(err)
	}
	if tab.Bounds != original {
		t.Fatal("tab jumped before animation")
	}
	ui.Update(90 * time.Millisecond)
	middle := tab.Bounds
	ui.Update(180 * time.Millisecond)
	end := tab.Bounds
	if !(original.X < middle.X && middle.X < end.X) {
		t.Fatalf("tab did not interpolate: %v %v %v", original, middle, end)
	}
}
func TestDockMotionRejectsInvalidUpdateWithoutLosingTrajectory(t *testing.T) {
	w, ui := animatedDock(t)
	if err := w.ToggleMaximize("documents"); err != nil {
		t.Fatal(err)
	}
	ui.Update(40 * time.Millisecond)
	motion, bounds := w.view.motion, w.view.groups["documents"].Bounds
	if err := w.RestoreJSON([]byte(`{"version":0}`)); err == nil {
		t.Fatal("accepted invalid layout")
	}
	if w.view.motion != motion || w.view.groups["documents"].Bounds != bounds {
		t.Fatal("rejected update disturbed motion")
	}
}

func TestDockDropTargetsFollowAnimatedPanels(t *testing.T) {
	w, ui := animatedDock(t)
	if err := w.Dock("editor", DockTarget{Node: "tools", Edge: DockBottom}); err != nil {
		t.Fatal(err)
	}
	ui.Update(45 * time.Millisecond)
	group := dockLocate(&w.layout, "editor").ID
	tab := w.view.panels["editor"].trigger
	b := ui.worldBounds(tab)
	target, valid := w.view.presentedDropTarget(ui.worldBounds(w.view.root), b.X+8, b.Y+12)
	if !valid || target.Node != group || target.Edge != DockCenter {
		t.Fatalf("animated tab targeted another panel: %+v", target)
	}
}

func TestDockMotionHonorsGlobalReducedMotionBeforeOperation(t *testing.T) {
	workspace, view := animatedDock(t)
	view.ReducedMotion = true
	if err := workspace.ToggleMaximize("documents"); err != nil {
		t.Fatal(err)
	}
	if workspace.view.motion != nil {
		t.Fatal("global reduced motion started dock animation")
	}
	geometry, _ := workspace.Geometry(Rect{W: workspace.view.root.Bounds.W, H: workspace.view.root.Bounds.H})
	if workspace.view.groups["documents"].Bounds != geometry.Nodes["documents"] {
		t.Fatal("reduced motion retained stale dock geometry")
	}
}
