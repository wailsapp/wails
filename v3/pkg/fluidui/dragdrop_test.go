package fluidui

import (
	"io/fs"
	"slices"
	"testing"
	"testing/fstest"
	"time"
)

func dragFixture(t *testing.T) (*UI, *[]Event) {
	t.Helper()
	ui := NewUI()
	addWidget(t, ui, &Widget{ID: "source", Kind: LabelKind, Text: "Drag me", Bounds: Rect{0, 0, 80, 36}, Draggable: true, DragType: "card", DragData: "payload"})
	addWidget(t, ui, &Widget{ID: "target", Kind: FlexKind, Bounds: Rect{100, 0, 100, 100}, DropTypes: []string{"card"}})
	var events []Event
	ui.OnEvent = func(e Event) { events = append(events, e) }
	return ui, &events
}

func dragEvents(events []Event) []EventType {
	var kinds []EventType
	for _, e := range events {
		if _, ok := e.Value.(DragEvent); ok {
			kinds = append(kinds, e.Type)
		}
	}
	return kinds
}

func TestDragThresholdDropPayloadAndClickSuppression(t *testing.T) {
	ui, events := dragFixture(t)
	ui.PointerDown(10, 10)
	ui.PointerMove(12, 11)
	ui.PointerUp(12, 11)
	if slices.Contains(dragEvents(*events), DragStart) {
		t.Fatal("small pointer movement started a drag")
	}
	if !slices.ContainsFunc(*events, func(e Event) bool { return e.Type == Click }) {
		t.Fatal("ordinary click was consumed")
	}
	*events = nil
	ui.PointerDown(10, 10)
	ui.PointerMove(120, 20)
	state, active := ui.DragState()
	if !active || state.Target != "target" || state.Data != "payload" {
		t.Fatalf("unexpected drag: %+v", state)
	}
	ui.PointerUp(120, 20)
	if _, active = ui.DragState(); active {
		t.Fatal("release retained the drag")
	}
	for _, typ := range []EventType{DragStart, DragEnter, DragOver, Drop, DragLeave, DragEnd} {
		if !slices.Contains(dragEvents(*events), typ) {
			t.Fatalf("missing %s event", typ)
		}
	}
	if slices.ContainsFunc(*events, func(e Event) bool { return e.Type == Click }) {
		t.Fatal("drag release clicked the source")
	}
	last := (*events)[len(*events)-1].Value.(DragEvent)
	if !last.Dropped || !last.Accepted || last.Cancelled || last.Source != "source" || last.Target != "target" {
		t.Fatalf("wrong end result: %+v", last)
	}
}

func TestDragRejectsUnavailableTargetsAndCancelsOnFocusLoss(t *testing.T) {
	ui, events := dragFixture(t)
	for _, unavailable := range []func(){func() { ui.byID["target"].Disabled = true }, func() { ui.byID["target"].Hidden = true }, func() { ui.byID["target"].DropTypes = []string{"other"} }, func() { ui.byID["target"].CanDrop = func(DragEvent) bool { return false } }} {
		ui.byID["target"].Disabled = false
		ui.byID["target"].Hidden = false
		ui.byID["target"].DropTypes = []string{"card"}
		ui.byID["target"].CanDrop = nil
		unavailable()
		*events = nil
		ui.PointerDown(10, 10)
		ui.PointerMove(120, 20)
		ui.PointerUp(120, 20)
		if slices.Contains(dragEvents(*events), Drop) {
			t.Fatal("unavailable target received a drop")
		}
	}
	ui.byID["target"].CanDrop = nil
	*events = nil
	ui.PointerDown(10, 10)
	ui.PointerMove(120, 20)
	ui.CancelPointer()
	ui.PointerUp(120, 20)
	if slices.Contains(dragEvents(*events), Drop) {
		t.Fatal("cancelled drag delivered a drop")
	}
	end := (*events)[len(*events)-1].Value.(DragEvent)
	if !end.Cancelled || end.Dropped {
		t.Fatal("cancellation was not reported")
	}
}

func TestDragCallbackCancellationAndTargetDisabling(t *testing.T) {
	ui, events := dragFixture(t)
	ui.byID["source"].OnEvent = func(e Event) {
		if e.Type == DragStart {
			ui.CancelDrag()
		}
	}
	ui.PointerDown(10, 10)
	ui.PointerMove(120, 20)
	ui.PointerUp(120, 20)
	if _, active := ui.DragState(); active || slices.Contains(dragEvents(*events), Drop) {
		t.Fatal("cancelled start remained active")
	}
	ui.byID["source"].OnEvent = nil
	ui.byID["target"].OnEvent = func(e Event) {
		if e.Type == DragEnter {
			ui.byID["target"].Disabled = true
		}
	}
	*events = nil
	ui.PointerDown(10, 10)
	ui.PointerMove(120, 20)
	ui.PointerUp(120, 20)
	if slices.Contains(dragEvents(*events), Drop) {
		t.Fatal("target disabled by a callback accepted the drop")
	}
}

