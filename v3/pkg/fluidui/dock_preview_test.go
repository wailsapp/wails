package fluidui

import (
	"reflect"
	"testing"
)

// A card is painted anew each frame, so that its content stays live, and arrives
// on screen as one opaque texture wherever the pointer takes it.
func TestDockGhostStaysLiveAndOpaque(t *testing.T) {
	w, ui := mountedDockFixture(t)
	r, gpu := gpuRoutingRenderer(t, 1200, 800, 1, NeutralDark())
	tab := w.view.panels["editor"].trigger
	source := ui.worldBounds(tab)
	x, y := source.X+source.W/2, source.Y+source.H/2
	original := w.Layout()
	painted := 0
	content := w.view.panels["editor"].content
	if err := ui.Add(&Widget{ID: "live-content", Parent: content.ID, Kind: CustomKind, Flex: &FlexStyle{Height: Px(40), NoShrink: true}, Paint: func(*Renderer, Rect) { painted++ }}); err != nil {
		t.Fatal(err)
	}
	ui.PointerDown(x, y)
	ui.PointerMove(x+130, y+100)
	ui.DrawPrepared(r)
	ghost := w.view.ghost
	if ghost.owner != r || ghost.layer == nil {
		t.Fatal("missing retained ghost")
	}
	first := painted
	if first == 0 {
		t.Fatal("the card did not paint the panel's content")
	}
	ui.PointerMove(x+180, y+120)
	ui.DrawPrepared(r)
	if painted <= first {
		t.Fatal("the card stopped showing live content")
	}
	var last recordedGPUBlit
	found := false
	for _, blit := range gpu.blits {
		if blit.source == ghost.layer.gpu {
			last, found = blit, true
		}
	}
	if !found || last.opacity != 1 {
		t.Fatalf("ghost was not composited opaque: %+v", last)
	}
	card := w.view.cardRect(DragEvent{X: x + 180, Y: y + 120})
	want := Rect{X: card.X, Y: card.Y, W: w.view.ghost.origin.W, H: w.view.ghost.origin.H} // at its own size, cut to the card
	if last.destination != want {
		t.Fatalf("ghost lost pointer offset: got %+v want %+v", last.destination, want)
	}
	if !reflect.DeepEqual(original, w.Layout()) {
		t.Fatal("preview mutated layout")
	}
	ui.KeyDown(KeyEscape, false)
	if w.view.ghost.layer != nil || w.view.drag != nil || !reflect.DeepEqual(original, w.Layout()) {
		t.Fatal("cancel did not discard preview")
	}
}

func TestDockGhostSurvivesRendererReplacement(t *testing.T) {
	w, ui := mountedDockFixture(t)
	b := ui.worldBounds(w.view.panels["editor"].trigger)
	ui.PointerDown(b.X+10, b.Y+10)
	ui.PointerMove(b.X+100, b.Y+90)
	r, _ := gpuRoutingRenderer(t, 1200, 800, 1, NeutralDark())
	ui.DrawPrepared(r)
	old := w.view.ghost.layer
	r.Close()
	replacement, gpu := gpuRoutingRenderer(t, 2400, 1600, 2, NeutralDark())
	ui.DrawPrepared(replacement)
	if w.view.ghost.owner != replacement || w.view.ghost.layer == old || len(gpu.blits) == 0 {
		t.Fatal("density transition retained a stale ghost texture")
	}
}

func TestDockInactiveGhostPreservesSelectionAndRendersContent(t *testing.T) {
	w, ui := mountedDockFixture(t)
	group := w.view.groups["documents"]
	content := w.view.panels["preview"].content
	var observed Rect
	child := &Widget{ID: "inactive-preview-content", Parent: content.ID, Kind: CustomKind, Flex: &FlexStyle{Height: Px(40), NoShrink: true}, Paint: func(_ *Renderer, b Rect) { observed = b }}
	if err := ui.Add(child); err != nil {
		t.Fatal(err)
	}
	before := w.Layout()
	b := ui.worldBounds(w.view.panels["preview"].trigger)
	ui.prepareDrag(w.view.panels["preview"].trigger, b.X+10, b.Y+10)
	ui.startDrag(ui.drag)
	r, _ := gpuRoutingRenderer(t, 1200, 800, 1, NeutralDark())
	ui.DrawPrepared(r)
	if observed.W <= 0 || observed.H <= 0 {
		t.Fatalf("inactive content has no laid-out preview: %+v", observed)
	}
	if group.Tabs.Value != "editor" || !reflect.DeepEqual(before, w.Layout()) {
		t.Fatalf("snapshot changed live selection: active=%s before=%+v after=%+v", group.Tabs.Value, before.Root.First, w.Layout().Root.First)
	}
	if !w.view.panels["editor"].trigger.Checked || w.view.panels["preview"].trigger.Checked {
		t.Fatal("snapshot changed tab state")
	}
	ui.CancelPointer()
}
