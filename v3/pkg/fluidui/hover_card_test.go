package fluidui

import (
	"errors"
	"math"
	"testing"
	"time"
)

func newHoverCardTest(t *testing.T) (*UI, *Widget) {
	t.Helper()
	ui := NewUI()
	addWidget(t, ui, &Widget{ID: "anchor", Kind: ButtonKind, Bounds: Rect{100, 100, 100, 36}})
	w := &Widget{ID: "preview", Kind: HoverCardKind, Text: "Title", Content: "Preview text can be selected.", HoverCard: &HoverCardOptions{AnchorID: "anchor"}}
	addWidget(t, ui, w)
	addWidget(t, ui, &Widget{ID: "outside", Kind: ButtonKind, Bounds: Rect{400, 300, 100, 36}})
	if err := ui.Layout(Rect{W: 600, H: 500}); err != nil {
		t.Fatal(err)
	}
	return ui, w
}

func hoverCardTime(ui *UI, seconds float64) { ui.AnimationTime = seconds; ui.StepHoverCards() }

func TestHoverCardDefaultDelaysAndGapTraversal(t *testing.T) {
	ui, w := newHoverCardTest(t)
	var events []bool
	w.OnEvent = func(e Event) {
		if e.Type == OpenChange {
			events = append(events, e.Value.(bool))
		}
	}
	ui.PointerMove(110, 110)
	hoverCardTime(ui, .699)
	if w.Open {
		t.Fatal("preview opened before 700ms")
	}
	hoverCardTime(ui, .7)
	if !w.Open || ui.focused != "" {
		t.Fatal("delayed open failed or stole focus")
	}
	b, _ := ui.Bounds(w.ID)
	ui.PointerMove(150, 138) // Four-pixel gap between anchor and card.
	hoverCardTime(ui, .9)
	ui.PointerMove(b.X+20, b.Y+20)
	hoverCardTime(ui, 1.1)
	if !w.Open {
		t.Fatal("traversal into content did not cancel delayed close")
	}
	ui.PointerMove(580, 480)
	hoverCardTime(ui, 1.399)
	if !w.Open {
		t.Fatal("preview closed before 300ms")
	}
	hoverCardTime(ui, 1.401)
	if w.Open || len(events) != 2 || !events[0] || events[1] {
		t.Fatalf("open state events=%v, open=%v", events, w.Open)
	}
}

func TestHoverCardPendingOpenCancelsOnLeaveAndPointerCancel(t *testing.T) {
	ui, w := newHoverCardTest(t)
	ui.PointerMove(110, 110)
	hoverCardTime(ui, .2)
	ui.PointerMove(20, 20)
	hoverCardTime(ui, 2)
	if w.Open {
		t.Fatal("leaving trigger did not cancel pending open")
	}
	ui.PointerMove(110, 110)
	ui.CancelPointer()
	hoverCardTime(ui, 3)
	if w.Open {
		t.Fatal("cancelled pointer left an open timer behind")
	}
}

func TestHoverCardFocusOpensWithoutEnteringItsTabOrder(t *testing.T) {
	ui, w := newHoverCardTest(t)
	addWidget(t, ui, &Widget{ID: "child", Kind: ButtonKind, Parent: w.ID, Bounds: Rect{16, 110, 100, 36}})
	ui.KeyDown(KeyTab, false)
	hoverCardTime(ui, .7)
	if !w.Open || ui.focused != "anchor" {
		t.Fatalf("focus open: open=%v focus=%s", w.Open, ui.focused)
	}
	ui.KeyDown(KeyTab, false)
	if ui.focused != "outside" {
		t.Fatalf("Tab entered preview or trapped focus: %q", ui.focused)
	}
	hoverCardTime(ui, 1.01)
	if w.Open || ui.focused != "outside" {
		t.Fatal("blur did not close without changing focus")
	}
}

