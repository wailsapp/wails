package animations

import (
	"math"
	"sort"
)

// StaggerOrigin selects the order of a stagger.
type StaggerOrigin uint8

const (
	StaggerStart StaggerOrigin = iota
	StaggerEnd
	StaggerCenter
	StaggerEdges
	StaggerRandom
)

// StaggerSpec configures  stagger timing. Each wins when both Each and
// Amount are set. Grid and Axis are retained for grid-aware callers.
type StaggerSpec struct {
	Each   float64
	Amount float64
	Delay  float64
	From   StaggerOrigin
	Grid   []int
	Axis   string
	Seed   int64
}

// Delays returns the delay for each item in visual order.
func (s StaggerSpec) Delays(count int) []float64 {
	if count <= 0 {
		return nil
	}
	each := s.Each
	if each <= 0 && s.Amount > 0 && count > 1 {
		each = s.Amount / float64(count-1)
	}
	order := make([]int, count)
	for i := range order {
		order[i] = i
	}
	switch s.From {
	case StaggerEnd:
		for i := range order {
			order[i] = count - 1 - i
		}
	case StaggerCenter:
		sort.SliceStable(order, func(a, b int) bool {
			return math.Abs(float64(order[a])-float64(count-1)/2) < math.Abs(float64(order[b])-float64(count-1)/2)
		})
	case StaggerEdges:
		sort.SliceStable(order, func(a, b int) bool {
			return math.Abs(float64(order[a])-float64(count-1)/2) > math.Abs(float64(order[b])-float64(count-1)/2)
		})
	case StaggerRandom:
		seed := s.Seed
		if seed == 0 {
			seed = 1
		}
		for i := count - 1; i > 0; i-- {
			seed = seed*6364136223846793005 + 1442695040888963407
			j := int(uint64(seed) % uint64(i+1))
			order[i], order[j] = order[j], order[i]
		}
	}
	delays := make([]float64, count)
	for rank, index := range order {
		delays[index] = math.Max(0, s.Delay) + float64(rank)*math.Max(0, each)
	}
	return delays
}

// Stagger appends count copies of a tween with stagger ordering.
func (t *Timeline) Stagger(position any, count int, apply func(index int, props Props), from, to Props, vars TweenVars, stagger StaggerSpec) *Timeline {
	if t == nil || apply == nil || count <= 0 {
		return t
	}
	base := t.resolvePosition(position)
	delays := stagger.Delays(count)
	vars.From, vars.To = from, to
	for i := 0; i < count; i++ {
		index := i
		t.Add(base+delays[i], func(props Props) { apply(index, props) }, vars)
	}
	return t
}

// ScrollTrigger maps a scroll offset to a timeline playhead. It is the native
// analogue of a scrub ScrollTrigger: the host samples the scroll position and
// this type seeks the timeline; no DOM observer is involved.
type ScrollTrigger struct {
	Start, End float64
	Clamp      bool
}

// Progress returns the normalized scrolled range.
func (s ScrollTrigger) Progress(offset float64) float64 {
	span := s.End - s.Start
	if span == 0 {
		if offset >= s.End {
			return 1
		}
		return 0
	}
	p := (offset - s.Start) / span
	if s.Clamp {
		p = math.Max(0, math.Min(1, p))
	}
	return p
}

// Seek positions the timeline from a scroll offset.
func (s ScrollTrigger) Seek(timeline *Timeline, offset float64) float64 {
	p := s.Progress(offset)
	if timeline != nil {
		timeline.Seek(p * timeline.Duration())
	}
	return p
}

// Point is a 2D point for motion and draw paths.
type Point struct{ X, Y float64 }

// MotionPath samples a polyline for MotionPathPlugin-style motion. AutoRotate
// turns the tangent into degrees.
type MotionPath struct {
	Points     []Point
	AutoRotate bool
	Closed     bool
}

// Length returns the path length.
func (p MotionPath) Length() float64 {
	length := 0.0
	points := p.path()
	for i := 1; i < len(points); i++ {
		length += math.Hypot(points[i].X-points[i-1].X, points[i].Y-points[i-1].Y)
	}
	return length
}

func (p MotionPath) path() []Point {
	if !p.Closed || len(p.Points) < 2 {
		return p.Points
	}
	out := make([]Point, len(p.Points)+1)
	copy(out, p.Points)
	out[len(out)-1] = p.Points[0]
	return out
}

