package fluidui

import "testing"

func TestReducedMotionScrollSnapsAndSettles(t *testing.T) {
	ui, w := scrollFixture(t, nil)
	ui.Wheel(20, 20, 0, 200)
	ui.StepScroll(.03)
	if w.ScrollY <= 0 || w.ScrollY >= 200 {
		t.Fatal("fixture did not start easing")
	}
	ui.ReducedMotion = true
	if !ui.StepScroll(.01) || w.ScrollY != 200 || w.scrollMotion.y.velocity != 0 {
		t.Fatal("preference change did not finish easing immediately")
	}
	ui.Wheel(20, 20, 0, 40)
	if w.ScrollY != 240 {
		t.Fatal("reduced-motion wheel did not move directly")
	}
	if err := ui.ScrollToSmooth(w.ID, 0, 100); err != nil || w.ScrollY != 100 {
		t.Fatal("programmatic scroll did not snap", err)
	}
	if ui.StepScroll(.2) {
		t.Fatal("settled scroll requested a repaint")
	}
}

func TestReducedMotionPreservesPullRefreshAndSnapsRelease(t *testing.T) {
	ui, w := scrollFixture(t, &ScrollAreaOptions{PullToRefresh: true})
	ui.ReducedMotion = true
	refreshes := 0
	w.OnEvent = func(e Event) {
		if e.Type == Refresh {
			refreshes++
		}
	}
	gesture(ui, ScrollBegin, -240, false)
	pull := scrollPull(w)
	if !pull.Armed {
		t.Fatal("direct manipulation no longer arms refresh")
	}
	ui.StepScroll(.05)
	if scrollPull(w).Distance != pull.Distance {
		t.Fatal("active finger pull snapped")
	}
	gesture(ui, ScrollEnd, 0, false)
	if refreshes != 1 || !scrollPull(w).Refreshing || w.scrollMotion.y.over != -refreshHold(w) {
		t.Fatal("release did not snap to the refresh hold")
	}
	if err := ui.FinishRefresh(w.ID); err != nil {
		t.Fatal(err)
	}
	if w.scrollMotion.y.over != 0 || ui.StepScroll(.1) {
		t.Fatal("refresh completion animated despite reduced motion")
	}
	ui.ReducedMotion = false
	gesture(ui, ScrollBegin, -40, false)
	gesture(ui, ScrollEnd, 0, false)
	ui.ReducedMotion = true
	if !ui.StepScroll(.01) || w.scrollMotion.y.over != 0 || ui.StepScroll(.01) {
		t.Fatal("in-flight rebound did not snap and settle")
	}
}
