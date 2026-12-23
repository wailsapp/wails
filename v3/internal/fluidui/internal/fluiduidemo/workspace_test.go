package fluiduidemo

import (
	"bytes"
	"encoding/base64"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"math"
	"testing"
)

func TestWorkspaceNestingResizeAndRetainedInput(t *testing.T) {
	d, err := NewWorkspace(true)
	if err != nil {
		t.Fatal(err)
	}
	d.Workspace.AnimationDuration = 0
	initial, err := d.Workspace.SaveJSON()
	if err != nil {
		t.Fatal(err)
	}
	for _, size := range []fluidui.Rect{{W: 1536, H: 1024}, {W: 900, H: 680}, {W: 680, H: 420}, {W: 320, H: 240}, {W: 1536, H: 1024}} {
		if err = d.UI.Layout(size); err != nil {
			t.Fatal(err)
		}
		host, _ := d.UI.Bounds("fluidui-workspace")
		if host.X != 8 || host.Y != 56 {
			t.Fatalf("workspace lost top-left anchor: %+v", host)
		}
		g, err := d.Workspace.Geometry(host)
		if err != nil {
			t.Fatal(err)
		}
		if len(g.Groups) != 6 || len(g.Dividers) != 5 {
			t.Fatalf("missing nested groups: %+v", g)
		}
		for _, id := range g.Groups {
			b := g.Nodes[id]
			if b.W <= 0 || b.H <= 0 || math.IsNaN(b.W) || b.X < host.X || b.Y < host.Y || b.X+b.W > host.X+host.W+.01 || b.Y+b.H > host.Y+host.H+.01 {
				t.Fatalf("invalid group %s: %+v", id, b)
			}
		}
	}
	after, _ := d.Workspace.SaveJSON()
	if !bytes.Equal(initial, after) {
		t.Fatal("resize changed saved proportions")
	}
	if err = d.Workspace.Select("notes"); err != nil {
		t.Fatal(err)
	}
	if err = d.UI.Focus("workspace-notes"); err != nil {
		t.Fatal(err)
	}
	d.UI.TextInput("Retained edit. ")
	input, _ := d.UI.Lookup("workspace-notes")
	value := input.Text
	for _, edge := range []fluidui.DockEdge{fluidui.DockBottom, fluidui.DockRight, fluidui.DockCenter, fluidui.DockTop, fluidui.DockLeft} {
		if err = d.Workspace.Dock("notes", fluidui.DockTarget{Node: "inspector", Edge: edge, Index: -1}); err != nil {
			t.Fatal(err)
		}
		if err = d.UI.Layout(fluidui.Rect{W: 1536, H: 1024}); err != nil {
			t.Fatal(err)
		}
		current, _ := d.UI.Lookup("workspace-notes")
		if current != input || current.Text != value {
			t.Fatal("move replaced editor")
		}
	}
	if err = d.Workspace.RestoreJSON(initial); err != nil {
		t.Fatal(err)
	}
	if input.Text != value {
		t.Fatal("restoring layout reset document")
	}
}

func TestWorkspacePointerReorderAndNestedDock(t *testing.T) {
	d, err := NewWorkspace(true)
	if err != nil {
		t.Fatal(err)
	}
	d.Workspace.AnimationDuration = 0
	view := fluidui.Rect{W: 1440, H: 960}
	if err = d.UI.Layout(view); err != nil {
		t.Fatal(err)
	}
	tab := func(group, panel string) fluidui.Rect {
		b, ok := d.UI.Bounds("fluidui-workspace::group:" + base64.RawURLEncoding.EncodeToString([]byte(group)) + "::tab:" + panel)
		if !ok {
			t.Fatal("tab not found")
		}
		return b
	}
	source, target := tab("documents", "notes"), tab("documents", "composition")
	drag := func(source fluidui.Rect, x, y float64) {
		d.UI.PointerDown(source.X+source.W/2, source.Y+source.H/2)
		d.UI.PointerMove(x, y)
		d.UI.PointerUp(x, y)
	}
	drag(source, target.X+2, target.Y+target.H/2)
	var find func(*fluidui.DockNode, string) *fluidui.DockNode
	find = func(n *fluidui.DockNode, id string) *fluidui.DockNode {
		if n == nil || n.ID == id {
			return n
		}
		if f := find(n.First, id); f != nil {
			return f
		}
		return find(n.Second, id)
	}
	if find(d.Workspace.Layout().Root, "documents").Tabs[0] != "notes" {
		t.Fatal("pointer reorder did not update tab order")
	}
	source = tab("documents", "notes")
	host, _ := d.UI.Bounds("fluidui-workspace")
	g, _ := d.Workspace.Geometry(host)
	inspector := g.Nodes["inspector"]
	before, _ := d.Workspace.SaveJSON()
	d.UI.PointerDown(source.X+source.W/2, source.Y+source.H/2)
	d.UI.PointerMove(inspector.X+inspector.W/2, inspector.Y+inspector.H-10)
	d.UI.KeyDown(fluidui.KeyEscape, false)
	after, _ := d.Workspace.SaveJSON()
	if !bytes.Equal(before, after) {
		t.Fatal("cancel changed arrangement")
	}
	drag(source, inspector.X+inspector.W/2, inspector.Y+inspector.H-10)
	g, err = d.Workspace.Geometry(host)
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Groups) != 7 || len(g.Dividers) != 6 {
		t.Fatal("edge drop did not add nested split")
	}
}
