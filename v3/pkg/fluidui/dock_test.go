package fluidui

import (
	"bytes"
	"math"
	"reflect"
	"testing"
)

func dockFixture(t *testing.T) *DockWorkspace {
	t.Helper()
	w, err := NewDockWorkspace([]DockPanel{
		{ID: "editor", Content: idInput("editor-text").Value("retained")},
		{ID: "preview"}, {ID: "files", Unclosable: true}, {ID: "console"},
	}, DockLayout{Version: 1, Root: &DockNode{ID: "root", Axis: DockHorizontal, Ratio: .25,
		First: &DockNode{ID: "tools", Tabs: []string{"files"}, Active: "files"},
		Second: &DockNode{ID: "work", Axis: DockVertical, Ratio: .7,
			First:  &DockNode{ID: "documents", Tabs: []string{"editor", "preview"}, Active: "editor"},
			Second: &DockNode{ID: "terminal", Tabs: []string{"console"}, Active: "console"}}}})
	if err != nil {
		t.Fatal(err)
	}
	return w
}

func TestDockMovesPreserveIdentityAndNormalize(t *testing.T) {
	w := dockFixture(t)
	content := w.panels["editor"].Content.Widget
	if err := w.Dock("editor", DockTarget{Node: "documents", Edge: DockCenter, Index: 1}); err != nil {
		t.Fatal(err)
	}
	if got := dockFind(w.layout.Root, "documents").Tabs; !reflect.DeepEqual(got, []string{"preview", "editor"}) {
		t.Fatalf("reorder: %v", got)
	}
	if err := w.Dock("editor", DockTarget{Node: "tools", Edge: DockCenter, Index: -1}); err != nil {
		t.Fatal(err)
	}
	if err := w.DockGroup("terminal", DockTarget{Node: "tools", Edge: DockBottom}); err != nil {
		t.Fatal(err)
	}
	if dockFind(w.layout.Root, "work") != nil {
		t.Fatal("unary split survived")
	}
	if w.panels["editor"].Content.Widget != content || content.Text != "retained" {
		t.Fatal("content replaced during moves")
	}
	if err := w.validate(w.layout); err != nil {
		t.Fatal(err)
	}
}

func TestDockFloatHideReopenAndRedock(t *testing.T) {
	w := dockFixture(t)
	bounds := Rect{X: .1, Y: .15, W: .5, H: .4}
	if err := w.Float("editor", bounds); err != nil {
		t.Fatal(err)
	}
	id := w.layout.Floating[0].Group.ID
	if err := w.Dock("preview", DockTarget{Node: id, Edge: DockCenter, Index: -1}); err != nil {
		t.Fatal(err)
	}
	if err := w.Close("editor"); err != nil {
		t.Fatal(err)
	}
	if err := w.Reopen("editor"); err != nil {
		t.Fatal(err)
	}
	if got := w.layout.Floating[0]; got.Bounds != bounds || !reflect.DeepEqual(got.Group.Tabs, []string{"editor", "preview"}) {
		t.Fatalf("floating reopen: %+v", got)
	}
	if err := w.DockGroup(id, DockTarget{Node: "tools", Edge: DockRight}); err != nil {
		t.Fatal(err)
	}
	if len(w.layout.Floating) != 0 || dockFind(w.layout.Root, id) == nil {
		t.Fatal("group failed to redock")
	}
	if err := w.Close("files"); err == nil {
		t.Fatal("closed protected panel")
	}
}

func TestDockHideReopensBesideSurvivingSibling(t *testing.T) {
	w := dockFixture(t)
	if err := w.Hide("files"); err != nil {
		t.Fatal(err)
	}
	if err := w.Reopen("files"); err != nil {
		t.Fatal(err)
	}
	if w.layout.Root.Axis != DockHorizontal || w.layout.Root.First.Active != "files" || w.layout.Root.Second.ID != "work" {
		t.Fatalf("wrong reopened topology: %+v", w.layout.Root)
	}
}

