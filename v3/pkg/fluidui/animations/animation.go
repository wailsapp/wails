package animations

import (
	"math"
	"slices"
)

// TransitionType picks the timing model for an animation.
type TransitionType uint8

const (
	// TweenType is duration-based interpolation with an easing curve.
	TweenType TransitionType = iota
	// SpringType is a damped harmonic oscillator with no fixed duration.
	SpringType
	// SnapType applies the target immediately.
	SnapType
)

// RepeatType controls successive iterations.
type RepeatType uint8

const (
	// RepeatLoop restarts from the beginning of each iteration.
	RepeatLoop RepeatType = iota
	// RepeatReverse mirrors (yoyo) each iteration.
	RepeatReverse
)

// Transition configures timing. The zero value is the library's default tween:
// 300 ms with the CSS ease-out curve. Use Snap for an immediate change.
type Transition struct {
	Type        TransitionType
	Duration    float64 // seconds for a tween
	Delay       float64 // seconds before the active interval
	Easing      Easing
	Spring      Spring
	Repeat      int // additional iterations; -1 repeats forever
	RepeatType  RepeatType
	RepeatDelay float64 // seconds held between iterations
}

// IsZero reports whether the transition is the zero value. The zero transition
// normalizes to the default 300 ms ease-out tween.
func (tr Transition) IsZero() bool {
	return tr.Type == TweenType && tr.Duration == 0 && tr.Delay == 0 && tr.Easing == nil &&
		tr.Spring == (Spring{}) && tr.Repeat == 0 && tr.RepeatType == RepeatLoop && tr.RepeatDelay == 0
}

// DefaultTransition is the normalized zero transition.
func DefaultTransition() Transition {
	return Transition{Duration: .3, Easing: EaseOut}
}

// TweenTransition is a duration/easing shorthand.
func TweenTransition(duration float64, easing Easing) Transition {
	return Transition{Type: TweenType, Duration: duration, Easing: easing}
}

// SpringTransition is a spring shorthand.
func SpringTransition(spring Spring) Transition {
	return Transition{Type: SpringType, Spring: spring}
}

// SnapTransition changes values immediately.
func SnapTransition() Transition { return Transition{Type: SnapType} }

func (tr Transition) normalized() Transition {
	if math.IsNaN(tr.Delay) || math.IsInf(tr.Delay, 0) || tr.Delay < 0 {
		tr.Delay = 0
	}
	if tr.Delay > 3600 {
		tr.Delay = 3600
	}
	if math.IsNaN(tr.RepeatDelay) || math.IsInf(tr.RepeatDelay, 0) || tr.RepeatDelay < 0 {
		tr.RepeatDelay = 0
	}
	tr.RepeatDelay = math.Min(tr.RepeatDelay, 3600)
	if tr.Repeat < -1 {
		tr.Repeat = -1
	}
	if tr.Repeat > 10000 {
		tr.Repeat = 10000
	}
	if tr.RepeatType > RepeatReverse {
		tr.RepeatType = RepeatLoop
	}
	switch tr.Type {
	case SpringType:
		tr.Spring = tr.Spring.normalized()
	case SnapType:
		tr.Duration = 0
	default:
		tr.Type = TweenType
		if tr.Duration == 0 {
			tr.Duration = .3
		}
		if math.IsNaN(tr.Duration) || math.IsInf(tr.Duration, 0) || tr.Duration < 0 {
			tr.Duration = .3
		}
		tr.Duration = math.Min(tr.Duration, 3600)
		if tr.Easing == nil {
			tr.Easing = EaseOut
		}
	}
	return tr
}

// Keyframe is one stop in a multi-step animation. At is normalized to the
// active interval. Easing applies from this stop to the next; nil falls back to
// the transition's easing.
type Keyframe struct {
	At     float64
	Props  Props
	Easing Easing
}

// Animation is an immutable keyframe list and its timing.
type Animation struct {
	Frames     []Keyframe
	Transition Transition
}

