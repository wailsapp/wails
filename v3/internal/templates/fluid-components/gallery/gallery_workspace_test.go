package gallery

import (
	"bytes"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func galleryWorkspaceDemo(t *testing.T) *Demo {
	t.Helper()
	d := &Demo{UI: fluidui.NewUI(), message: &fluidui.Widget{}}
	d.UI.SetSkin(look.Skin)
	d.UI.ReducedMotion = true
	d.UI.MeasureWidget = func(w *fluidui.Widget) (float64, float64) { return float64(len(w.Text))*7 + 24, 32 }
	if err := d.UI.AddTree(d.workspaceSection()); err != nil {
		t.Fatal(err)
	}
	if err := d.addGalleryWorkspace(); err != nil {
		t.Fatal(err)
	}
	if err := d.UI.Layout(fluidui.Rect{W: 760, H: 440}); err != nil {
		t.Fatal(err)
	}
	return d
}

func TestGalleryWorkspaceRetainsEditsThroughMovesAndLayoutActions(t *testing.T) {
	d := galleryWorkspaceDemo(t)
	activate := func(id string) {
		t.Helper()
		if err := d.UI.Focus(id); err != nil {
			t.Fatal(err)
		}
		d.UI.KeyDown(fluidui.KeyEnter, false)
	}
	initial, err := d.Workspace.SaveJSON()
	if err != nil {
		t.Fatal(err)
	}
	if err := d.UI.Focus("gallery-workspace-notes"); err != nil {
		t.Fatal(err)
	}
	d.UI.TextInput("Edited in the gallery. ")
	editor, _ := d.UI.Lookup("gallery-workspace-notes")
	edited := editor.Text
	if err := d.Workspace.Dock("gallery-notes", fluidui.DockTarget{Node: "gallery-inspector", Edge: fluidui.DockCenter, Index: -1}); err != nil {
		t.Fatal(err)
	}
	activate("gallery-workspace-remember")
	remembered, err := d.Workspace.SaveJSON()
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(initial, remembered) {
		t.Fatal("moving Notes did not change the arrangement")
	}
	if err := d.Workspace.Close("gallery-notes"); err != nil {
		t.Fatal(err)
	}
	if len(d.Workspace.Layout().Hidden) != 1 {
		t.Fatal("closing Notes did not hide its panel")
	}
	activate("gallery-workspace-reopen")
	if len(d.Workspace.Layout().Hidden) != 0 {
		t.Fatal("Reopen left Notes hidden")
	}
	activate("gallery-workspace-reset")
	reset, err := d.Workspace.SaveJSON()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(initial, reset) {
		t.Fatal("Reset did not restore the initial layout")
	}
	activate("gallery-workspace-restore")
	restored, err := d.Workspace.SaveJSON()
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(remembered, restored) {
		t.Fatal("Restore did not use the remembered layout")
	}
	current, _ := d.UI.Lookup(editor.ID)
	if current != editor || current.Text != edited {
		t.Fatal("workspace actions replaced the editor or lost its text")
	}
}

func TestGalleryWorkspaceFitsNarrowGalleryAndResizesSplit(t *testing.T) {
	d := galleryWorkspaceDemo(t)
	// At a 680px application width, navigation and the board's padding leave
	// 460px for a gallery section.
	for _, width := range []float64{760, 680 - gallerySidebarWidth - 2*galleryBoardPadding, 1000} {
		if err := d.UI.Layout(fluidui.Rect{W: width, H: 440}); err != nil {
			t.Fatal(err)
		}
		host, ok := d.UI.Bounds("gallery-workspace")
		if !ok || host.W <= 0 || host.H < 200 {
			t.Fatalf("workspace has no usable area at width %.0f: %+v", width, host)
		}
		geometry, err := d.Workspace.Geometry(host)
		if err != nil {
			t.Fatal(err)
		}
		if len(geometry.Groups) != 2 || len(geometry.Dividers) != 1 {
			t.Fatalf("workspace lost its split: %+v", geometry)
		}
		for _, id := range geometry.Groups {
			bounds := geometry.Nodes[id]
			if bounds.W < 150 || bounds.X < host.X || bounds.X+bounds.W > host.X+host.W+.01 {
				t.Fatalf("group %s does not fit at width %.0f: %+v in %+v", id, width, bounds, host)
			}
		}
		for _, id := range []string{"gallery-workspace-remember", "gallery-workspace-restore", "gallery-workspace-reset", "gallery-workspace-reopen"} {
			bounds, ok := d.UI.Bounds(id)
			if !ok || bounds.W <= 0 || bounds.X < 0 || bounds.X+bounds.W > width+.01 {
				t.Fatalf("action %s does not fit at width %.0f: %+v", id, width, bounds)
			}
		}
	}
	if err := d.Workspace.ResizeSplit("gallery-workspace-split", .5); err != nil {
		t.Fatal(err)
	}
	if d.Workspace.Layout().Root.Ratio != .5 {
		t.Fatal("workspace divider did not resize")
	}
}