func TestHoverCardEscapeDismissalWaitsForNewTriggerEntry(t *testing.T) {
	ui, w := newHoverCardTest(t)
	ui.PointerMove(110, 110)
	hoverCardTime(ui, .7)
	ui.KeyDown(KeyEscape, false)
	hoverCardTime(ui, 5)
	if w.Open {
		t.Fatal("stationary pointer reopened dismissed card")
	}
	ui.PointerMove(20, 20)
	ui.PointerMove(110, 110)
	hoverCardTime(ui, 5.71)
	if !w.Open {
		t.Fatal("new trigger entry did not reopen card")
	}
}

func TestHoverCardOutsidePointerStillActivatesUnderlyingControl(t *testing.T) {
	ui, w := newHoverCardTest(t)
	clicks := 0
	ui.byID["outside"].OnEvent = func(e Event) {
		if e.Type == Click {
			clicks++
		}
	}
	if err := ui.OpenHoverCard(w.ID); err != nil {
		t.Fatal(err)
	}
	ui.PointerDown(420, 310)
	ui.PointerUp(420, 310)
	if w.Open || clicks != 1 || ui.focused != "outside" {
		t.Fatalf("outside click open=%v clicks=%d focus=%q", w.Open, clicks, ui.focused)
	}
}

func TestHoverCardSelectionRetainsPreviewAndCopiesWithoutEditing(t *testing.T) {
	ui, w := newHoverCardTest(t)
	clipboard := &testTextClipboard{}
	ui.Clipboard = clipboard
	if err := ui.OpenHoverCard(w.ID); err != nil {
		t.Fatal(err)
	}
	ui.setFocus(ui.byID["anchor"], true)
	b, _ := ui.Bounds(w.ID)
	ui.PointerMove(b.X+17, b.Y+20)
	ui.PointerDown(b.X+17, b.Y+20)
	ui.PointerMove(b.X+52, b.Y+20)
	ui.PointerUp(b.X+52, b.Y+20)
	if got := ui.HoverCardSelectedText(w.ID); got != "Title" {
		t.Fatalf("selected %q", got)
	}
	ui.PointerMove(580, 480)
	hoverCardTime(ui, 10)
	if !w.Open {
		t.Fatal("selecting text did not retain preview")
	}
	if err := ui.KeyDownWithModifiers(KeyC, Modifiers{Control: true}); err != nil {
		t.Fatal(err)
	}
	if clipboard.text != "Title" || ui.focused != "anchor" {
		t.Fatalf("copy=%q focus=%q", clipboard.text, ui.focused)
	}
	if err := ui.SetHoverCardSelection(w.ID, 1000, -10); err != nil {
		t.Fatal(err)
	}
	if got := ui.HoverCardSelectedText(w.ID); got != "Title\nPreview text can be selected." {
		t.Fatalf("full selection %q", got)
	}
	ui.KeyDown(KeyBackspace, false)
	if w.Text != "Title" {
		t.Fatal("preview text was editable")
	}
	clipboard.writeErr = errors.New("clipboard busy")
	var emitted error
	w.OnEvent = func(e Event) {
		if e.Type == ClipboardError {
			emitted = e.Value.(error)
		}
	}
	if err := ui.KeyDownWithModifiers(KeyC, Modifiers{Meta: true}); err != clipboard.writeErr || emitted != err {
		t.Fatalf("clipboard error not propagated: %v %v", err, emitted)
	}
	ui.PointerDown(420, 310)
	ui.PointerUp(420, 310)
	if w.Open || ui.HoverCardSelectedText(w.ID) != "" {
		t.Fatal("outside press did not clear retained selection")
	}
}