// Tween builds a two-stop animation. Unspecified fields in from or to use the
// visual identity, which makes short declarations like {opacity: 0, y: 24}
// read naturally.
func Tween(from, to Props, tr Transition) Animation {
	return Animation{
		Frames:     []Keyframe{{At: 0, Props: from}, {At: 1, Props: to}},
		Transition: tr.normalized(),
	}
}

// To builds an animation from the current/default state to a target. The first
// stop is the identity, so it is equivalent to Tween(motion.Identity(), to).
func To(to Props, tr Transition) Animation { return Tween(Identity(), to, tr) }

// From builds an animation from a visual state to the identity.
func From(from Props, tr Transition) Animation { return Tween(from, Identity(), tr) }

// KeyframeAnimation builds a multi-stop animation. Missing or duplicate times
// are normalized: stops are sorted, clamped to [0,1], and the endpoints are
// supplied when omitted.
func KeyframeAnimation(tr Transition, frames ...Keyframe) Animation {
	normalized := make([]Keyframe, len(frames))
	copy(normalized, frames)
	if len(normalized) == 0 {
		normalized = []Keyframe{{At: 0, Props: Identity()}}
	}
	for i := range normalized {
		at := normalized[i].At
		if math.IsNaN(at) || math.IsInf(at, 0) {
			at = 0
		}
		normalized[i].At = clamp01(at)
	}
	slices.SortStableFunc(normalized, func(a, b Keyframe) int {
		switch {
		case a.At < b.At:
			return -1
		case a.At > b.At:
			return 1
		default:
			return 0
		}
	})
	normalized[0].At = 0
	normalized[len(normalized)-1].At = 1
	return Animation{Frames: normalized, Transition: tr.normalized()}
}

// Stops builds equally spaced keyframes from property values.
func Stops(tr Transition, values ...Props) Animation {
	if len(values) == 0 {
		values = []Props{Identity()}
	}
	frames := make([]Keyframe, len(values))
	for i, value := range values {
		at := 0.0
		if len(values) > 1 {
			at = float64(i) / float64(len(values)-1)
		}
		frames[i] = Keyframe{At: at, Props: value}
	}
	return KeyframeAnimation(tr, frames...)
}

// Duration returns a bounded deadline for the animation, including finite
// repeats. Springs are sampled to a settled deadline. Infinite repeats return
// -1.
func (a Animation) Duration() float64 {
	tr := a.Transition.normalized()
	if tr.Repeat < 0 {
		return -1
	}
	var one float64
	switch tr.Type {
	case SnapType:
		one = 0
	case SpringType:
		if len(a.Frames) < 2 {
			one = 0
		} else {
			one = springDurationFor(a.Frames[0].Props, a.Frames[len(a.Frames)-1].Props, tr.Spring)
		}
	default:
		one = tr.Duration
	}
	if tr.Repeat == 0 {
		return tr.Delay + one
	}
	return tr.Delay + one + float64(tr.Repeat)*(one+tr.RepeatDelay)
}

func springDurationFor(from, to Props, spring Spring) float64 {
	a, b := from.Resolved(), to.Resolved()
	longest := 0.0
	check := func(x, y float64) {
		if math.Abs(y-x) < 1e-9 {
			return
		}
		d := NewSpringSolver(spring, x, y, 0).Duration()
		longest = math.Max(longest, d)
	}
	check(a.X, b.X)
	check(a.Y, b.Y)
	check(a.ScaleX, b.ScaleX)
	check(a.ScaleY, b.ScaleY)
	check(a.Rotate, b.Rotate)
	check(a.Opacity, b.Opacity)
	check(a.Blur, b.Blur)
	check(a.Brightness, b.Brightness)
	check(a.Saturation, b.Saturation)
	check(a.Radius, b.Radius)
	if longest == 0 {
		longest = .01
	}
	return longest
}

