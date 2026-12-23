package fluidui

import "testing"

// A layout between the events of one trackpad gesture re-anchors the scroller
// where the reader already is; that must not cancel the reader's gesture.
func TestMessageScrollerKeepsAGestureAcrossLayouts(t *testing.T) {
	ui, s := scrollerFixture(t, true)
	for i := 7; i <= 20; i++ {
		if err := s.Append(scrollerItem(fmtID("m", i), 50)); err != nil {
			t.Fatal(err)
		}
	}
	layoutAt(t, ui, 400, 180)
	start := s.State().Offset.Y
	view := ui.scrollViewport(s.viewport)
	x, y := view.X+20, view.Y+30
	ui.HandleScroll(ScrollInput{X: x, Y: y, Phase: ScrollBegin, Precise: true})
	for range 6 {
		ui.HandleScroll(ScrollInput{X: x, Y: y, DeltaY: -40, Phase: ScrollUpdate, Precise: true})
		layoutAt(t, ui, 400, 180) // a frame between events
	}
	ui.HandleScroll(ScrollInput{X: x, Y: y, Phase: ScrollEnd, Precise: true})
	for range 60 {
		ui.StepScroll(1.0 / 60)
	}
	layoutAt(t, ui, 400, 180)
	if moved := start - s.State().Offset.Y; moved < 6*40-1 {
		t.Fatalf("the gesture moved %.0f of %d pixels: layout cancelled it", moved, 6*40)
	}
}

func fmtID(prefix string, i int) string {
	return prefix + string(rune('a'+i))
}

// A slow swipe up from the end moves a pixel or so per event, inside the
// tail threshold; it must still leave the end rather than snap back to it.
func TestMessageScrollerSlowSwipeLeavesTheEnd(t *testing.T) {
	ui, s := scrollerFixture(t, true)
	for i := 7; i <= 20; i++ {
		if err := s.Append(scrollerItem(fmtID("m", i), 50)); err != nil {
			t.Fatal(err)
		}
	}
	layoutAt(t, ui, 400, 180)
	if !s.State().AtLatest {
		t.Fatal("fixture should start at the latest message")
	}
	start := s.State().Offset.Y
	view := ui.scrollViewport(s.viewport)
	x, y := view.X+20, view.Y+30
	ui.HandleScroll(ScrollInput{X: x, Y: y, DeltaY: -1, Phase: ScrollBegin, Precise: true})
	layoutAt(t, ui, 400, 180)
	for range 30 {
		ui.HandleScroll(ScrollInput{X: x, Y: y, DeltaY: -1, Phase: ScrollUpdate, Precise: true})
		layoutAt(t, ui, 400, 180)
	}
	ui.HandleScroll(ScrollInput{X: x, Y: y, Phase: ScrollEnd, Precise: true})
	layoutAt(t, ui, 400, 180)
	if moved := start - s.State().Offset.Y; moved < 30 {
		t.Fatalf("a slow swipe up moved %.0f pixels; it was snapped back to the end", moved)
	}
	if s.State().Following {
		t.Fatal("still following after the reader scrolled away")
	}
	// Coming back all the way resumes following.
	ui.HandleScroll(ScrollInput{X: x, Y: y, Phase: ScrollBegin, Precise: true})
	ui.HandleScroll(ScrollInput{X: x, Y: y, DeltaY: 400, Phase: ScrollUpdate, Precise: true})
	ui.HandleScroll(ScrollInput{X: x, Y: y, Phase: ScrollEnd, Precise: true})
	for range 120 {
		ui.StepScroll(1.0 / 60)
	}
	layoutAt(t, ui, 400, 180)
	if !s.State().Following {
		t.Fatalf("returning to the end did not resume following: %+v", s.State())
	}
}
