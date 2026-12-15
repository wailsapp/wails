package fluidui

import "testing"

func settlingUI(t *testing.T) (*UI, *dragSession) {
	t.Helper()
	u, _ := reorderRow(t, 100, 100)
	d := &dragSession{active: true}
	d.picture.shown = Rect{X: 300, Y: 200, W: 100, H: 100}
	d.picture.layer = &Renderer{}
	return u, d
}

func TestADragSettleEndsAndGivesTheWidgetBack(t *testing.T) {
	u, _ := settlingUI(t)
	u.settle = &dragSettle{target: "a"}
	u.settle.progress.step(0, u.AnimationTime, Transition{})
	w := u.byID["a"]
	own := .5
	w.Opacity = &own
	u.AnimationTime += .05
	if !u.stepDragSettle() {
		t.Fatal("it did not ask for a frame")
	}
	u.AnimationTime += .05
	u.stepDragSettle()
	if w.Opacity == &own {
		t.Fatal("the widget is not held back while the picture lands")
	}
	for range 40 {
		u.AnimationTime += .05
		u.stepDragSettle()
	}
	if u.settle != nil {
		t.Fatal("it never landed")
	}
	if w.Opacity != &own {
		t.Fatal("the widget did not get its own opacity back")
	}
}

func TestADragSettleGoesWithItsWidget(t *testing.T) {
	u, _ := settlingUI(t)
	u.settle = &dragSettle{target: "gone"}
	if !u.stepDragSettle() || u.settle != nil {
		t.Fatal("it stayed after its widget went")
	}
}

func TestReducedMotionHasNoSettle(t *testing.T) {
	u, _ := settlingUI(t)
	u.ReducedMotion = true
	u.settle = &dragSettle{target: "a"}
	u.stepDragSettle()
	if u.settle != nil {
		t.Fatal("it played")
	}
}

func TestAKeyboardDragHasNoPictureToSettle(t *testing.T) {
	u, d := settlingUI(t)
	d.keyboard = true
	u.beginDragSettle(d, "a")
	if u.settle != nil {
		t.Fatal("a keyboard drag settled")
	}
}
