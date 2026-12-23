package animations

import "testing"

func TestSequenceSeekIsDeterministic(t *testing.T) {
	tl := NewSequence()
	var a, b float64
	tl.Add(0, Tween(NewProps().WithOpacity(0), NewProps().WithOpacity(1), TweenTransition(1, Linear)), func(p Props) { a = p.Opacity })
	tl.Add(.5, Tween(NewProps().WithY(0), NewProps().WithY(100), TweenTransition(.5, Linear)), func(p Props) { b = p.Y })
	tl.Pause()

	tl.Seek(.25)
	near(t, a, .25, 1e-9)
	if b != 0 {
		t.Fatalf("second track ran early: %v", b)
	}
	tl.Seek(1)
	near(t, a, 1, 1e-9)
	near(t, b, 100, 1e-9)
	tl.Seek(.75)
	near(t, a, .75, 1e-9)
	near(t, b, 50, 1e-9)
}

func TestSequenceAdvanceAndLabels(t *testing.T) {
	tl := NewSequence()
	tl.Label("wipe", .4)
	var at float64
	tl.AddAt("wipe", Tween(NewProps(), NewProps().WithX(10), TweenTransition(.2, Linear)), func(p Props) { at = p.X })
	near(t, tl.Duration(), .6, 1e-9)
	tl.Advance(.5)
	near(t, at, 5, 1e-9)
	tl.Advance(.2)
	near(t, at, 10, 1e-9)
	if !tl.AtEnd() {
		t.Fatal("timeline should be at end")
	}
}

func TestPausedTimelineReportsIdle(t *testing.T) {
	tl := NewSequence()
	tl.Add(0, Tween(NewProps(), NewProps().WithX(1), TweenTransition(.2, Linear)), func(Props) {})
	tl.Advance(.1)
	tl.Pause()
	if tl.Advance(.1) {
		t.Fatal("paused timeline requested work")
	}
	tl.Play()
	if !tl.Advance(.1) {
		t.Fatal("playing timeline did not request work")
	}
}

func TestSequenceStaggerAndRelative(t *testing.T) {
	tl := NewSequence()
	values := make([]float64, 3)
	tl.AddStagger(3, 0, .1, Tween(NewProps(), NewProps().WithY(1), TweenTransition(.1, Linear)), func(i int, p Props) { values[i] = p.Y })
	tl.AddRelative(0, Tween(NewProps(), NewProps().WithX(1), TweenTransition(.1, Linear)), func(p Props) {})
	if d := tl.Duration(); d < .35 {
		t.Fatalf("duration = %v", d)
	}
	tl.Seek(.15)
	if values[0] != 1 || values[1] < .49 || values[1] > .51 {
		t.Fatalf("stagger values = %v", values)
	}
}

func TestVariantResolutionAndGesturePriority(t *testing.T) {
	spec := VariantSpec{
		Variants: Variants{
			"rest":  NewProps().WithOpacity(1),
			"hover": NewProps().WithOpacity(.9).WithScale(1.05),
			"tap":   NewProps().WithScale(.95),
		},
		Animate:    "rest",
		WhileHover: "hover",
		WhileTap:   "tap",
	}
	if spec.Target(true, false, false, false) != "hover" {
		t.Fatal("hover should win over rest")
	}
	if spec.Target(true, true, false, false) != "tap" {
		t.Fatal("tap should win over hover")
	}
	p := spec.Resolve("hover")
	if p.Opacity != .9 || p.ScaleX != 1.05 || p.ScaleY != 1.05 {
		t.Fatalf("resolved = %+v", p)
	}
	o := Orchestration{DelayChildren: .1, StaggerChildren: .05}
	near(t, o.ChildDelay(2, 4), .2, 1e-9)
	o.StaggerDirection = -1
	near(t, o.ChildDelay(0, 4), .25, 1e-9)
}

func TestFlip(t *testing.T) {
	flip := Flip{First: Rect{X: 10, Y: 20, W: 100, H: 40}, Last: Rect{X: 30, Y: 50, W: 50, H: 20}}
	p := flip.Inverted()
	if p.X != -20 || p.Y != -30 || p.ScaleX != 2 || p.ScaleY != 2 {
		t.Fatalf("inverted = %+v", p)
	}
	view := NewFlipView(0, flip.First, flip.Last, TweenTransition(.2, Linear))
	if got := view.Step(.1); got.X >= 0 {
		t.Fatalf("mid flip = %+v", got)
	}
	if got := view.Step(.2); got.X != 0 || got.ScaleX != 1 {
		t.Fatalf("settled flip = %+v", got)
	}
}

func TestScrollLink(t *testing.T) {
	link := ScrollLink{Start: 100, End: 200, From: 0, To: 1, Clamp: true}
	near(t, link.Value(150), .5, 1e-9)
	near(t, link.Value(50), 0, 1e-9)
	near(t, link.Value(250), 1, 1e-9)
	if ScrollProgress(50, 0) != 0 {
		t.Fatal("non-scrollable progress must be zero")
	}
	var tracker ScrollVelocityTracker
	tracker.Sample(0, 0, 0)
	if v := tracker.Sample(100, 1, 1); v != 100 {
		t.Fatalf("velocity = %v", v)
	}
}