func TestDockNestedFramingAndMaximizeRestore(t *testing.T) {
	w := dockFixture(t)
	if err := w.Frame("work"); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		if err := w.ToggleMaximize("documents"); err != nil {
			t.Fatal(err)
		}
	}
	if w.layout.Frame != "work" {
		t.Fatal("maximise lost prior nested framing")
	}
	if err := w.Frame("documents"); err != nil {
		t.Fatal(err)
	}
	if err := w.StepOut(); err != nil || w.layout.Frame != "work" {
		t.Fatalf("step out: %s %v", w.layout.Frame, err)
	}
	if err := w.Select("files"); err != nil || w.layout.Frame != "" {
		t.Fatalf("selection did not widen framing: %v", err)
	}
	if err := w.Float("editor", Rect{W: .5, H: .5}); err != nil {
		t.Fatal(err)
	}
	if err := w.Frame(w.layout.Floating[0].Group.ID); err == nil {
		t.Fatal("floating group became a camera target")
	}
}

func TestDockPersistenceCopiesAndRejectsAtomically(t *testing.T) {
	w := dockFixture(t)
	events := 0
	w.OnEvent = func(event DockEvent) {
		events++
		event.Layout.Root.ID = "mutated-event"
	}
	saved, err := w.SaveJSON()
	if err != nil {
		t.Fatal(err)
	}
	for _, data := range [][]byte{
		[]byte(`{"version":2}`), append(append([]byte(nil), saved...), []byte(` {}`)...),
		bytes.Replace(saved, []byte(`"version": 1`), []byte(`"version": 1, "typo": true`), 1),
		bytes.Replace(saved, []byte(`"files"`), []byte(`"unknown"`), 1),
		bytes.Repeat([]byte(" "), (1<<20)+1),
	} {
		if err := w.RestoreJSON(data); err == nil {
			t.Fatal("invalid document accepted")
		}
		got, _ := w.SaveJSON()
		if !bytes.Equal(saved, got) || events != 0 {
			t.Fatal("failed restore changed live state or notified")
		}
	}
	copy := w.Layout()
	copy.Root.Second.First.Tabs[0] = "mutated-copy"
	if err := w.RestoreJSON(saved); err != nil || events != 1 || w.layout.Root.ID != "root" {
		t.Fatalf("restore or event ownership: %v", err)
	}
}

func TestDockRejectsCyclesAndInvalidTopology(t *testing.T) {
	w := dockFixture(t)
	cases := []func(*DockLayout){
		func(l *DockLayout) { l.Root.First = l.Root },
		func(l *DockLayout) { l.Root.Second.ID = l.Root.ID },
		func(l *DockLayout) { l.Root.Ratio = math.NaN() },
		func(l *DockLayout) { l.Root.Second.First.Tabs[0] = "files" },
		func(l *DockLayout) { l.Root.Second.First.Active = "files" },
		func(l *DockLayout) { l.Root.First = nil },
		func(l *DockLayout) { l.Frame = "missing" },
		func(l *DockLayout) { l.Root.First.Tabs = nil },
	}
	for i, corrupt := range cases {
		layout := w.Layout()
		corrupt(&layout)
		if err := w.validate(layout); err == nil {
			t.Errorf("invalid case %d accepted", i)
		}
	}
}

func TestDockRejectedOperationsKeepDocument(t *testing.T) {
	w := dockFixture(t)
	saved, _ := w.SaveJSON()
	for _, operation := range []func() error{
		func() error { return w.Dock("editor", DockTarget{Node: "missing", Edge: DockLeft}) },
		func() error { return w.Dock("editor", DockTarget{Node: "work", Edge: DockCenter}) },
		func() error { return w.Dock("editor", DockTarget{Node: "tools", Edge: DockCenter, Index: 8}) },
		func() error { return w.ResizeSplit("root", 0) },
		func() error { return w.Float("editor", Rect{X: .8, W: .5, H: .5}) },
		func() error { return w.Frame("missing") },
	} {
		if err := operation(); err == nil {
			t.Fatal("invalid operation accepted")
		}
		got, _ := w.SaveJSON()
		if !bytes.Equal(saved, got) {
			t.Fatal("failed operation changed state")
		}
	}
}
