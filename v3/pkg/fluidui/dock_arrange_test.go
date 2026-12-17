package fluidui

import (
	"reflect"
	"testing"
	"time"
)

func startLiveDockDrag(t *testing.T, w *DockWorkspace, ui *UI, source string, x, y float64) {
	t.Helper()
	b := ui.worldBounds(ui.byID[source])
	ui.PointerDown(b.X+b.W/2, b.Y+b.H/2)
	ui.PointerMove(x, y)
	if w.view.drag == nil || w.view.drag.candidate == nil {
		t.Fatal("drag did not stage a candidate")
	}
	// Native rendering captures the GPU texture before enabling rearrangement.
	w.view.ghost.ready = true
	ui.Update(0)
	ui.Update(200 * time.Millisecond)
}

func TestDockLiveArrangementIsReversibleAndStable(t *testing.T) {
	for _, finish := range []string{"drop", "escape", "outside", "focus-loss", "model-edit"} {
		t.Run(finish, func(t *testing.T) {
			w, ui := animatedDock(t)
			initial := w.Layout()
			editor := ui.byID["editor-text"]
			before := w.view.groups["terminal"].Bounds
			x, y := before.X+10, before.Y+before.H/2
			startLiveDockDrag(t, w, ui, w.view.panels["editor"].trigger.ID, x, y)
			candidate := *w.view.drag.candidate
			if w.view.groups["terminal"].Bounds == before {
				t.Fatal("surrounding panel did not make room before release")
			}
			if !reflect.DeepEqual(initial, w.Layout()) {
				t.Fatal("hover changed the saved layout")
			}
			staged := w.view.drag.candidate
			for i := 0; i < 10; i++ {
				ui.PointerMove(x, y)
			}
			if w.view.drag.candidate != staged || w.view.motion != nil {
				t.Fatal("stationary pointer restarted or changed the arrangement")
			}
			want := initial
			switch finish {
			case "drop":
				ui.PointerUp(x, y)
				want = candidate
			case "escape":
				ui.KeyDown(KeyEscape, false)
			case "outside":
				ui.PointerMove(-30, -30)
				ui.PointerUp(-30, -30)
			case "focus-loss":
				ui.CancelPointer()
			case "model-edit":
				if err := w.ResizeSplit("root", .3); err != nil {
					t.Fatal(err)
				}
				want.Root.Ratio = .3
			}
			ui.Update(400 * time.Millisecond)
			if !reflect.DeepEqual(want, w.Layout()) || w.view.arrangement != nil || ui.drag != nil {
				t.Fatal("drag did not finish with the expected layout and cleared capture")
			}
			geometry, _ := w.Geometry(Rect{W: 1200, H: 800})
			for id, root := range w.view.groups {
				if b, ok := geometry.Nodes[id]; ok && root.Bounds != b {
					t.Fatalf("%s did not settle at the final layout", id)
				}
			}
			if ui.byID["editor-text"] != editor || editor.Text != "retained" {
				t.Fatal("preview replaced or changed retained editor content")
			}
		})
	}
}

func TestDockLiveWholeGroupMergeKeepsCapture(t *testing.T) {
	w, ui := animatedDock(t)
	source := w.view.panels["console"].trigger.ID
	target := w.view.groups["documents"].Bounds
	x, y := target.X+target.W/2, target.Y+target.H/2
	startLiveDockDrag(t, w, ui, source, x, y)
	root := w.view.groups["terminal"]
	if root.Opacity == nil || *root.Opacity != 0 || !ui.available(ui.byID[source]) {
		t.Fatal("vacated group should be invisible while preserving input capture")
	}
	ui.PointerMove(x+2, y)
	if w.view.drag == nil {
		t.Fatal("preview cancelled its own source")
	}
	ui.PointerUp(x+2, y)
	if dockLocate(&w.layout, "console").ID != "documents" {
		t.Fatal("group did not merge at the previewed destination")
	}
}

