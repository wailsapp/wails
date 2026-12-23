package fluidui

import (
	"slices"
	"testing"
)

// guideUI is a dialog that traps everything, with a tour's card above it.
func guideUI(t *testing.T) *UI {
	t.Helper()
	app := NewUI()
	app.Viewport = Rect{W: 800, H: 600}
	for _, w := range []*Widget{
		{ID: "under", Kind: ButtonKind, Text: "Under", Bounds: Rect{X: 10, Y: 10, W: 80, H: 30}},
		{ID: "dialog", Kind: DialogKind, Text: "Dialog", Dialog: &DialogOptions{StayOpen: true}},
		{ID: "in-dialog", Parent: "dialog", Kind: ButtonKind, Text: "Inside", Bounds: Rect{W: 80, H: 30}},
		{ID: "dim", Kind: CustomKind, Inert: true, Guide: true, Bounds: Rect{W: 800, H: 600}, Paint: func(*Renderer, Rect) {}},
		{ID: "card", Kind: FlexKind, Guide: true, Bounds: Rect{X: 600, Y: 500, W: 180, H: 80}},
		{ID: "leave", Parent: "card", Kind: ButtonKind, Text: "Leave", Bounds: Rect{W: 100, H: 30}},
	} {
		if err := app.Add(w); err != nil {
			t.Fatal(err)
		}
	}
	if err := app.Layout(app.Viewport); err != nil {
		t.Fatal(err)
	}
	return app
}

func TestAGuideStaysInReachOverAModal(t *testing.T) {
	app := guideUI(t)
	clicks := 0
	app.byID["leave"].OnEvent = func(ev Event) {
		if ev.Type == Click {
			clicks++
		}
	}
	if err := app.OpenOverlay("dialog"); err != nil {
		t.Fatal(err)
	}
	if err := app.Layout(app.Viewport); err != nil {
		t.Fatal(err)
	}
	b, _ := app.Bounds("leave")
	x, y := b.X+b.W/2, b.Y+b.H/2
	app.PointerMove(x, y)
	app.PointerDown(x, y)
	app.PointerUp(x, y)
	if clicks != 1 {
		t.Fatalf("%d clicks", clicks)
	}
	if !app.byID["dialog"].Open {
		t.Fatal("the press closed the dialog under it")
	}
	if app.available(app.byID["under"]) {
		t.Fatal("the guide opened a way past the modal")
	}
}

func TestAPressThatMissesAGuideStillGoesToTheOverlay(t *testing.T) {
	app := guideUI(t)
	app.byID["dialog"].Dialog.StayOpen = false
	if err := app.OpenOverlay("dialog"); err != nil {
		t.Fatal(err)
	}
	app.PointerMove(20, 20)
	app.PointerDown(20, 20)
	app.PointerUp(20, 20)
	if app.byID["dialog"].Open {
		t.Fatal("an outside press no longer dismisses: the inert dim took it")
	}
}

func TestAGuidePaintsAndTabsAfterOverlaysAndKeepsItsInertPartOutOfInput(t *testing.T) {
	app := guideUI(t)
	if err := app.OpenOverlay("dialog"); err != nil {
		t.Fatal(err)
	}
	var painted, tabbed []string
	for _, w := range app.paintOrder() {
		painted = append(painted, w.ID)
	}
	for _, w := range app.focusOrder() {
		tabbed = append(tabbed, w.ID)
	}
	for _, order := range [][]string{painted, tabbed} {
		if slices.Index(order, "leave") < slices.Index(order, "in-dialog") {
			t.Fatalf("order %v", order)
		}
	}
	if hit := app.hit(400, 20); hit != nil && hit.ID == "dim" {
		t.Fatal("the dim takes the pointer")
	}
	if !app.paintsAboveTree() {
		t.Fatal("a partial repaint would lose the guide")
	}
}

func TestAGuideStaysInTheAccessibilityTreeOverAModal(t *testing.T) {
	app := guideUI(t)
	if err := app.OpenOverlay("dialog"); err != nil {
		t.Fatal(err)
	}
	if _, ok := app.accessibilityNode(app.byID["leave"]); !ok {
		t.Fatal("a screen reader cannot reach the guide")
	}
	if _, ok := app.accessibilityNode(app.byID["under"]); ok {
		t.Fatal("what is under the modal came back")
	}
}