func TestKeyboardDragAndEscape(t *testing.T) {
	ui, events := dragFixture(t)
	ui.KeyDown(KeyTab, false)
	if ui.focused != "source" {
		t.Fatal("draggable label is not keyboard reachable")
	}
	ui.KeyDown(KeySpace, false)
	ui.KeyDown(KeyRight, false)
	if state, active := ui.DragState(); !active || state.Target != "target" {
		t.Fatal("keyboard target navigation failed")
	}
	ui.KeyDown(KeyEnter, false)
	if !slices.Contains(dragEvents(*events), Drop) {
		t.Fatal("keyboard drop was not delivered")
	}
	*events = nil
	ui.KeyDown(KeySpace, false)
	ui.KeyDown(KeyTab, false)
	ui.KeyDown(KeyEscape, false)
	if slices.Contains(dragEvents(*events), Drop) {
		t.Fatal("Escape dropped a keyboard drag")
	}
}

func TestNativeFileDropDoesNotReadPayloadAndUsesClippedTargets(t *testing.T) {
	ui, events := dragFixture(t)
	ui.byID["target"].DropTypes = []string{FilesDropType}
	files := fstest.MapFS{"example.txt": &fstest.MapFile{Data: []byte("test")}}
	if !ui.DropFiles(120, 20, files) {
		t.Fatal("file drop was not accepted")
	}
	e := (*events)[len(*events)-1].Value.(DragEvent)
	if e.DataType != FilesDropType || e.Source != "" || !e.Dropped {
		t.Fatalf("bad file event %+v", e)
	}
	if contents, err := fs.ReadFile(e.Files, "example.txt"); err != nil || string(contents) != "test" {
		t.Fatal("dropped file system was not preserved")
	}
	ui.byID["target"].Hidden = true
	if ui.DropFiles(120, 20, files) {
		t.Fatal("hidden target accepted native files")
	}
	area := &Widget{ID: "area", Kind: ScrollAreaKind, Bounds: Rect{0, 100, 200, 80}, ContentHeight: 400}
	addWidget(t, ui, area)
	addWidget(t, ui, &Widget{ID: "outside", Parent: "area", Kind: CustomKind, Bounds: Rect{0, 100, 200, 50}, DropTypes: []string{FilesDropType}})
	if ui.DropFiles(20, 220, files) {
		t.Fatal("clipped child accepted a drop outside its viewport")
	}
}

func TestDragAutoScrollResolvesTargetAfterScrolling(t *testing.T) {
	ui, _ := dragFixture(t)
	addWidget(t, ui, &Widget{ID: "area", Kind: ScrollAreaKind, Bounds: Rect{0, 100, 200, 100}, ContentHeight: 400})
	addWidget(t, ui, &Widget{ID: "scrolled-target", Parent: "area", Kind: CustomKind, Bounds: Rect{0, 100, 180, 40}, DropTypes: []string{"card"}})
	ui.PointerDown(10, 10)
	ui.PointerMove(100, 110)
	ui.drag.lastScroll = time.Now().Add(-time.Second)
	ui.PointerMove(100, 199)
	state, _ := ui.DragState()
	if ui.byID["area"].ScrollY <= 0 || state.Target != "scrolled-target" {
		t.Fatalf("autoscroll did not reveal target: %+v", state)
	}
}

func TestDragAutoScrollUsesClippedNestedEdges(t *testing.T) {
	ui, _ := dragFixture(t)
	ui.Viewport = Rect{W: 300, H: 200}
	outer := &Widget{ID: "outer", Kind: ScrollAreaKind, Bounds: Rect{0, 60, 120, 100}, ContentWidth: 500, ContentHeight: 500}
	inner := &Widget{ID: "inner", Parent: outer.ID, Kind: ScrollAreaKind, Bounds: Rect{0, 0, 240, 240}, ContentWidth: 600, ContentHeight: 600}
	addWidget(t, ui, outer)
	addWidget(t, ui, inner)
	addWidget(t, ui, &Widget{ID: "nested-target", Parent: inner.ID, Kind: CustomKind, Bounds: Rect{110, 100, 80, 80}, DropTypes: []string{"card"}})
	ui.PointerDown(10, 10)
	ui.PointerMove(40, 80)
	ui.drag.lastScroll = time.Now().Add(-time.Second)
	ui.PointerMove(115, 155)
	if inner.ScrollX <= 0 || inner.ScrollY <= 0 || outer.ScrollX != 0 || outer.ScrollY != 0 {
		t.Fatalf("visible corner scrolled inner=(%g,%g), outer=(%g,%g)", inner.ScrollX, inner.ScrollY, outer.ScrollX, outer.ScrollY)
	}
	if state, _ := ui.DragState(); state.Target != "nested-target" {
		t.Fatalf("newly revealed target was not resolved: %+v", state)
	}
	previous := inner.ScrollY
	ui.drag.lastScroll = time.Now().Add(-time.Second)
	ui.PointerMove(115, 155)
	if inner.ScrollY <= previous {
		t.Fatal("stationary pointer stopped edge scrolling")
	}
	if err := ui.ScrollTo(inner.ID, 10000, 10000); err != nil {
		t.Fatal(err)
	}
	ui.drag.lastScroll = time.Now().Add(-time.Second)
	ui.PointerMove(115, 155)
	if outer.ScrollX <= 0 || outer.ScrollY <= 0 {
		t.Fatal("exhausted inner area did not allow ancestor scrolling")
	}
}

