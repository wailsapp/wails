package fluidui

import (
	"math"
	"testing"
)

func scrollFixture(t *testing.T, options *ScrollAreaOptions) (*UI, *Widget) {
	t.Helper()
	ui := NewUI()
	w := &Widget{ID: "scroll", Kind: ScrollAreaKind, Bounds: Rect{0, 0, 240, 180}, ContentHeight: 900, ScrollArea: options}
	addWidget(t, ui, w)
	return ui, w
}
func gesture(ui *UI, phase ScrollPhase, dy float64, momentum bool) {
	ui.HandleScroll(ScrollInput{X: 20, Y: 20, DeltaY: dy, Phase: phase, Precise: true, Momentum: momentum})
}
func settleScroll(t *testing.T, ui *UI, id string) ScrollState {
	t.Helper()
	for i := 0; i < 240; i++ {
		ui.StepScroll(1. / 120)
	}
	s, err := ui.ScrollState(id)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestScrollEasingIndependentOfFrameRate(t *testing.T) {
	var reference float64
	for _, hz := range []int{30, 60, 120} {
		ui, w := scrollFixture(t, nil)
		ui.Wheel(20, 20, 0, 320)
		if w.ScrollY != 0 {
			t.Fatal("coarse input jumped instead of easing")
		}
		for i := 0; i < hz/10; i++ {
			ui.StepScroll(1 / float64(hz))
		}
		if w.ScrollY <= 0 || w.ScrollY >= 320 {
			t.Fatalf("%dHz did not ease: %g", hz, w.ScrollY)
		}
		if reference != 0 && math.Abs(w.ScrollY-reference) > 1e-8 {
			t.Fatalf("frame-rate dependent: %g / %g", reference, w.ScrollY)
		}
		reference = w.ScrollY
		s := settleScroll(t, ui, w.ID)
		if s.Offset.Y != 320 || s.Active || ui.StepScroll(1./60) {
			t.Fatalf("did not stop invalidating at rest: %+v", s)
		}
	}
}

func TestScrollPreciseMomentumAndGestureOwnership(t *testing.T) {
	ui, w := scrollFixture(t, nil)
	other := &Widget{ID: "other", Kind: ScrollAreaKind, Bounds: Rect{300, 0, 240, 180}, ContentHeight: 900}
	addWidget(t, ui, other)
	gesture(ui, ScrollBegin, 12.5, false)
	if w.ScrollY != 12.5 {
		t.Fatalf("precise input scaled/eased: %g", w.ScrollY)
	}
	ui.HandleScroll(ScrollInput{X: 330, Y: 20, DeltaY: 17.5, Phase: ScrollUpdate, Precise: true})
	gesture(ui, ScrollEnd, 0, false)
	ui.HandleScroll(ScrollInput{X: 330, Y: 20, DeltaY: 10, Phase: ScrollBegin, Precise: true, Momentum: true})
	gesture(ui, ScrollEnd, 0, true)
	s := settleScroll(t, ui, w.ID)
	if s.Offset.Y != 40 || other.ScrollY != 0 {
		t.Fatalf("retargeted or added synthetic momentum: %+v other=%g", s, other.ScrollY)
	}
}

func TestScrollElasticResistanceAndHitTesting(t *testing.T) {
	ui, w := scrollFixture(t, nil)
	button := &Widget{ID: "child", Kind: ButtonKind, Parent: w.ID, Bounds: Rect{20, 10, 100, 30}}
	addWidget(t, ui, button)
	gesture(ui, ScrollBegin, -80, false)
	s, _ := ui.ScrollState(w.ID)
	if s.Offset.Y != 0 || s.Overscroll.Y >= 0 || s.Overscroll.Y <= -80 {
		t.Fatalf("missing resistance: %+v", s)
	}
	b, _ := ui.Bounds(button.ID)
	if b.Y != 10-s.Overscroll.Y {
		t.Fatalf("visual and hit bounds disagree: %+v / %+v", b, s)
	}
	if ui.hit(30, b.Y+5) != button || ui.hit(30, 15) == button {
		t.Fatal("hit testing did not move with bounce")
	}
	gesture(ui, ScrollUpdate, 80, false)
	s, _ = ui.ScrollState(w.ID)
	if s.Overscroll.Y != 0 || s.Offset.Y != 0 {
		t.Fatalf("reversal did not unwind raw displacement: %+v", s)
	}
	gesture(ui, ScrollUpdate, -500, false)
	gesture(ui, ScrollEnd, 0, false)
	s = settleScroll(t, ui, w.ID)
	if s.Overscroll.Y != 0 || s.Offset.Y != 0 || s.Active {
		t.Fatalf("spring did not settle: %+v", s)
	}
}

func TestPullRefreshReleaseHoldCompletion(t *testing.T) {
	ui, w := scrollFixture(t, &ScrollAreaOptions{PullToRefresh: true})
	refreshes := 0
	w.OnEvent = func(e Event) {
		if e.Type == Refresh {
			refreshes++
			s, _ := ui.ScrollState(w.ID)
			if !s.Pull.Refreshing || e.Value != s.Pull {
				t.Fatal("refresh callback saw stale state")
			}
		}
	}
	gesture(ui, ScrollBegin, -240, false)
	s, _ := ui.ScrollState(w.ID)
	if !s.Pull.Armed || s.Pull.Progress != 1 || refreshes != 0 {
		t.Fatalf("arming: %+v count=%d", s, refreshes)
	}
	gesture(ui, ScrollEnd, 0, false)
	gesture(ui, ScrollEnd, 0, false)
	gesture(ui, ScrollBegin, -200, true)
	gesture(ui, ScrollEnd, 0, true)
	s = settleScroll(t, ui, w.ID)
	if refreshes != 1 || !s.Pull.Refreshing || s.Overscroll.Y != -48 || s.Offset.Y != 0 {
		t.Fatalf("refresh hold: %+v count=%d", s, refreshes)
	}
	if ui.StepScroll(1. / 60) {
		t.Fatal("stable hold invalidated rendering")
	}
	if err := ui.FinishRefresh(w.ID); err != nil {
		t.Fatal(err)
	}
	_ = ui.FinishRefresh(w.ID)
	s = settleScroll(t, ui, w.ID)
	if s.Active || s.Overscroll.Y != 0 || s.Pull.Refreshing {
		t.Fatalf("completion: %+v", s)
	}
	gesture(ui, ScrollBegin, -240, false)
	gesture(ui, ScrollEnd, 0, false)
	if refreshes != 2 {
		t.Fatalf("next deliberate pull did not refresh: %d", refreshes)
	}
}

func TestPullRefreshDoesNotFireForCancelledDisarmedOrMomentum(t *testing.T) {
	for _, mode := range []string{"cancel", "focus", "reverse", "momentum", "hidden", "disabled"} {
		t.Run(mode, func(t *testing.T) {
			ui, w := scrollFixture(t, &ScrollAreaOptions{PullToRefresh: true})
			count := 0
			w.OnEvent = func(e Event) {
				if e.Type == Refresh {
					count++
				}
			}
			gesture(ui, ScrollBegin, -240, mode == "momentum")
			switch mode {
			case "cancel":
				gesture(ui, ScrollCancel, 0, false)
			case "focus":
				ui.CancelPointer()
			case "reverse":
				gesture(ui, ScrollUpdate, 240, false)
			case "hidden":
				w.Hidden = true
				ui.StepScroll(1. / 60)
			case "disabled":
				w.Disabled = true
				ui.StepScroll(1. / 60)
			}
			gesture(ui, ScrollEnd, 0, mode == "momentum")
			s := settleScroll(t, ui, w.ID)
			if count != 0 || s.Pull.Refreshing || s.Active {
				t.Fatalf("unwanted refresh/motion: count=%d state=%+v", count, s)
			}
		})
	}
}

func TestScrollNestedBoundaryAndRefreshPriority(t *testing.T) {
	ui, outer := scrollFixture(t, nil)
	inner := &Widget{ID: "inner", Kind: ScrollAreaKind, Parent: outer.ID, Bounds: Rect{10, 10, 180, 100}, ContentHeight: 400}
	addWidget(t, ui, inner)
	_ = ui.ScrollTo(inner.ID, 0, 300)
	gesture(ui, ScrollBegin, 40, false)
	gesture(ui, ScrollEnd, 0, false)
	if outer.ScrollY != 40 {
		t.Fatal("inner boundary did not bubble")
	}
	_ = ui.ScrollTo(inner.ID, 0, 0)
	_ = ui.ScrollTo(outer.ID, 0, 0)
	inner.ScrollArea = &ScrollAreaOptions{PullToRefresh: true}
	gesture(ui, ScrollBegin, -240, false)
	gesture(ui, ScrollEnd, 0, false)
	s, _ := ui.ScrollState(inner.ID)
	if !s.Pull.Refreshing || outer.ScrollY != 0 {
		t.Fatal("outer stole refresh pull")
	}
}

func TestScrollLayoutAndProgrammaticInterruption(t *testing.T) {
	ui, w := scrollFixture(t, nil)
	ui.Wheel(20, 20, 0, 400)
	ui.StepScroll(.05)
	old := w.ScrollY
	for i := 0; i < 12; i++ {
		if err := ui.Layout(Rect{W: 240, H: 180}); err != nil {
			t.Fatal(err)
		}
		ui.StepScroll(1. / 60)
	}
	if w.ScrollY <= old {
		t.Fatal("layout cancelled animation")
	}
	w.ContentHeight = 200
	ui.StepScroll(.1)
	s := settleScroll(t, ui, w.ID)
	if s.Offset.Y != 20 || s.Active {
		t.Fatalf("extent change did not clamp: %+v", s)
	}
	w.ContentHeight = 900
	_ = ui.ScrollToSmooth(w.ID, 0, 500)
	ui.StepScroll(.05)
	_ = ui.ScrollTo(w.ID, 0, 30)
	s = settleScroll(t, ui, w.ID)
	if s.Offset.Y != 30 || s.Active {
		t.Fatalf("immediate scroll failed to interrupt: %+v", s)
	}
	_ = ui.ScrollToSmooth(w.ID, 0, 500)
	ui.StepScroll(.05)
	gesture(ui, ScrollBegin, 1, false)
	position := w.ScrollY
	gesture(ui, ScrollEnd, 0, false)
	s = settleScroll(t, ui, w.ID)
	if s.Offset.Y != position {
		t.Fatal("precise input retained old eased target")
	}
}

func TestScrollShortContentReducedMotionAndDisabledElasticity(t *testing.T) {
	ui, w := scrollFixture(t, &ScrollAreaOptions{PullToRefresh: true, Behavior: ScrollInstant})
	w.ContentHeight = 0
	gesture(ui, ScrollBegin, -240, false)
	gesture(ui, ScrollEnd, 0, false)
	s, _ := ui.ScrollState(w.ID)
	if !s.Pull.Refreshing || s.Overscroll.Y != -48 {
		t.Fatalf("short content refresh: %+v", s)
	}
	_ = ui.FinishRefresh(w.ID)
	s, _ = ui.ScrollState(w.ID)
	if s.Overscroll.Y != 0 {
		t.Fatal("reduced motion completion animated")
	}
	w.ScrollArea = &ScrollAreaOptions{Behavior: ScrollInstant, VerticalElasticity: ScrollElasticNone}
	ui.Wheel(20, 20, 0, -500)
	s, _ = ui.ScrollState(w.ID)
	if s.Overscroll.Y != 0 {
		t.Fatal("disabled elasticity bounced")
	}
	w.ContentHeight = 900
	ui.Wheel(20, 20, 0, 100)
	if w.ScrollY != 100 {
		t.Fatal("instant behaviour eased")
	}
}

func TestScrollRejectsInvalidInputAndSupportsRefreshCallbackCompletion(t *testing.T) {
	ui, w := scrollFixture(t, &ScrollAreaOptions{PullToRefresh: true})
	for _, v := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		if ui.HandleScroll(ScrollInput{X: v, DeltaY: 100}) || ui.HandleScroll(ScrollInput{DeltaY: v}) || ui.StepScroll(v) {
			t.Fatal("accepted nonfinite input")
		}
		if ui.ScrollToSmooth(w.ID, 0, v) == nil {
			t.Fatal("accepted nonfinite target")
		}
	}
	if _, err := ui.ScrollState("missing"); err == nil {
		t.Fatal("accepted missing scroll area")
	}
	if ui.FinishRefresh("missing") == nil {
		t.Fatal("accepted missing refresh target")
	}
	w.OnEvent = func(e Event) {
		if e.Type == Refresh {
			_ = ui.FinishRefresh(w.ID)
		}
	}
	gesture(ui, ScrollBegin, -240, false)
	gesture(ui, ScrollEnd, 0, false)
	s := settleScroll(t, ui, w.ID)
	if s.Active || s.Pull.Refreshing {
		t.Fatalf("callback completion was overwritten: %+v", s)
	}
}

