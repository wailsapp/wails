package fluidui

import (
	"testing"

	"github.com/wailsapp/wails/v3/internal/fluidui/uihost"
)

// FocusWithoutRing focuses a scroll area as FocusWidget does, without its
// ring; the arrow keys still scroll it, and a key press shows the ring.
func TestFocusWithoutRingHidesTheRingUntilAKeyPress(t *testing.T) {
	app := NewUI()
	app.ReducedMotion = true // the arrow key scrolls at once
	area := &Widget{ID: "area", Kind: ScrollAreaKind, Bounds: Rect{W: 200, H: 100}, ContentHeight: 500}
	text := &Widget{ID: "text", Kind: TextKind, Parent: area.ID, Text: "Welcome", Bounds: Rect{10, 10, 100, 20}}
	addWidget(t, app, area)
	addWidget(t, app, text)
	gpu := &calendarNavigationGPU{recordingGPU: recordingGPU{opacity: 1}}
	r, err := NewGPURenderer(uihost.Key{}, 200, 100, 1, NeutralLight(), gpu)
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	rings := func() []Rect {
		gpu.rings = nil
		app.Draw(r)
		return gpu.rings
	}
	if !app.FocusWidget(area.ID) {
		t.Fatal("FocusWidget rejected the scroll area")
	}
	if got := rings(); len(got) != 1 || got[0] != area.Bounds.Inset(-3) {
		t.Fatalf("after FocusWidget, rings %v, want the scroll area's", got)
	}
	app.Blur()
	if !app.FocusWithoutRing(area.ID) || app.Focused() != area.ID {
		t.Fatalf("FocusWithoutRing: focused %q", app.Focused())
	}
	if got := rings(); len(got) != 0 {
		t.Fatalf("after FocusWithoutRing, rings %v, want none", got)
	}
	// Focus already there: the ring goes.
	app.FocusWidget(area.ID)
	if !app.FocusWithoutRing(area.ID) {
		t.Fatal("FocusWithoutRing rejected the focused scroll area")
	}
	if got := rings(); len(got) != 0 {
		t.Fatalf("FocusWithoutRing on the focused area left rings %v", got)
	}
	app.KeyDown(KeyDown, false)
	if area.ScrollY <= 0 {
		t.Fatal("the arrow key did not scroll the area focused without a ring")
	}
	if got := rings(); len(got) != 1 {
		t.Fatalf("after a key press, rings %v, want the scroll area's", got)
	}
	if app.FocusWithoutRing("missing") || app.Focused() != area.ID {
		t.Fatalf("a missing widget took focus: %q", app.Focused())
	}
}
