package animations

import (
	"math"
	"testing"
)

func TestTweenSamplesAndSettles(t *testing.T) {
	anim := Tween(NewProps().WithOpacity(0), NewProps().WithOpacity(1).WithY(0), TweenTransition(.3, Linear))
	runner := NewRunner(0, NewProps().WithOpacity(0), anim)
	if p, done := runner.Step(0); done || p.Opacity != 0 {
		t.Fatalf("start = %+v done=%v", p, done)
	}
	if p, _ := runner.Step(.15); math.Abs(p.Opacity-.5) > 1e-9 {
		t.Fatalf("mid opacity = %v", p.Opacity)
	}
	if p, done := runner.Step(.3); !done || p.Opacity != 1 {
		t.Fatalf("end = %+v done=%v", p, done)
	}
}

func TestTweenDelayAndSnap(t *testing.T) {
	tr := TweenTransition(.1, Linear)
	tr.Delay = .5
	runner := NewRunner(0, NewProps().WithOpacity(0), Tween(NewProps().WithOpacity(0), NewProps().WithOpacity(1), tr))
	if p, done := runner.Step(.4); done || p.Opacity != 0 {
		t.Fatalf("delay sample = %+v done=%v", p, done)
	}
	if p, _ := runner.Step(.55); math.Abs(p.Opacity-.5) > 1e-9 {
		t.Fatalf("post-delay opacity = %v", p.Opacity)
	}

	snap := NewRunner(0, NewProps().WithOpacity(0), Tween(NewProps().WithOpacity(0), NewProps().WithOpacity(1), SnapTransition()))
	if p, done := snap.Step(0); !done || p.Opacity != 1 {
		t.Fatalf("snap = %+v done=%v", p, done)
	}
}

func TestTweenRepeatReverse(t *testing.T) {
	tr := TweenTransition(.1, Linear)
	tr.Repeat = 1
	tr.RepeatType = RepeatReverse
	runner := NewRunner(0, NewProps(), Tween(NewProps().WithY(0), NewProps().WithY(10), tr))
	if p, _ := runner.Step(.05); math.Abs(p.Y-5) > 1e-9 {
		t.Fatalf("first half Y = %v", p.Y)
	}
	if p, done := runner.Step(.15); done || math.Abs(p.Y-5) > 1e-9 {
		t.Fatalf("mirrored Y = %v done=%v", p.Y, done)
	}
	if p, done := runner.Step(.2); !done || p.Y != 0 {
		t.Fatalf("reversed repeat ended at %v done=%v, want start value", p.Y, done)
	}
}

func TestKeyframesInheritOmittedProperties(t *testing.T) {
	anim := KeyframeAnimation(TweenTransition(1, Linear),
		Keyframe{At: 0, Props: NewProps().WithY(0)},
		Keyframe{At: .5, Props: NewProps().WithOpacity(0)},
		Keyframe{At: 1, Props: NewProps().WithY(100)},
	)
	runner := NewRunner(0, NewProps(), anim)
	if p, _ := runner.Step(.5); p.Y != 0 || p.Opacity != 0 {
		t.Fatalf("middle = %+v", p)
	}
	if p, _ := runner.Step(.75); math.Abs(p.Y-50) > 1e-9 || p.Opacity != 0 {
		t.Fatalf("three quarter = %+v", p)
	}
}

func TestSpringRunnerSettlesOnTarget(t *testing.T) {
	anim := Tween(NewProps().WithY(0), NewProps().WithY(100), SpringTransition(SpringStiff()))
	runner := NewRunner(0, NewProps(), anim)
	deadline := anim.Duration()
	if deadline <= 0 {
		t.Fatal("spring should have a bounded deadline")
	}
	p, done := runner.Step(deadline)
	if !done {
		t.Fatalf("spring not done by %v", deadline)
	}
	if math.Abs(p.Y-100) > .5 {
		t.Fatalf("spring Y = %v", p.Y)
	}
}

func TestRetargetStartsAtDisplayedValue(t *testing.T) {
	anim := Tween(NewProps().WithY(0), NewProps().WithY(100), TweenTransition(1, Linear))
	runner := NewRunner(0, NewProps(), anim)
	current, _ := runner.Step(.4)
	if math.Abs(current.Y-40) > 1e-9 {
		t.Fatalf("current Y = %v", current.Y)
	}
	runner.Retarget(.4, NewProps().WithY(0))
	if next, done := runner.Step(.4); done || math.Abs(next.Y-40) > 1e-9 {
		t.Fatalf("retarget jumped to %v done=%v", next.Y, done)
	}
	if next, _ := runner.Step(.9); math.Abs(next.Y-20) > 1e-6 {
		t.Fatalf("retargeted value = %v", next.Y)
	}
}

func TestDurationFiniteAndInfinite(t *testing.T) {
	tr := TweenTransition(.2, Linear)
	tr.Repeat = 2
	tr.RepeatDelay = .1
	anim := Tween(NewProps(), NewProps(), tr)
	near(t, anim.Duration(), .2+2*(.2+.1), 1e-9)
	tr.Repeat = -1
	near(t, Tween(NewProps(), NewProps(), tr).Duration(), -1, 0)
}