// Runner samples an animation at wall-clock seconds. It is deliberately a
// stateful value: retargeting preserves the currently displayed value and
// restarts timing from that point, like the interruptible transitions already
// used by FluidUI.
type Runner struct {
	animation Animation
	from      Props
	value     Props
	started   float64
	delay     float64
	lastNow   float64
	done      bool
	infinite  bool
	// previousValue/previousTime retain the displayed sample before the last
	// Step so a gesture-driven retarget can carry real velocity into a spring.
	previousValue Props
	previousTime  float64
	// initialVelocity seeds the spring after a retarget. It stays fixed for
	// the lifetime of the new animation.
	initialVelocity Props
}

// NewRunner starts an animation at now.
func NewRunner(now float64, from Props, animation Animation) *Runner {
	normalized := animation
	normalized.Transition = animation.Transition.normalized()
	normalized.Frames = normalizeFrames(animation.Frames)
	if len(normalized.Frames) == 0 {
		normalized.Frames = []Keyframe{{At: 0, Props: from}}
	}
	r := &Runner{
		animation:     normalized,
		from:          from,
		value:         from,
		started:       now,
		delay:         normalized.Transition.Delay,
		lastNow:       now,
		infinite:      normalized.Transition.Repeat < 0,
		previousValue: from,
		previousTime:  now,
	}
	r.value = from
	return r
}

func normalizeFrames(frames []Keyframe) []Keyframe {
	if len(frames) == 0 {
		return nil
	}
	out := make([]Keyframe, len(frames))
	copy(out, frames)
	for i := range out {
		out[i].At = clamp01(out[i].At)
	}
	slices.SortStableFunc(out, func(a, b Keyframe) int {
		switch {
		case a.At < b.At:
			return -1
		case a.At > b.At:
			return 1
		default:
			return 0
		}
	})
	out[0].At = 0
	out[len(out)-1].At = 1
	return out
}

// Retarget changes the destination at now, starting a new animation from the
// current displayed value. A spring retarget also carries the current numeric
// velocity into each property's initial velocity.
func (r *Runner) Retarget(now float64, to Props) {
	r.RetargetWithDelay(now, to, 0)
}

// RetargetWithDelay is Retarget with a start delay. Orchestration uses it so a
// child's variant can be scheduled without owning separate timing state.
func (r *Runner) RetargetWithDelay(now float64, to Props, delay float64) {
	if now < r.lastNow {
		now = r.lastNow
	}
	if delay < 0 || math.IsNaN(delay) || math.IsInf(delay, 0) {
		delay = 0
	}
	current := r.value
	velocity := r.retargetVelocity(now)
	animation := Tween(current, to, r.animation.Transition)
	animation.Transition.Delay = delay
	r.animation = animation
	r.from = current
	r.value = current
	r.started = now
	r.delay = delay
	r.lastNow = now
	r.done = false
	r.infinite = animation.Transition.Repeat < 0
	r.initialVelocity = velocity
	r.previousValue, r.previousTime = current, now
}

// retargetVelocity estimates the displayed value's per-second velocity from
// the last two sampled frames. It is used only to seed a retargeted spring.
func (r *Runner) retargetVelocity(now float64) Props {
	dt := now - r.previousTime
	if dt <= 0 || dt > .25 {
		return Props{}
	}
	a, b := r.previousValue.Resolved(), r.value.Resolved()
	difference := func(x, y float64) float64 { return (y - x) / dt }
	out := Props{}
	out.X, out.Y = difference(a.X, b.X), difference(a.Y, b.Y)
	out.ScaleX, out.ScaleY = difference(a.ScaleX, b.ScaleX), difference(a.ScaleY, b.ScaleY)
	out.Rotate = difference(a.Rotate, b.Rotate)
	out.Opacity = difference(a.Opacity, b.Opacity)
	out.Blur = difference(a.Blur, b.Blur)
	out.Brightness = difference(a.Brightness, b.Brightness)
	out.Saturation = difference(a.Saturation, b.Saturation)
	out.Radius = difference(a.Radius, b.Radius)
	return out
}

