package fluidui

import "testing"

func manualCardApp(t *testing.T) (*UI, *Widget) {
	t.Helper()
	app := NewUI()
	app.Viewport = Rect{W: 800, H: 600}
	anchor := &Widget{ID: "anchor", Kind: ButtonKind, Text: "Anchor", Bounds: Rect{X: 20, Y: 20, W: 100, H: 40}}
	other := &Widget{ID: "other", Kind: ButtonKind, Text: "Other", Draggable: true, DragType: "thing", DragData: "other", Bounds: Rect{X: 20, Y: 300, W: 100, H: 40}}
	card := &Widget{ID: "card", Kind: HoverCardKind, Bounds: Rect{W: 200, H: 100}, HoverCard: &HoverCardOptions{AnchorID: "anchor", Side: HoverRight, Align: HoverStart, AlignOffset: 30, Manual: true}}
	for _, w := range []*Widget{anchor, other, card} {
		if err := app.Add(w); err != nil {
			t.Fatal(err)
		}
	}
	if err := app.Layout(app.Viewport); err != nil {
		t.Fatal(err)
	}
	return app, card
}

func TestManualHoverCardIgnoresThePointerAndFocus(t *testing.T) {
	app, card := manualCardApp(t)
	app.PointerMove(30, 30)
	app.FocusWidget("anchor")
	for range 5 {
		app.AnimationTime += 2
		app.StepHoverCards()
	}
	if card.Open {
		t.Fatal("resting on the anchor opened a manual card")
	}
	if err := app.OpenHoverCard("card"); err != nil {
		t.Fatal(err)
	}
	app.PointerMove(700, 500)
	app.FocusWidget("other")
	for range 5 {
		app.AnimationTime += 2
		app.StepHoverCards()
	}
	if !card.Open {
		t.Fatal("leaving the anchor closed a manual card")
	}
	if app.Focused() != "other" {
		t.Fatalf("the card took the focus to %q", app.Focused())
	}
	app.KeyDown(KeyEscape, false)
	if card.Open {
		t.Fatal("Escape left a manual card open")
	}
}

func TestHoverCardAlignOffsetMovesItAlongTheAnchor(t *testing.T) {
	app, card := manualCardApp(t)
	if err := app.OpenHoverCard("card"); err != nil {
		t.Fatal(err)
	}
	if b, _ := app.Bounds(card.ID); b.Y != 50 {
		t.Fatalf("card at %+v, want 30 below the anchor's top", b)
	}
}

// The press that dismisses a card is still a press: it has to be able to start a drag.
func TestPressThatDismissesAHoverCardCanStillDrag(t *testing.T) {
	app, card := manualCardApp(t)
	if err := app.OpenHoverCard("card"); err != nil {
		t.Fatal(err)
	}
	started := false
	other, _ := app.Lookup("other")
	other.OnEvent = func(e Event) { started = started || e.Type == DragStart }
	app.PointerMove(40, 310)
	app.PointerDown(40, 310)
	if card.Open {
		t.Fatal("a press outside left the card open")
	}
	app.PointerMove(80, 330)
	if !started {
		t.Fatal("the press that closed the card could not start a drag")
	}
	app.PointerUp(80, 330)
}

func TestHoveredIsTheWidgetUnderThePointer(t *testing.T) {
	app, _ := manualCardApp(t)
	app.PointerMove(30, 30)
	if app.Hovered() != "anchor" {
		t.Fatalf("hovered %q", app.Hovered())
	}
	app.PointerMove(700, 500)
	if app.Hovered() != "" {
		t.Fatalf("hovered %q", app.Hovered())
	}
}