func TestScrollUnphasedWheelEndsOnIdle(t *testing.T) {
	ui, w := scrollFixture(t, &ScrollAreaOptions{PullToRefresh: true})
	refreshes := 0
	w.OnEvent = func(e Event) {
		if e.Type == Refresh {
			refreshes++
		}
	}
	ui.Wheel(20, 20, 0, -240)
	ui.StepScroll(.1)
	if refreshes != 0 {
		t.Fatal("refreshed while wheel was active")
	}
	ui.StepScroll(.05)
	if refreshes != 1 {
		t.Fatal("idle did not release unphased input")
	}
}

func TestScrollDoesNotBubbleToOverlappingSibling(t *testing.T) {
	ui, back := scrollFixture(t, nil)
	front := &Widget{ID: "front", Kind: ScrollAreaKind, Bounds: Rect{0, 0, 200, 100}, ContentHeight: 300}
	addWidget(t, ui, front)
	_ = ui.ScrollTo(front.ID, 0, 200)
	gesture(ui, ScrollBegin, 80, false)
	if back.ScrollY != 0 {
		t.Fatal("boundary scrolled an unrelated view underneath")
	}
}

func TestScrollHorizontalKeyboardAndScrollbarInterruptions(t *testing.T) {
	ui, w := scrollFixture(t, nil)
	w.ContentWidth = 800
	ui.HandleScroll(ScrollInput{X: 20, Y: 20, DeltaX: -80, Phase: ScrollBegin, Precise: true})
	s, _ := ui.ScrollState(w.ID)
	if s.Overscroll.X >= 0 || s.Offset.X != 0 {
		t.Fatal("horizontal edge did not resist")
	}
	gesture(ui, ScrollEnd, 0, false)
	settleScroll(t, ui, w.ID)
	ui.setFocus(w, false)
	ui.KeyDown(KeyRight, false)
	if w.ScrollX != 0 {
		t.Fatal("keyboard jumped instead of easing")
	}
	ui.StepScroll(.05)
	_, thumb, ok := ui.scrollBar(w, true)
	if !ok {
		t.Fatal("no horizontal scrollbar")
	}
	ui.PointerDown(thumb.X+3, thumb.Y+3)
	ui.PointerMove(300, thumb.Y+3)
	ui.PointerUp(300, thumb.Y+3)
	position := w.ScrollX
	s = settleScroll(t, ui, w.ID)
	if position == 0 || s.Offset.X != position || s.Active {
		t.Fatalf("scrollbar failed to interrupt: %+v", s)
	}
}

func TestScrollProgrammaticInterruptionDiscardsNativeMomentumTail(t *testing.T) {
	ui, w := scrollFixture(t, nil)
	gesture(ui, ScrollBegin, 40, false)
	gesture(ui, ScrollEnd, 0, false)
	_ = ui.ScrollTo(w.ID, 0, 20)
	gesture(ui, ScrollBegin, 60, true)
	gesture(ui, ScrollEnd, 0, true)
	s := settleScroll(t, ui, w.ID)
	if s.Offset.Y != 20 {
		t.Fatal("orphaned native momentum revived an interrupted gesture")
	}
}
