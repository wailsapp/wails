package fluidui

import (
	"bytes"
	"math"
	"testing"
)

func TestDockGeometryFitsNarrowViewportsAndRestoresRatios(t *testing.T) {
	w := dockFixture(t)
	saved, _ := w.SaveJSON()
	for _, size := range []Rect{{W: 1200, H: 800}, {X: 30, Y: 40, W: 360, H: 240}, {W: 1, H: 1}} {
		g, err := w.Geometry(size)
		if err != nil {
			t.Fatal(err)
		}
		for id, b := range g.Nodes {
			if b.W < 0 || b.H < 0 || b.X < size.X || b.Y < size.Y || b.X+b.W > size.X+size.W+1e-7 || b.Y+b.H > size.Y+size.H+1e-7 {
				t.Fatalf("node %s escapes viewport: %+v in %+v", id, b, size)
			}
		}
	}
	got, _ := w.SaveJSON()
	if !bytes.Equal(saved, got) {
		t.Fatal("resize changed stored proportions")
	}
	if err := w.Frame("work"); err != nil {
		t.Fatal(err)
	}
	g, _ := w.Geometry(Rect{W: 1000, H: 600})
	if _, present := g.Nodes["tools"]; present || g.Nodes["work"].W != 1000 {
		t.Fatal("nested framing did not fill viewport")
	}
}

func TestDockGeometryExtremeMinimaStayFinite(t *testing.T) {
	w := dockFixture(t)
	for id, panel := range w.panels {
		panel.MinWidth, panel.MinHeight = math.MaxFloat64, math.MaxFloat64
		w.panels[id] = panel
	}
	g, err := w.Geometry(Rect{W: 400, H: 300})
	if err != nil {
		t.Fatal(err)
	}
	for _, b := range g.Nodes {
		if !finite(b.X+b.W) || !finite(b.Y+b.H) || b.W < 0 || b.H < 0 {
			t.Fatalf("invalid bounds with extreme minimum: %+v", b)
		}
	}
	if _, err := w.Geometry(Rect{X: math.MaxFloat64, W: math.MaxFloat64, H: 300}); err == nil {
		t.Fatal("overflowing viewport accepted")
	}
}

func TestDockTargetsFloatPrecedenceEdgesAndOutside(t *testing.T) {
	w := dockFixture(t)
	viewport := Rect{X: 20, Y: 30, W: 1000, H: 600}
	if target, _, ok := w.DropTarget(viewport, 21, 300); !ok || target.Edge != DockLeft || target.Node != "root" {
		t.Fatalf("outer edge target: %+v %v", target, ok)
	}
	if _, _, ok := w.DropTarget(viewport, 0, 0); ok {
		t.Fatal("outside target accepted")
	}
	if err := w.Float("editor", Rect{W: .5, H: .5}); err != nil {
		t.Fatal(err)
	}
	id := w.layout.Floating[0].Group.ID
	if target, _, ok := w.DropTarget(viewport, 21, 100); !ok || target.Node != id || target.Edge != DockCenter {
		t.Fatalf("float failed to win over workspace edge: %+v", target)
	}
}

func TestDockDragPreviewCancelCommitAndStaleModel(t *testing.T) {
	w := dockFixture(t)
	saved, _ := w.SaveJSON()
	events := 0
	w.OnEvent = func(DockEvent) { events++ }
	drag, err := w.BeginTabDrag("editor")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := drag.PreviewDrop(Rect{W: 1000, H: 600}, 100, 200); err != nil {
		t.Fatal(err)
	}
	if preview, ok := drag.Preview(); !ok || dockLocate(&preview, "editor").ID != "tools" {
		t.Fatal("preview did not stage tab transfer")
	}
	got, _ := w.SaveJSON()
	if !bytes.Equal(got, saved) || events != 0 {
		t.Fatal("preview mutated live state")
	}
	drag.Cancel()
	if err := drag.Commit(); err == nil {
		t.Fatal("cancelled drag committed")
	}
	drag, _ = w.BeginTabDrag("editor")
	if err := drag.PreviewFloat(Rect{W: .5, H: .5}); err != nil {
		t.Fatal(err)
	}
	if err := drag.Commit(); err != nil || len(w.layout.Floating) != 1 || events != 1 {
		t.Fatalf("commit: %v events=%d", err, events)
	}
	drag, _ = w.BeginGroupDrag(w.layout.Floating[0].Group.ID)
	if err := drag.PreviewFloat(Rect{X: .1, Y: .1, W: .5, H: .5}); err != nil {
		t.Fatal(err)
	}
	if err := w.Select("files"); err != nil {
		t.Fatal(err)
	}
	if err := drag.Commit(); err == nil {
		t.Fatal("stale drag overwrote a later edit")
	}
	if w.layout.Floating[0].Bounds.X != 0 {
		t.Fatal("stale drag moved floating window")
	}
}

func TestDockDragOutsideClearsPreviousCandidate(t *testing.T) {
	w := dockFixture(t)
	drag, _ := w.BeginTabDrag("editor")
	if err := drag.PreviewFloat(Rect{W: .5, H: .5}); err != nil {
		t.Fatal(err)
	}
	if _, err := drag.PreviewDrop(Rect{W: 1000, H: 600}, -10, -10); err == nil {
		t.Fatal("outside preview accepted")
	}
	if err := drag.Commit(); err == nil || len(w.layout.Floating) != 0 {
		t.Fatal("outside release used old candidate")
	}
}
