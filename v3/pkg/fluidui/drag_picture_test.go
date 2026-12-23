package fluidui

import "testing"

func liftedPicture(t *testing.T, reduced bool) *UI {
	t.Helper()
	u := NewUI()
	u.ReducedMotion = reduced
	u.drag = &dragSession{active: true}
	u.drag.picture.lift.step(0, u.AnimationTime, Transition{})
	return u
}

func TestADragPictureLiftsOverTime(t *testing.T) {
	u := liftedPicture(t, false)
	for range 2 { // the first only sets it off
		u.AnimationTime += .016
		if !u.stepDragPicture() {
			t.Fatal("it did not ask for the next frame, so a resting pointer would stall it")
		}
	}
	if got := u.drag.picture.lift.value; got <= 0 || got >= 1 {
		t.Fatalf("after two frames it is at %v", got)
	}
	for range 120 {
		u.AnimationTime += .016
		u.stepDragPicture()
	}
	if got := u.drag.picture.lift.value; got != 1 {
		t.Fatalf("it settled at %v", got)
	}
	if u.stepDragPicture() {
		t.Fatal("it asks for frames after settling")
	}
}

func TestReducedMotionLiftsADragPictureAtOnce(t *testing.T) {
	u := liftedPicture(t, true)
	u.AnimationTime += .016
	u.stepDragPicture()
	if got := u.drag.picture.lift.value; got != 1 {
		t.Fatalf("it is at %v", got)
	}
}

func TestADragWithNoPictureDoesNotAnimate(t *testing.T) {
	u := NewUI()
	u.drag = &dragSession{active: true}
	if u.stepDragPicture() {
		t.Fatal("it asked for a frame with nothing to show")
	}
}
