package animations

import "math"

// Easing maps normalised progress to eased progress. Easing functions may
// overshoot outside [0,1] (for example BackOut), which is useful for spring-like
// entrances. A nil Easing is linear.
type Easing func(t float64) float64

// Apply evaluates ease at t, treating nil as linear and clamping only the
// input progress, not the output.
func Apply(ease Easing, t float64) float64 {
	t = clamp01(t)
	if ease == nil {
		return t
	}
	return ease(t)
}

func clamp01(v float64) float64 {
	if math.IsNaN(v) {
		return 0
	}
	return math.Min(1, math.Max(0, v))
}

// Linear is the identity easing.
func Linear(t float64) float64 { return t }

var (
	// Ease and the EaseIn/EaseOut/EaseInOut presets match the CSS keywords.
	Ease       = CubicBezier(.25, .1, .25, 1)
	EaseIn     = CubicBezier(.42, 0, 1, 1)
	EaseOut    = CubicBezier(0, 0, .58, 1)
	EaseInOut  = CubicBezier(.42, 0, .58, 1)
	EaseSine   = CubicBezier(.37, 0, .63, 1)
	EaseQuad   = CubicBezier(.11, 0, .5, 0)
	EaseCubic  = CubicBezier(.32, 0, .67, 0)
	EaseQuart  = CubicBezier(.5, 0, .75, 0)
	EaseQuint  = CubicBezier(.64, 0, .78, 0)
	EaseExpo   = CubicBezier(.7, 0, .84, 0)
	EaseCirc   = CubicBezier(.55, 0, 1, .45)
	EaseBack   = CubicBezier(.36, 0, .66, -.56)
	EaseStrong = CubicBezier(.4, 0, .2, 1)
)

// PowerIn returns t^exponent. Exponent 2, 3 and 5 are the common quad, cubic
// and quint variants; the exponent must be positive.
func PowerIn(exponent float64) Easing {
	return func(t float64) float64 { return math.Pow(t, exponent) }
}

// PowerOut returns 1-(1-t)^exponent.
func PowerOut(exponent float64) Easing {
	return func(t float64) float64 { return 1 - math.Pow(1-t, exponent) }
}

// PowerInOut is an ease-in-out power curve.
func PowerInOut(exponent float64) Easing {
	return func(t float64) float64 {
		if t < .5 {
			return math.Pow(2*t, exponent) / 2
		}
		return 1 - math.Pow(2-2*t, exponent)/2
	}
}

// SmoothStep is the cubic Hermite ease 3t²−2t³ (CSS "smoothstep").
func SmoothStep(t float64) float64 { return t * t * (3 - 2*t) }

// SineIn, SineOut and SineInOut are the sine easing family.
func SineIn(t float64) float64    { return 1 - math.Cos(t*math.Pi/2) }
func SineOut(t float64) float64   { return math.Sin(t * math.Pi / 2) }
func SineInOut(t float64) float64 { return -(math.Cos(math.Pi*t) - 1) / 2 }

// ExpoIn, ExpoOut and ExpoInOut are the exponential easing family.
func ExpoIn(t float64) float64 {
	if t == 0 {
		return 0
	}
	return math.Pow(2, 10*t-10)
}
func ExpoOut(t float64) float64 {
	if t == 1 {
		return 1
	}
	return 1 - math.Pow(2, -10*t)
}
func ExpoInOut(t float64) float64 {
	if t == 0 {
		return 0
	}
	if t == 1 {
		return 1
	}
	if t < .5 {
		return math.Pow(2, 20*t-10) / 2
	}
	return (2 - math.Pow(2, -20*t+10)) / 2
}

// CircIn, CircOut and CircInOut are the circular easing family.
func CircIn(t float64) float64  { return 1 - math.Sqrt(1-math.Pow(t, 2)) }
func CircOut(t float64) float64 { return math.Sqrt(1 - math.Pow(t-1, 2)) }
func CircInOut(t float64) float64 {
	if t < .5 {
		return (1 - math.Sqrt(1-math.Pow(2*t, 2))) / 2
	}
	return (math.Sqrt(1-math.Pow(-2*t+2, 2)) + 1) / 2
}

// BackIn, BackOut and BackInOut overshoot before settling, like CSS's
// cubic-bezier back curves. overshoot is the extra amount; 1.70158 is the
// classic value.
func BackIn(overshoot float64) Easing {
	if overshoot == 0 {
		overshoot = 1.70158
	}
	c := overshoot
	return func(t float64) float64 { return (c+1)*t*t*t - c*t*t }
}

func BackOut(overshoot float64) Easing {
	if overshoot == 0 {
		overshoot = 1.70158
	}
	c := overshoot
	return func(t float64) float64 { return 1 + (c+1)*math.Pow(t-1, 3) + c*math.Pow(t-1, 2) }
}

func BackInOut(overshoot float64) Easing {
	if overshoot == 0 {
		overshoot = 1.70158
	}
	c := overshoot * 1.525
	return func(t float64) float64 {
		if t < .5 {
			return math.Pow(2*t, 2) * ((c+1)*2*t - c) / 2
		}
		return (math.Pow(2*t-2, 2)*((c+1)*(t*2-2)+c) + 2) / 2
	}
}

