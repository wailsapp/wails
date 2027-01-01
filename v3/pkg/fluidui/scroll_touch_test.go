package fluidui

import "testing"

func TestScrollTouchTapDragRefreshAndCancel(t *testing.T) {
	ui, w := scrollFixture(t, &ScrollAreaOptions{PullToRefresh: true})
	button := &Widget{ID: "button", Kind: ButtonKind, Parent: w.ID, Bounds: Rect{10, 10, 100, 36}}
	addWidget(t, ui, button)
	clicks, refreshes := 0, 0
	ui.OnEvent = func(e Event) {
		if e.Type == Click {
			clicks++
		}
		if e.Type == Refresh {
			refreshes++
		}
	}
	ui.TouchDown(30, 30)
	ui.TouchMove(30, 32)
	ui.TouchUp(30, 32)
	if clicks != 1 {
		t.Fatal("tap stopped activating button")
	}
	ui.TouchDown(30, 30)
	ui.TouchMove(30, 270)
	s, _ := ui.ScrollState(w.ID)
	if !s.Pull.Armed {
		t.Fatalf("finger pull did not arm: %+v", s)
	}
	ui.TouchUp(30, 270)
	if clicks != 1 || refreshes != 1 {
		t.Fatalf("drag clicked or missed refresh: clicks=%d refreshes=%d", clicks, refreshes)
	}
	_ = ui.FinishRefresh(w.ID)
	settleScroll(t, ui, w.ID)
	ui.TouchDown(30, 30)
	ui.TouchMove(30, 270)
	ui.CancelPointer()
	ui.TouchUp(30, 270)
	if refreshes != 1 {
		t.Fatal("cancelled touch refreshed")
	}
}

func TestScrollTouchPreservesSliderCapture(t *testing.T) {
	ui, w := scrollFixture(t, nil)
	slider := &Widget{ID: "slider", Kind: SliderKind, Parent: w.ID, Bounds: Rect{10, 10, 180, 30}, Min: 0, Max: 100, Step: 1, Value: 30}
	addWidget(t, ui, slider)
	ui.TouchDown(30, 20)
	ui.TouchMove(120, 22)
	ui.TouchUp(120, 22)
	s, _ := ui.ScrollState(w.ID)
	if slider.Value < 50 || s.Offset.Y != 0 || s.Overscroll.Y != 0 {
		t.Fatalf("touch scrolling stole slider: value=%g state=%+v", slider.Value, s)
	}
}
