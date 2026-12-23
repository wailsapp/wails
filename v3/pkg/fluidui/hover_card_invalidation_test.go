package fluidui

import (
	"testing"
	"time"
)

func TestHoverCardTimerInvalidatesWhenClosingBelowTopOverlay(t *testing.T) {
	ui := NewUI()
	zero, delay := time.Duration(0), time.Second
	for _, w := range []*Widget{
		{ID: "first-anchor", Kind: ButtonKind, Bounds: Rect{100, 100, 100, 36}},
		{ID: "second-anchor", Kind: ButtonKind, Bounds: Rect{400, 100, 100, 36}},
		{ID: "first-card", Kind: HoverCardKind, Text: "First", HoverCard: &HoverCardOptions{AnchorID: "first-anchor", OpenDelay: &zero, CloseDelay: &delay}},
		{ID: "second-card", Kind: HoverCardKind, Text: "Second", HoverCard: &HoverCardOptions{AnchorID: "second-anchor", OpenDelay: &zero, CloseDelay: &delay}},
	} {
		addWidget(t, ui, w)
	}
	if err := ui.Layout(Rect{W: 800, H: 600}); err != nil {
		t.Fatal(err)
	}
	ui.PointerMove(110, 110)
	ui.Update(100 * time.Millisecond)
	ui.PointerMove(410, 110)
	first, second := ui.byID["first-card"], ui.byID["second-card"]
	if !first.Open || !second.Open || ui.topOverlay() != second {
		t.Fatal("fixture did not leave the first preview underneath the second")
	}
	closed := 0
	first.OnEvent = func(event Event) {
		if event.Type == OpenChange && event.Value == false {
			closed++
		}
	}
	if ui.Update(time.Second) || !first.Open {
		t.Fatal("pending close changed the frame before its deadline")
	}
	if !ui.Update(1200 * time.Millisecond) {
		t.Fatal("closing a lower overlay did not request repaint")
	}
	if first.Open || !second.Open || ui.topOverlay() != second || closed != 1 {
		t.Fatal("timer did not close only the lower preview")
	}
	if ui.Update(1300*time.Millisecond) || closed != 1 {
		t.Fatal("stable overlay state repeatedly requested repaint or emitted close")
	}
}