// Step samples at absolute seconds now and reports both the current value and
// whether the finite animation has finished. A finished runner keeps its final
// value, so it can remain registered without changing the picture.
func (r *Runner) Step(now float64) (Props, bool) {
	if now < r.lastNow {
		now = r.lastNow
	}
	r.lastNow = now
	local := now - r.started
	if r.done {
		return r.value, true
	}
	defer func() {
		r.previousValue, r.previousTime = r.value, now
	}()
	if local < r.delay {
		r.value = r.from
		return r.value, false
	}
	local -= r.delay
	tr := r.animation.Transition
	switch tr.Type {
	case SnapType:
		r.value = r.framesValue(1)
		r.done = true
		return r.value, true
	case SpringType:
		return r.stepSpring(local)
	default:
		return r.stepTween(local)
	}
}

func (r *Runner) stepSpring(local float64) (Props, bool) {
	frames := r.animation.Frames
	from, to := frames[0].Props, frames[len(frames)-1].Props
	a, b := from.Resolved(), to.Resolved()
	out := to
	out.set |= from.set
	// Sample every scalar that actually changes. A property missing in one
	// side resolves to its visual identity, matching Interpolate.
	solvers := make([]*SpringSolver, 0, 12)
	values := make([]float64, 0, 12)
	assigned := make([]func(float64), 0, 12)
	seed := r.initialVelocity
	add := func(x, y, velocity float64, set func(float64)) {
		s := NewSpringSolver(r.animation.Transition.Spring, x, y, velocity)
		solvers = append(solvers, s)
		values = append(values, 0)
		assigned = append(assigned, set)
	}
	add(a.X, b.X, seed.X, func(v float64) { out.X = v })
	add(a.Y, b.Y, seed.Y, func(v float64) { out.Y = v })
	add(a.ScaleX, b.ScaleX, seed.ScaleX, func(v float64) { out.ScaleX = v })
	add(a.ScaleY, b.ScaleY, seed.ScaleY, func(v float64) { out.ScaleY = v })
	add(a.Rotate, b.Rotate, seed.Rotate, func(v float64) { out.Rotate = v })
	add(a.SkewX, b.SkewX, 0, func(v float64) { out.SkewX = v })
	add(a.SkewY, b.SkewY, 0, func(v float64) { out.SkewY = v })
	add(a.OriginX, b.OriginX, 0, func(v float64) { out.OriginX = v })
	add(a.OriginY, b.OriginY, 0, func(v float64) { out.OriginY = v })
	add(a.Opacity, b.Opacity, seed.Opacity, func(v float64) { out.Opacity = v })
	add(a.Blur, b.Blur, seed.Blur, func(v float64) { out.Blur = v })
	add(a.Brightness, b.Brightness, seed.Brightness, func(v float64) { out.Brightness = v })
	add(a.Saturation, b.Saturation, seed.Saturation, func(v float64) { out.Saturation = v })
	add(a.Radius, b.Radius, seed.Radius, func(v float64) { out.Radius = v })
	settled := true
	for i, s := range solvers {
		v, _ := s.Sample(local)
		if !s.Settled(local) {
			settled = false
		}
		values[i] = v
	}
	for i, set := range assigned {
		set(values[i])
	}
	if t := clamp01(local / 2); t > 0 {
		out.Color = lerpRGBA(a.Color, b.Color, t)
		out.Background = lerpRGBA(a.Background, b.Background, t)
		out.Wipe = lerpWipe(a.Wipe, b.Wipe, t)
	} else {
		out.Color, out.Background, out.Wipe = a.Color, a.Background, a.Wipe
	}
	if settled {
		out = b
		out.set |= a.set
		r.value, r.done = out, true
		return r.value, true
	}
	r.value = out
	return r.value, false
}