func TestHoverCardContentPointerGesturePreventsClosingBeforeRelease(t *testing.T) {
	ui, w := newHoverCardTest(t)
	if err := ui.OpenHoverCard(w.ID); err != nil {
		t.Fatal(err)
	}
	b, _ := ui.Bounds(w.ID)
	ui.PointerMove(b.X+20, b.Y+20)
	ui.PointerDown(b.X+20, b.Y+20)
	ui.PointerMove(580, 480)
	hoverCardTime(ui, 4)
	if !w.Open {
		t.Fatal("pointer gesture lost preview before release")
	}
	ui.PointerUp(580, 480)
	hoverCardTime(ui, 5)
	if !w.Open || ui.HoverCardSelectedText(w.ID) == "" {
		t.Fatal("released text selection was not retained")
	}
}

func TestHoverCardPlacementFlipsShiftsAndHonorsAlignment(t *testing.T) {
	cases := []struct {
		name    string
		anchor  Rect
		options HoverCardOptions
		want    Rect
	}{
		{"bottom", Rect{120, 80, 80, 30}, HoverCardOptions{}, Rect{60, 114, 200, 100}},
		{"top-flip", Rect{120, 250, 80, 30}, HoverCardOptions{}, Rect{60, 146, 200, 100}},
		{"left-flip", Rect{260, 80, 30, 40}, HoverCardOptions{Side: HoverRight}, Rect{56, 50, 200, 100}},
		{"right-flip", Rect{10, 80, 30, 40}, HoverCardOptions{Side: HoverLeft}, Rect{44, 50, 200, 100}},
		{"shift", Rect{5, 80, 30, 40}, HoverCardOptions{CollisionPadding: 8}, Rect{8, 124, 200, 100}},
		{"start", Rect{80, 80, 80, 30}, HoverCardOptions{Align: HoverStart}, Rect{80, 114, 200, 100}},
		{"end", Rect{200, 80, 80, 30}, HoverCardOptions{Align: HoverEnd}, Rect{80, 114, 200, 100}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := hoverCardPlacement(tc.anchor, Rect{W: 200, H: 100}, Rect{W: 320, H: 300}, &tc.options)
			if got != tc.want {
				t.Fatalf("got %+v want %+v", got, tc.want)
			}
		})
	}
	zero := 0.
	got := hoverCardPlacement(Rect{120, 80, 80, 30}, Rect{W: 200, H: 100}, Rect{W: 320, H: 300}, &HoverCardOptions{SideOffset: &zero})
	if got.Y != 110 {
		t.Fatal("explicit zero side offset ignored")
	}
}

func TestHoverCardFollowsScrolledAnchorAndRespectsModalOwnership(t *testing.T) {
	ui := NewUI()
	addWidget(t, ui, &Widget{ID: "dialog", Kind: DialogKind, Bounds: Rect{50, 50, 500, 400}, HideClose: true})
	addWidget(t, ui, &Widget{ID: "scroll", Kind: ScrollAreaKind, Parent: "dialog", Bounds: Rect{20, 20, 300, 180}, ContentHeight: 600})
	addWidget(t, ui, &Widget{ID: "anchor", Kind: ButtonKind, Parent: "scroll", Bounds: Rect{50, 100, 100, 36}})
	card := &Widget{ID: "preview", Kind: HoverCardKind, Bounds: Rect{W: 200, H: 100}, HoverCard: &HoverCardOptions{AnchorID: "anchor"}}
	addWidget(t, ui, card)
	addWidget(t, ui, &Widget{ID: "child", Kind: ButtonKind, Parent: "preview", Bounds: Rect{16, 16, 80, 36}})
	if err := ui.Layout(Rect{W: 700, H: 600}); err != nil {
		t.Fatal(err)
	}
	if err := ui.OpenOverlay("dialog"); err != nil {
		t.Fatal(err)
	}
	if err := ui.OpenHoverCard("preview"); err != nil {
		t.Fatal(err)
	}
	before, _ := ui.Bounds("preview")
	if !ui.available(card) || !ui.available(ui.byID["child"]) {
		t.Fatal("preview escaped modal ownership")
	}
	if err := ui.ScrollTo("scroll", 0, 60); err != nil {
		t.Fatal(err)
	}
	after, _ := ui.Bounds("preview")
	child, _ := ui.Bounds("child")
	if after.Y != before.Y-60 || child.X != after.X+17 || child.Y != after.Y+17 {
		t.Fatalf("scroll origin applied twice: before=%+v after=%+v child=%+v", before, after, child)
	}
	if !ui.pointVisible(ui.byID["child"], child.X+2, child.Y+2) {
		t.Fatal("portal child inherited scroll clipping")
	}
	_ = ui.CloseOverlay("dialog")
	if card.Open {
		t.Fatal("closing owner left hover portal open")
	}
}

