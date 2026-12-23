//go:build linux || darwin || windows

package fluidui

import (
	"slices"
	"testing"
	"time"
)

func constrainedDragFixture(t *testing.T) (*UI, *[]Event) {
	t.Helper()
	ui := NewUI()
	addWidget(t, ui, &Widget{ID: "body", Kind: ScrollAreaKind, Bounds: Rect{0, 0, 224, 100}, ContentHeight: 400})
	addWidget(t, ui, &Widget{ID: "sidebar", Parent: "body", Kind: ScrollAreaKind, Bounds: Rect{8, 8, 100, 200}, ContentHeight: 500})
	addWidget(t, ui, &Widget{ID: "card", Parent: "sidebar", Kind: LabelKind, Bounds: Rect{4, 4, 70, 24}, Draggable: true, DragType: "card", DragWithin: "sidebar"})
	addWidget(t, ui, &Widget{ID: "inside", Parent: "sidebar", Kind: CustomKind, Bounds: Rect{4, 70, 70, 24}, DropTypes: []string{"card"}})
	addWidget(t, ui, &Widget{ID: "outside", Parent: "body", Kind: CustomKind, Bounds: Rect{130, 12, 80, 36}, DropTypes: []string{"card"}})
	// This unrelated target overlaps the sidebar and would win hit testing
	// without subtree confinement.
	addWidget(t, ui, &Widget{ID: "overlap", Parent: "body", Kind: CustomKind, Bounds: Rect{20, 72, 40, 24}, DropTypes: []string{"card"}})
	var events []Event
	ui.OnEvent = func(event Event) { events = append(events, event) }
	return ui, &events
}

func TestDragWithinRejectsOutsideTargetsAndPreservesPointer(t *testing.T) {
	ui, events := constrainedDragFixture(t)
	ui.PointerDown(20, 20)
	ui.PointerMove(30, 85)
	if state, active := ui.DragState(); !active || state.Target != "inside" {
		t.Fatalf("sidebar target was not selected over an unrelated overlapping target: %+v", state)
	}
	ui.PointerMove(30, 150)
	if state, _ := ui.DragState(); state.Target != "" || state.X != 30 || state.Y != 150 {
		t.Fatalf("clipped sidebar area accepted a target or changed pointer coordinates: %+v", state)
	}
	ui.PointerUp(150, 20)
	if slices.Contains(dragEvents(*events), Drop) {
		t.Fatal("release outside the sidebar delivered a drop")
	}
	last := (*events)[len(*events)-1].Value.(DragEvent)
	if last.Dropped || last.Accepted || last.X != 150 || last.Y != 20 {
		t.Fatalf("outside release result = %+v", last)
	}
}

func TestDragWithinLimitsKeyboardTargets(t *testing.T) {
	ui, events := constrainedDragFixture(t)
	ui.setFocus(ui.byID["card"], false)
	ui.KeyDown(KeySpace, false)
	for range 3 {
		ui.KeyDown(KeyRight, false)
		if state, active := ui.DragState(); !active || state.Target != "inside" {
			t.Fatalf("keyboard drag escaped its container: %+v", state)
		}
	}
	ui.KeyDown(KeyEnter, false)
	if !slices.Contains(dragEvents(*events), Drop) {
		t.Fatal("keyboard drag could not drop inside its container")
	}
}

func TestDragNextTargetChoosesDirectionAndRejectsInvalidTargets(t *testing.T) {
	ui, _ := constrainedDragFixture(t)
	addWidget(t, ui, &Widget{ID: "previous", Parent: "sidebar", Kind: CustomKind, Bounds: Rect{4, 35, 70, 24}, DropTypes: []string{"card"}})
	choice := "inside"
	var directions []bool
	ui.byID["card"].DragNextTarget = func(reverse bool) string {
		directions = append(directions, reverse)
		if reverse {
			return "previous"
		}
		return choice
	}
	ui.setFocus(ui.byID["card"], false)
	ui.KeyDown(KeySpace, false)
	ui.KeyDown(KeyRight, false)
	if state, _ := ui.DragState(); state.Target != "inside" {
		t.Fatalf("custom forward target = %q", state.Target)
	}
	for _, invalid := range []string{"", "outside", "missing", "card"} {
		choice = invalid
		ui.KeyDown(KeyRight, false)
		if state, _ := ui.DragState(); state.Target != "inside" {
			t.Fatalf("invalid custom target %q replaced current target: %+v", invalid, state)
		}
	}
	ui.KeyDown(KeyLeft, false)
	if state, _ := ui.DragState(); state.Target != "previous" {
		t.Fatalf("custom reverse target = %q", state.Target)
	}
	if !slices.Equal(directions, []bool{false, false, false, false, false, true}) {
		t.Fatalf("custom navigation directions = %v", directions)
	}
	ui.byID["card"].DragNextTarget = func(bool) string {
		ui.CancelDrag()
		return "inside"
	}
	ui.KeyDown(KeyRight, false)
	if _, active := ui.DragState(); active {
		t.Fatal("custom target callback cancellation was lost")
	}
}

func TestDragWithinAutoScrollUsesVisibleEdgeAndStaysInside(t *testing.T) {
	ui, _ := constrainedDragFixture(t)
	body, sidebar := ui.byID["body"], ui.byID["sidebar"]
	ui.PointerDown(20, 20)
	ui.PointerMove(30, 40)
	ui.drag.lastScroll = time.Now().Add(-time.Second)
	ui.PointerMove(30, 98)
	if sidebar.ScrollY <= 0 || body.ScrollY != 0 {
		t.Fatalf("visible bottom edge scrolled sidebar/body by %g/%g", sidebar.ScrollY, body.ScrollY)
	}
	previous := sidebar.ScrollY
	ui.drag.lastScroll = time.Now().Add(-time.Second)
	ui.PointerMove(220, 98)
	if sidebar.ScrollY != previous || body.ScrollY != 0 {
		t.Fatal("pointer over the main content scrolled a restricted drag")
	}
	if err := ui.ScrollTo(sidebar.ID, 0, 500); err != nil {
		t.Fatal(err)
	}
	ui.drag.lastScroll = time.Now().Add(-time.Second)
	ui.PointerMove(30, 98)
	if body.ScrollY != 0 {
		t.Fatal("sidebar at its scroll limit passed edge scrolling to the body")
	}
	ui.byID["card"].DragWithin = ""
	ui.drag.lastScroll = time.Now().Add(-time.Second)
	ui.PointerMove(30, 98)
	if body.ScrollY <= 0 {
		t.Fatal("unrestricted drag no longer scrolls an ancestor at its edge")
	}
}