func (r *Runner) stepTween(local float64) (Props, bool) {
	tr := r.animation.Transition
	duration := tr.Duration
	if duration <= 0 {
		r.value = r.framesValue(1)
		r.done = true
		return r.value, true
	}
	if tr.Repeat == 0 {
		if local >= duration {
			r.value = r.framesValue(1)
			r.done = true
			return r.value, true
		}
		value := r.framesValue(tr.Easing(local / duration))
		r.value = value
		return value, false
	}
	cycle := duration + tr.RepeatDelay
	if cycle <= 0 {
		r.value = r.framesValue(1)
		r.done = true
		return r.value, true
	}
	iteration := int(math.Floor(local / cycle))
	if tr.Repeat >= 0 && iteration > tr.Repeat {
		// A finite reverse repeat ends on the endpoint of its last mirrored
		// iteration, so an odd number of repeats ends at the start value.
		end := 1.0
		if tr.RepeatType == RepeatReverse && tr.Repeat%2 == 1 {
			end = 0
		}
		r.value = r.framesValue(end)
		r.done = true
		return r.value, true
	}
	inCycle := local - float64(iteration)*cycle
	if inCycle > duration {
		// Hold the end value during RepeatDelay.
		inCycle = duration
	}
	progress := inCycle / duration
	if tr.RepeatType == RepeatReverse && iteration%2 == 1 {
		progress = 1 - progress
	}
	value := r.framesValue(tr.Easing(progress))
	r.value = value
	return value, false
}

func (r *Runner) framesValue(eased float64) Props {
	frames := r.animation.Frames
	if len(frames) == 0 {
		return r.from
	}
	if len(frames) == 1 {
		return frames[0].Props
	}
	if len(frames) == 2 {
		t := clamp01(eased)
		ease := frames[0].Easing
		if ease == nil {
			ease = r.animation.Transition.Easing
		}
		return Interpolate(frames[0].Props, frames[1].Props, Apply(ease, t))
	}
	t := clamp01(eased)
	// Build cumulative frame values so a stop can omit a property and inherit
	// it from the previous stop.
	cumulative := make([]Props, len(frames))
	base := frames[0].Props
	cumulative[0] = base
	for i := 1; i < len(frames); i++ {
		base = base.Merge(frames[i].Props)
		cumulative[i] = base
	}
	for i := 0; i < len(frames)-1; i++ {
		left, right := frames[i], frames[i+1]
		if t < left.At || t > right.At {
			continue
		}
		span := right.At - left.At
		segment := 0.0
		if span > 0 {
			segment = (t - left.At) / span
		}
		ease := left.Easing
		if ease == nil {
			ease = r.animation.Transition.Easing
		}
		return Interpolate(cumulative[i], cumulative[i+1], Apply(ease, segment))
	}
	return cumulative[len(cumulative)-1]
}

// SetInitialVelocity seeds the initial velocity of a spring runner. Gesture
// adapters use it after releasing a drag. It has no effect on tween or snap
// transitions and is overwritten by a later Retarget.
func (r *Runner) SetInitialVelocity(velocity Props) {
	if r == nil {
		return
	}
	r.initialVelocity = velocity
}

// Value returns the value from the last Step. Before the first Step it is the
// initial value.
func (r *Runner) Value() Props { return r.value }

// Done reports whether the last Step finished.
func (r *Runner) Done() bool { return r.done }

// Progress returns normalized progress through the active interval, excluding
// delay. It is 0 before the animation starts.
func (r *Runner) Progress() float64 {
	tr := r.animation.Transition
	local := r.lastNow - r.started - r.delay
	if local <= 0 {
		return 0
	}
	if tr.Type == SpringType {
		d := r.animation.Duration()
		if d > 0 {
			return clamp01(local / d)
		}
		return 0
	}
	if tr.Duration <= 0 {
		return 1
	}
	return clamp01(local / tr.Duration)
}