func TestDragScrollCancellationDoesNotContinueIntoAncestor(t *testing.T) {
	ui, _ := dragFixture(t)
	outer := &Widget{ID: "outer", Kind: ScrollAreaKind, Bounds: Rect{0, 60, 200, 100}, ContentHeight: 500}
	inner := &Widget{ID: "inner", Parent: outer.ID, Kind: ScrollAreaKind, Bounds: Rect{0, 0, 200, 100}, ContentHeight: 300}
	addWidget(t, ui, outer)
	addWidget(t, ui, inner)
	inner.OnEvent = func(e Event) {
		if e.Type == Scroll && e.Value.(ScrollOffset).Y > 0 {
			ui.CancelDrag()
		}
	}
	ui.byID["source"].OnEvent = func(e Event) {
		if e.Type == DragEnd {
			if err := ui.ScrollTo(inner.ID, 0, 0); err != nil {
				t.Fatal(err)
			}
		}
	}
	ui.PointerDown(10, 10)
	ui.PointerMove(40, 80)
	ui.drag.lastScroll = time.Now().Add(-time.Second)
	ui.PointerMove(100, 155)
	if _, active := ui.DragState(); active || inner.ScrollY != 0 || outer.ScrollY != 0 {
		t.Fatalf("cancelled drag still scrolled: active=%v inner=%g outer=%g", active, inner.ScrollY, outer.ScrollY)
	}
}

func TestDragAutoScrollTracksResizedWindowEdges(t *testing.T) {
	ui, _ := dragFixture(t)
	area := &Widget{ID: "area", Kind: ScrollAreaKind, Bounds: Rect{0, 60, 400, 300}, ContentWidth: 800, ContentHeight: 700}
	addWidget(t, ui, area)
	ui.PointerDown(10, 10)
	ui.PointerMove(40, 80)
	for _, view := range []Rect{{W: 200, H: 160}, {W: 120, H: 120}} {
		if err := ui.Layout(view); err != nil {
			t.Fatal(err)
		}
		x, y := area.ScrollX, area.ScrollY
		ui.drag.lastScroll = time.Now().Add(-time.Second)
		ui.PointerMove(view.W-5, view.H-5)
		if area.ScrollX <= x || area.ScrollY <= y {
			t.Fatalf("window %+v did not expose scroll edges: before=(%g,%g), after=(%g,%g)", view, x, y, area.ScrollX, area.ScrollY)
		}
	}
}

func TestDragRejectsOffscreenTargetsAfterResize(t *testing.T) {
	ui, events := dragFixture(t)
	ui.Viewport = Rect{W: 240, H: 100}
	ui.PointerDown(10, 10)
	ui.PointerMove(150, 20)
	if state, _ := ui.DragState(); state.Target != "target" {
		t.Fatal("visible target was not selected before resize")
	}
	if err := ui.Layout(Rect{W: 120, H: 100}); err != nil {
		t.Fatal(err)
	}
	ui.PointerMove(150, 20)
	if state, _ := ui.DragState(); state.Target != "" {
		t.Fatalf("window-clipped target stayed selected: %+v", state)
	}
	ui.PointerUp(150, 20)
	if slices.Contains(dragEvents(*events), Drop) {
		t.Fatal("release outside the resized window delivered a drop")
	}
	ui.byID["target"].DropTypes = []string{FilesDropType}
	files := fstest.MapFS{"example.txt": &fstest.MapFile{Data: []byte("test")}}
	if ui.DropFiles(150, 20, files) {
		t.Fatal("offscreen target accepted desktop files")
	}
	if !ui.DropFiles(110, 20, files) {
		t.Fatal("visible portion of the target rejected desktop files")
	}
}

func TestADropLeavesNoTooltip(t *testing.T) {
	ui := NewUI()
	ui.Viewport = Rect{W: 200, H: 200}
	addWidget(t, ui, &Widget{ID: "source", Kind: LabelKind, Text: "Drag me", Bounds: Rect{0, 0, 80, 36}, Draggable: true, DragType: "card", DragData: "payload"})
	addWidget(t, ui, &Widget{ID: "target", Kind: LabelKind, Text: "Here", Tooltip: "Drop here", Bounds: Rect{0, 100, 80, 36}, DropTypes: []string{"card"}})
	if err := ui.Layout(ui.Viewport); err != nil {
		t.Fatal(err)
	}
	ui.PointerDown(10, 10)
	ui.PointerMove(10, 110)
	ui.PointerUp(10, 110)
	ui.AnimationTime += .1
	ui.StepTooltips()
	if ui.tooltip.owner != "" || ui.tooltip.pending != "" {
		t.Fatalf("tooltip %+v", ui.tooltip)
	}
}