// PropsAt returns the transform at normalized progress.
func (p MotionPath) PropsAt(progress float64) Props {
	points := p.path()
	if len(points) == 0 {
		return NewProps()
	}
	if len(points) == 1 {
		return NewProps().WithX(points[0].X).WithY(points[0].Y)
	}
	progress = math.Max(0, math.Min(1, progress))
	total := p.Length()
	target := progress * total
	walked := 0.0
	for i := 1; i < len(points); i++ {
		dx, dy := points[i].X-points[i-1].X, points[i].Y-points[i-1].Y
		segment := math.Hypot(dx, dy)
		if segment == 0 {
			continue
		}
		if walked+segment >= target || i == len(points)-1 {
			fraction := (target - walked) / segment
			fraction = math.Max(0, math.Min(1, fraction))
			props := NewProps().
				WithX(points[i-1].X + dx*fraction).
				WithY(points[i-1].Y + dy*fraction)
			if p.AutoRotate {
				props = props.WithRotate(math.Atan2(dy, dx) * 180 / math.Pi)
			}
			return props
		}
		walked += segment
	}
	last := points[len(points)-1]
	return NewProps().WithX(last.X).WithY(last.Y)
}

// Keyframes returns equally spaced sampled keyframes.
func (p MotionPath) Keyframes(steps int) []Keyframe {
	if steps < 2 {
		steps = 2
	}
	frames := make([]Keyframe, steps)
	for i := 0; i < steps; i++ {
		at := float64(i) / float64(steps-1)
		frames[i] = Keyframe{At: at, Props: p.PropsAt(at)}
	}
	return frames
}

// Animation builds a sampled keyframe animation for the path.
func (p MotionPath) Animation(duration float64, ease Easing, steps int) Animation {
	return KeyframeAnimation(TweenTransition(duration, ease), p.Keyframes(steps)...)
}

// DrawPath is a polyline whose partial segment can be drawn for a DrawSVG-style
// stroke reveal.
type DrawPath struct{ Points []Point }

// Length returns the total polyline length.
func (p DrawPath) Length() float64 {
	length := 0.0
	for i := 1; i < len(p.Points); i++ {
		length += math.Hypot(p.Points[i].X-p.Points[i-1].X, p.Points[i].Y-p.Points[i-1].Y)
	}
	return length
}

// Segment returns the points from the start through progress. The final point
// is interpolated inside the active segment.
func (p DrawPath) Segment(progress float64) []Point {
	if len(p.Points) < 2 {
		return append([]Point(nil), p.Points...)
	}
	progress = math.Max(0, math.Min(1, progress))
	if progress >= 1 {
		return append([]Point(nil), p.Points...)
	}
	target := progress * p.Length()
	walked := 0.0
	out := []Point{p.Points[0]}
	for i := 1; i < len(p.Points); i++ {
		dx, dy := p.Points[i].X-p.Points[i-1].X, p.Points[i].Y-p.Points[i-1].Y
		segment := math.Hypot(dx, dy)
		if segment == 0 {
			continue
		}
		if walked+segment >= target {
			f := (target - walked) / segment
			out = append(out, Point{X: p.Points[i-1].X + dx*f, Y: p.Points[i-1].Y + dy*f})
			return out
		}
		walked += segment
		out = append(out, p.Points[i])
	}
	return out
}

// Typewriter returns the prefix of text visible at progress. Grapheme clusters
// are not reinterpreted here; use Split when per-cluster animation is
// required.
func Typewriter(text string, progress float64) string {
	runes := []rune(text)
	if len(runes) == 0 {
		return ""
	}
	progress = math.Max(0, math.Min(1, progress))
	count := int(math.Round(progress * float64(len(runes))))
	if count < 0 {
		count = 0
	}
	if count > len(runes) {
		count = len(runes)
	}
	return string(runes[:count])
}

// Text adds a TextPlugin-style typewriter reveal. apply receives the visible
// text on every sample.
func (t *Timeline) Text(position any, apply func(string), text string, vars TweenVars) *Timeline {
	if t == nil || apply == nil {
		return t
	}
	update := vars.Hooks.Update
	vars.Hooks.Update = func(progress float64) {
		if update != nil {
			update(progress)
		}
		apply(Typewriter(text, progress))
	}
	vars.From, vars.To = Identity(), Identity()
	vars.Keyframes = nil
	return t.Add(position, func(Props) {}, vars)
}
