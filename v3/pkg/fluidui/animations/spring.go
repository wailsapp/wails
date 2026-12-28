package animations

import "math"

// Spring describes a damped harmonic oscillator. The zero value uses a
// snappy, lightly damped preset. Values are in visual units per second.
//
// Stiffness and Damping follow Framer Motion's spring options; Mass scales the
// inertia. Velocity is the initial velocity used when the spring is created
// (normally carried over from an interrupted gesture or spring). RestDelta and
// RestSpeed decide when the animation is visually settled.
type Spring struct {
	Stiffness float64
	Damping   float64
	Mass      float64
	Velocity  float64
	RestDelta float64
	RestSpeed float64
}

// Spring presets. The names follow the common JS motion-library vocabulary;
// the values are tuned for desktop UI distances rather than web page scrolls.
func SpringDefault() Spring  { return Spring{Stiffness: 170, Damping: 26, Mass: 1} }
func SpringGentle() Spring   { return Spring{Stiffness: 120, Damping: 14, Mass: 1} }
func SpringWobbly() Spring   { return Spring{Stiffness: 180, Damping: 12, Mass: 1} }
func SpringStiff() Spring    { return Spring{Stiffness: 300, Damping: 30, Mass: 1} }
func SpringSlow() Spring     { return Spring{Stiffness: 60, Damping: 15, Mass: 1} }
func SpringMolasses() Spring { return Spring{Stiffness: 45, Damping: 20, Mass: 1.2} }
func SpringSnappy() Spring   { return Spring{Stiffness: 380, Damping: 34, Mass: .8} }

const (
	defaultSpringStiffness = 170
	defaultSpringDamping   = 26
	defaultSpringMass      = 1
	defaultRestDelta       = .01
	defaultRestSpeed       = .1
)

// normalized fills zero or invalid fields with the default preset and clamps
// extreme values so a malformed spec cannot pin a CPU or produce NaN.
func (s Spring) normalized() Spring {
	if s.Stiffness <= 0 || math.IsNaN(s.Stiffness) || math.IsInf(s.Stiffness, 0) {
		s.Stiffness = defaultSpringStiffness
	}
	if s.Damping <= 0 || math.IsNaN(s.Damping) || math.IsInf(s.Damping, 0) {
		s.Damping = defaultSpringDamping
	}
	if s.Mass <= 0 || math.IsNaN(s.Mass) || math.IsInf(s.Mass, 0) {
		s.Mass = defaultSpringMass
	}
	if s.RestDelta <= 0 || math.IsNaN(s.RestDelta) || math.IsInf(s.RestDelta, 0) {
		s.RestDelta = defaultRestDelta
	}
	if s.RestSpeed <= 0 || math.IsNaN(s.RestSpeed) || math.IsInf(s.RestSpeed, 0) {
		s.RestSpeed = defaultRestSpeed
	}
	s.Stiffness = math.Min(s.Stiffness, 1e5)
	s.Damping = math.Min(s.Damping, 1e5)
	s.Mass = math.Min(s.Mass, 1e3)
	if math.IsNaN(s.Velocity) || math.IsInf(s.Velocity, 0) {
		s.Velocity = 0
	}
	s.Velocity = math.Max(-1e5, math.Min(1e5, s.Velocity))
	return s
}

// SpringSolver samples one scalar spring from From to To. It is immutable
// after construction; Sample may be called with any nonnegative elapsed time.
type SpringSolver struct {
	spring              Spring
	from, to            float64
	initialDisplacement float64
	initialVelocity     float64
	omega0, zeta        float64
}