func TestDockLiveTabReorderMakesGapAndCancels(t *testing.T) {
	w, ui := animatedDock(t)
	editor, preview := w.view.panels["editor"].trigger, w.view.panels["preview"].trigger
	initial := preview.Bounds
	b := ui.worldBounds(preview)
	startLiveDockDrag(t, w, ui, editor.ID, b.X+b.W-5, b.Y+b.H/2)
	if preview.Bounds.X >= initial.X {
		t.Fatal("neighbouring tab did not move into the vacated slot")
	}
	ui.KeyDown(KeyEscape, false)
	ui.Update(400 * time.Millisecond)
	if preview.Bounds != initial || editor.Opacity != nil {
		t.Fatal("cancel did not restore tabs and source visibility")
	}
}

// A card paints its source's header, so the layout pass that follows the source
// leaving its slot must not take the menu off the end of it.
func TestDockCardKeepsItsHeaderControlsInPlace(t *testing.T) {
	w, ui := animatedDock(t)
	menu := ui.byID[w.view.controlID("terminal", "menu")]
	home := menu.Bounds
	target := w.view.groups["tools"].Bounds
	startLiveDockDrag(t, w, ui, w.view.panels["console"].trigger.ID, target.X+target.W-20, target.Y+target.H/2)
	if err := ui.Layout(Rect{W: 1200, H: 800}); err != nil {
		t.Fatal(err)
	}
	if root := w.view.groups["terminal"]; root.Opacity == nil || *root.Opacity != 0 {
		t.Fatal("the source did not leave its slot")
	}
	if menu.Bounds != home {
		t.Fatalf("the menu moved in the card's header: %+v, then %+v", home, menu.Bounds)
	}
}

func TestDockDragSourceLeavesItsSlotAndLandsInTheNewOne(t *testing.T) {
	for _, panel := range []string{"console", "editor"} {
		t.Run(panel, func(t *testing.T) {
			w, ui := animatedDock(t)
			source := dockLocate(&w.layout, panel).ID
			target := w.view.groups["tools"].Bounds
			x, y := target.X+target.W-20, target.Y+target.H/2
			startLiveDockDrag(t, w, ui, w.view.panels[panel].trigger.ID, x, y)
			if panel == "console" {
				root := w.view.groups[source]
				if root.Opacity == nil || *root.Opacity != 0 {
					t.Fatal("entire dragged group is painted at its proposed destination")
				}
			}
			landing := w.view.preview
			ui.PointerUp(x, y)
			group := dockLocate(&w.layout, panel).ID
			if got := ui.worldBounds(w.view.groups[group]); got != landing {
				t.Fatalf("dropped panel flies from %+v instead of appearing at %+v", got, landing)
			}
			ui.Update(250 * time.Millisecond)
			if got := ui.worldBounds(w.view.groups[group]); got != landing {
				t.Fatal("dropped panel moved away from its outline")
			}
		})
	}
}

func TestDockRightTitlebarEdgeMakesRoomInsteadOfMerging(t *testing.T) {
	w, err := NewDockWorkspace([]DockPanel{{ID: "left"}, {ID: "right"}}, DockLayout{Version: 1,
		Root: &DockNode{ID: "row", Axis: DockHorizontal, Ratio: .5,
			First:  &DockNode{ID: "left-group", Tabs: []string{"left"}, Active: "left"},
			Second: &DockNode{ID: "right-group", Tabs: []string{"right"}, Active: "right"}}})
	if err != nil {
		t.Fatal(err)
	}
	ui := NewUI()
	if err := w.Mount(ui, DockMountOptions{ID: "workspace"}); err != nil {
		t.Fatal(err)
	}
	if err := ui.Layout(Rect{W: 800, H: 400}); err != nil {
		t.Fatal(err)
	}
	before := w.view.groups["right-group"].Bounds
	x, y := before.X+before.W-20, before.Y+18
	startLiveDockDrag(t, w, ui, w.view.panels["left"].trigger.ID, x, y)
	after := w.view.groups["right-group"].Bounds
	if after.X+after.W >= before.X+before.W {
		t.Fatalf("right side stayed anchored: before %+v after %+v target %+v", before, after, w.view.arrangement.target)
	}
	if after.X+after.W > w.view.preview.X {
		t.Fatal("right panel overlaps the outlined destination")
	}
	ui.PointerUp(x, y)
	if dockLocate(&w.layout, "left").ID == dockLocate(&w.layout, "right").ID {
		t.Fatal("right-edge drop merged tabs instead of splitting")
	}
}