func TestHoverCardDisabledAnchorAndReentrantCallbacks(t *testing.T) {
	ui, w := newHoverCardTest(t)
	anchor := ui.byID["anchor"]
	anchor.Disabled = true
	if err := ui.OpenHoverCard(w.ID); err == nil {
		t.Fatal("disabled anchor opened preview")
	}
	anchor.Disabled = false
	w.OnEvent = func(e Event) {
		if e.Type == OpenChange && e.Value == true {
			_ = ui.CloseHoverCard(w.ID)
		}
	}
	if err := ui.OpenHoverCard(w.ID); err != nil {
		t.Fatal(err)
	}
	if w.Open || ui.topOverlay() != nil {
		t.Fatal("open callback could not dismiss")
	}
	w.OnEvent = nil
	_ = ui.OpenHoverCard(w.ID)
	w.OnEvent = func(e Event) {
		if e.Type == OpenChange && e.Value == false {
			_ = ui.OpenHoverCard(w.ID)
		}
	}
	_ = ui.CloseHoverCard(w.ID)
	if !w.Open || ui.topOverlay() != w {
		t.Fatal("close callback reopening lost stack ownership")
	}
	w.OnEvent = nil
	anchor.Hidden = true
	hoverCardTime(ui, 2)
	if w.Open {
		t.Fatal("hidden anchor retained preview")
	}
}

func TestHoverCardZeroDelayAndValidation(t *testing.T) {
	ui, w := newHoverCardTest(t)
	zero := time.Duration(0)
	w.HoverCard.OpenDelay = &zero
	w.HoverCard.CloseDelay = &zero
	ui.PointerMove(110, 110)
	if !w.Open {
		t.Fatal("explicit zero delay was replaced by default")
	}
	ui.PointerMove(580, 480)
	if w.Open {
		t.Fatal("explicit zero close delay was ignored")
	}
	negative := time.Duration(-1)
	nan := math.NaN()
	for _, options := range []*HoverCardOptions{nil, {AnchorID: "missing"}, {AnchorID: "anchor", Side: "diagonal"}, {AnchorID: "anchor", Align: "wide"}, {AnchorID: "anchor", OpenDelay: &negative}, {AnchorID: "anchor", SideOffset: &nan}, {AnchorID: "anchor", CollisionPadding: -1}} {
		if err := ui.Add(&Widget{ID: "invalid", Kind: HoverCardKind, HoverCard: options}); err == nil {
			t.Fatalf("accepted invalid options %+v", options)
		}
		if ui.byID["invalid"] != nil {
			t.Fatal("validation left partial widget")
		}
	}
}

func TestHoverCardOversizedContentStaysOnItsChosenSide(t *testing.T) {
	anchor := Rect{100, 150, 80, 40}
	got := hoverCardPlacement(anchor, Rect{W: 200, H: 400}, Rect{W: 320, H: 300}, &HoverCardOptions{})
	if got.Y+got.H != anchor.Y-4 {
		t.Fatalf("oversized popup crossed its anchor: %+v", got)
	}
	got = hoverCardPlacement(Rect{650, 80, 80, 30}, Rect{W: 256, H: 100}, Rect{W: 420, H: 636}, &HoverCardOptions{})
	if got.X+got.W != 650 {
		t.Fatalf("collision shift detached popup from offscreen anchor: %+v", got)
	}
}