// NewSpringSolver builds a solver. initialVelocity is in units per second and
// is added to the spring's configured Velocity.
func NewSpringSolver(spring Spring, from, to, initialVelocity float64) *SpringSolver {
	spring = spring.normalized()
	if math.IsNaN(from) || math.IsInf(from, 0) {
		from = 0
	}
	if math.IsNaN(to) || math.IsInf(to, 0) {
		to = 0
	}
	if math.IsNaN(initialVelocity) || math.IsInf(initialVelocity, 0) {
		initialVelocity = 0
	}
	omega0 := math.Sqrt(spring.Stiffness / spring.Mass)
	zeta := spring.Damping / (2 * math.Sqrt(spring.Stiffness*spring.Mass))
	return &SpringSolver{
		spring:              spring,
		from:                from,
		to:                  to,
		initialDisplacement: from - to,
		initialVelocity:     spring.Velocity + initialVelocity,
		omega0:              omega0,
		zeta:                zeta,
	}
}

// From returns the initial value.
func (s *SpringSolver) From() float64 { return s.from }

// To returns the target value.
func (s *SpringSolver) To() float64 { return s.to }

// Sample returns the value and velocity at elapsed seconds.
func (s *SpringSolver) Sample(elapsed float64) (value, velocity float64) {
	if elapsed <= 0 {
		return s.from, s.initialVelocity
	}
	x0, v0 := s.initialDisplacement, s.initialVelocity
	w0, z := s.omega0, s.zeta
	if math.IsNaN(elapsed) || math.IsInf(elapsed, 0) {
		elapsed = 0
	}
	var displacement, speed float64
	switch {
	case z < 1-1e-9:
		wd := w0 * math.Sqrt(1-z*z)
		decay := math.Exp(-z * w0 * elapsed)
		cos, sin := math.Cos(wd*elapsed), math.Sin(wd*elapsed)
		displacement = decay * (x0*cos + (v0+z*w0*x0)/wd*sin)
		speed = decay * ((-z*w0)*(x0*cos+(v0+z*w0*x0)/wd*sin) + (-x0*wd*sin + (v0+z*w0*x0)*cos))
	case z <= 1+1e-9:
		decay := math.Exp(-w0 * elapsed)
		b := v0 + w0*x0
		displacement = (x0 + b*elapsed) * decay
		speed = (b - w0*(x0+b*elapsed)) * decay
	default:
		root := math.Sqrt(z*z - 1)
		r1 := -w0 * (z - root)
		r2 := -w0 * (z + root)
		c1 := (v0 - x0*r2) / (r1 - r2)
		c2 := x0 - c1
		e1, e2 := math.Exp(r1*elapsed), math.Exp(r2*elapsed)
		displacement = c1*e1 + c2*e2
		speed = c1*r1*e1 + c2*r2*e2
	}
	if math.IsNaN(displacement) || math.IsInf(displacement, 0) {
		displacement = 0
	}
	if math.IsNaN(speed) || math.IsInf(speed, 0) {
		speed = 0
	}
	return s.to + displacement, speed
}

// Settled reports whether the spring is visually at rest at elapsed seconds.
func (s *SpringSolver) Settled(elapsed float64) bool {
	value, velocity := s.Sample(elapsed)
	return math.Abs(value-s.to) <= s.spring.RestDelta && math.Abs(velocity) <= s.spring.RestSpeed
}

// Duration returns a bounded duration for a scheduler that wants a finite
// deadline. It is the first whole 1/60 s at which the spring is settled, up to
// 60 seconds. A spring that still has not settled is clamped there.
func (s *SpringSolver) Duration() float64 {
	for frame := 1; frame <= 60*60; frame++ {
		elapsed := float64(frame) / 60
		if s.Settled(elapsed) {
			return elapsed
		}
	}
	return 60
}

// RestDelta and RestSpeed expose the solver's normalised thresholds.
func (s *SpringSolver) RestDelta() float64 { return s.spring.RestDelta }
func (s *SpringSolver) RestSpeed() float64 { return s.spring.RestSpeed }

// SpringScale adapts a pixel-space spring threshold to a distance. A larger
// travel needs a proportionally larger rest delta to settle in a similar time.
func SpringScale(distance float64, base Spring) Spring {
	base = base.normalized()
	if distance > 1 {
		base.RestDelta = math.Min(.5, base.RestDelta*distance*.5)
	}
	return base
}
