package animations

import (
	"math"
	"testing"
)

func near(t *testing.T, got, want, tolerance float64) {
	t.Helper()
	if math.IsNaN(got) || math.Abs(got-want) > tolerance {
		t.Fatalf("got %v, want %v (tolerance %v)", got, want, tolerance)
	}
}

func TestCubicBezierEndpointsAndMidpoint(t *testing.T) {
	ease := CubicBezier(.42, 0, .58, 1)
	near(t, ease(0), 0, 1e-9)
	near(t, ease(1), 1, 1e-9)
	near(t, ease(.5), .5, 1e-3)
	// CSS ease-out at halfway is about 0.684; a browser reference value.
	near(t, EaseOut(.5), .684, .02)
	if !(ease(.25) < ease(.5) && ease(.5) < ease(.75)) {
		t.Fatal("easing must be monotonic")
	}
}

func TestCubicBezierInvalidFallsBackToLinear(t *testing.T) {
	for _, e := range []Easing{
		CubicBezier(-1, 0, .5, 1),
		CubicBezier(.2, 0, 2, 1),
		CubicBezier(math.NaN(), 0, .5, 1),
	} {
		near(t, e(.3), .3, 1e-9)
	}
}

func TestSteps(t *testing.T) {
	end := Steps(4, StepJumpEnd)
	near(t, end(0), 0, 1e-9)
	near(t, end(.24), 0, 1e-9)
	near(t, end(.26), .25, 1e-9)
	near(t, end(.99), .75, 1e-9)
	near(t, end(1), 1, 1e-9)

	start := Steps(4, StepJumpStart)
	near(t, start(0), .25, 1e-9)
	near(t, start(.24), .25, 1e-9)
	near(t, start(.26), .5, 1e-9)

	none := Steps(4, StepJumpNone)
	near(t, none(0), 0, 1e-9)
	near(t, none(.25), 1.0/3.0, 1e-3)
	near(t, none(1), 1, 1e-9)

	both := Steps(4, StepJumpBoth)
	near(t, both(0), .2, 1e-9)
	near(t, both(1), 1, 1e-9)
}

func TestEasingPresetsOvershoot(t *testing.T) {
	if BackOut(0)(.7) <= 1 {
		t.Fatal("back-out should overshoot")
	}
	if ElasticOut(0, 0)(.2) <= 1 {
		t.Fatal("elastic-out should overshoot")
	}
	if BounceOut(.5) <= 0 {
		t.Fatal("bounce should be positive")
	}
}
