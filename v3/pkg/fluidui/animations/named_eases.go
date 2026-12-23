package animations

// The standard power easing families, by their usual names.
var (
	QuadIn     = PowerIn(2)
	QuadOut    = PowerOut(2)
	QuadInOut  = PowerInOut(2)
	CubicIn    = PowerIn(3)
	CubicOut   = PowerOut(3)
	CubicInOut = PowerInOut(3)
	QuartIn    = PowerIn(4)
	QuartOut   = PowerOut(4)
	QuartInOut = PowerInOut(4)
	QuintIn    = PowerIn(5)
	QuintOut   = PowerOut(5)
	QuintInOut = PowerInOut(5)
)

// Default shape parameters for BackIn/Out/InOut and ElasticIn/Out/InOut.
const (
	BackOvershoot    = 1.70158
	ElasticAmplitude = 1.0
	ElasticPeriod    = .3
)

// DefaultTimelineEase is the ease a Timeline tween uses when none is given.
var DefaultTimelineEase Easing = QuadOut