// ElasticIn, ElasticOut and ElasticInOut are the classic elastic curves.
// amplitude controls overshoot (1 is the default) and period controls the
// oscillation period in normalised time.
func ElasticIn(amplitude, period float64) Easing {
	if amplitude <= 0 {
		amplitude = 1
	}
	if period <= 0 {
		period = .3
	}
	return func(t float64) float64 {
		if t == 0 || t == 1 {
			return t
		}
		a, p := amplitude, period
		if a < 1 {
			a = 1
			p = period
		}
		s := p / (2 * math.Pi) * math.Asin(1/a)
		return -a * math.Pow(2, 10*(t-1)) * math.Sin((t-1-s)*(2*math.Pi)/p)
	}
}

func ElasticOut(amplitude, period float64) Easing {
	if amplitude <= 0 {
		amplitude = 1
	}
	if period <= 0 {
		period = .3
	}
	return func(t float64) float64 {
		if t == 0 || t == 1 {
			return t
		}
		a, p := amplitude, period
		if a < 1 {
			a = 1
			p = period
		}
		s := p / (2 * math.Pi) * math.Asin(1/a)
		return a*math.Pow(2, -10*t)*math.Sin((t-s)*(2*math.Pi)/p) + 1
	}
}

func ElasticInOut(amplitude, period float64) Easing {
	if amplitude <= 0 {
		amplitude = 1
	}
	if period <= 0 {
		period = .3
	}
	return func(t float64) float64 {
		if t == 0 || t == 1 {
			return t
		}
		a, p := amplitude, period
		if a < 1 {
			a = 1
			p = period
		}
		s := p / (4 * math.Pi) * math.Asin(1/a)
		if t < .5 {
			return -.5 * a * math.Pow(2, 20*t-10) * math.Sin((20*t-11.125-s)*(2*math.Pi)/p)
		}
		return a*.5*math.Pow(2, -20*t+10)*math.Sin((20*t-11.125-s)*(2*math.Pi)/p) + 1
	}
}

// BounceOut is the standard four-segment bounce curve.
func BounceOut(t float64) float64 {
	const n, d = 7.5625, 2.75
	switch {
	case t < 1/d:
		return n * t * t
	case t < 2/d:
		t -= 1.5 / d
		return n*t*t + .75
	case t < 2.5/d:
		t -= 2.25 / d
		return n*t*t + .9375
	default:
		t -= 2.625 / d
		return n*t*t + .984375
	}
}

func BounceIn(t float64) float64 { return 1 - BounceOut(1-t) }
func BounceInOut(t float64) float64 {
	if t < .5 {
		return (1 - BounceOut(1-2*t)) / 2
	}
	return (1 + BounceOut(2*t-1)) / 2
}

// StepPosition selects where a stepped easing jumps, matching CSS
// Easing Functions Level 2.
type StepPosition uint8

const (
	StepJumpEnd StepPosition = iota
	StepJumpStart
	StepJumpNone
	StepJumpBoth
)

// Steps returns the CSS steps(count, position) easing. The count is clamped to
// at least one (two for jump-none, which has no jumps at either endpoint).
func Steps(count int, position StepPosition) Easing {
	if count < 1 {
		count = 1
	}
	if position == StepJumpNone && count < 2 {
		count = 2
	}
	n := float64(count)
	return func(t float64) float64 {
		t = clamp01(t)
		if t <= 0 {
			switch position {
			case StepJumpStart:
				return 1 / n
			case StepJumpBoth:
				return 1 / (n + 1)
			}
			return 0
		}
		if t >= 1 {
			return 1
		}
		switch position {
		case StepJumpStart:
			return math.Min(1, (math.Floor(t*n)+1)/n)
		case StepJumpNone:
			return math.Min(1, math.Floor(t*n)/(n-1))
		case StepJumpBoth:
			return math.Min(1, (math.Floor(t*n)+1)/(n+1))
		default:
			return math.Floor(t*n) / n
		}
	}
}

// CubicBezier returns a CSS cubic-bezier(x1,y1,x2,y2) easing. Invalid control
// points fall back to linear rather than producing NaN.
func CubicBezier(x1, y1, x2, y2 float64) Easing {
	for _, v := range []float64{x1, y1, x2, y2} {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return Linear
		}
	}
	// x control points must stay in [0,1] for a function; clamp them the way a
	// browser rejects an invalid timing function by falling back to linear.
	if x1 < 0 || x1 > 1 || x2 < 0 || x2 > 1 {
		return Linear
	}
	const epsilon = 1e-7
	sample := func(a, b, t float64) float64 {
		// 3(1-t)^2 t a + 3(1-t)t^2 b + t^3
		u := 1 - t
		return 3*u*u*t*a + 3*u*t*t*b + t*t*t
	}
	slope := func(a, b, t float64) float64 {
		u := 1 - t
		return 3*u*u*a + 6*u*t*(b-a) + 3*t*t*(1-b)
	}
	solve := func(x float64) float64 {
		if x <= 0 {
			return 0
		}
		if x >= 1 {
			return 1
		}
		t := x
		for range 8 {
			err := sample(x1, x2, t) - x
			if math.Abs(err) < epsilon {
				return t
			}
			d := slope(x1, x2, t)
			if math.Abs(d) < 1e-12 {
				break
			}
			t -= err / d
			if t < 0 || t > 1 {
				break
			}
		}
		lo, hi := 0.0, 1.0
		t = x
		for range 32 {
			t = (lo + hi) / 2
			if sample(x1, x2, t) < x {
				lo = t
			} else {
				hi = t
			}
			if hi-lo < epsilon {
				break
			}
		}
		return (lo + hi) / 2
	}
	return func(t float64) float64 {
		t = clamp01(t)
		if t == 0 || t == 1 {
			return t
		}
		return sample(y1, y2, solve(t))
	}
}
