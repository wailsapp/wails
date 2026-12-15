package animations

import "math"

// Rect is a renderer-neutral logical rectangle.
type Rect struct{ X, Y, W, H float64 }

// Center returns the rectangle's center.
func (r Rect) Center() (float64, float64) { return r.X + r.W/2, r.Y + r.H/2 }

// Flip captures a First/Last rectangle pair for a layout (FLIP) animation.
// The inverted transform places the last layout at the first rectangle's
// position; animating its properties back to identity moves the content to its
// new layout without animating layout itself.
type Flip struct {
	First Rect
	Last  Rect
}

// Inverted returns the transform that visually maps Last onto First. Scale is
// omitted for zero-sized rectangles so a hidden or unsized element cannot
// divide by zero.
func (f Flip) Inverted() Props {
	p := NewProps()
	x, y := f.First.X-f.Last.X, f.First.Y-f.Last.Y
	p = p.WithTranslate(x, y)
	if f.Last.W > 0 && f.First.W > 0 {
		p = p.WithScaleX(f.First.W / f.Last.W)
	}
	if f.Last.H > 0 && f.First.H > 0 {
		p = p.WithScaleY(f.First.H / f.Last.H)
	}
	// Transform origins are the element's top-left for FLIP, so the inverted
	// position is exact rather than scaling about the center.
	p = p.WithOrigin(0, 0)
	return p
}

// ToIdentity returns an animation from the inverted first layout to the new
// layout. The default transform origin is overridden to the top-left.
func (f Flip) ToIdentity(tr Transition) Animation {
	return Tween(f.Inverted(), Identity().WithOrigin(0, 0), tr)
}

// FlipView carries the state needed to sample a layout transition over time.
type FlipView struct {
	first, last Rect
	runner      *Runner
}

// NewFlipView starts a FLIP animation at now seconds.
func NewFlipView(now float64, first, last Rect, tr Transition) *FlipView {
	f := Flip{First: first, Last: last}
	return &FlipView{first: first, last: last, runner: NewRunner(now, f.Inverted(), f.ToIdentity(tr))}
}

// Step returns the current transform.
func (f *FlipView) Step(now float64) Props {
	if f == nil || f.runner == nil {
		return Identity()
	}
	value, _ := f.runner.Step(now)
	return value
}

// Done reports whether the layout transition has settled.
func (f *FlipView) Done() bool { return f == nil || f.runner == nil || f.runner.Done() }

// Crossfade builds an opacity animation for swapping two states without a
// layout jump. The outgoing state fades out over the first half and the
// incoming state fades in over the second half.
func Crossfade(tr Transition) (out, in Animation) {
	if tr.Type == TweenType && tr.Duration == 0 {
		tr.Duration = .2
	}
	half := tr
	half.Duration = math.Max(tr.Duration/2, .001)
	out = Tween(Identity(), NewProps().WithOpacity(0), half)
	in = Tween(NewProps().WithOpacity(0), Identity(), half)
	in.Transition.Delay = half.Duration
	return out, in
}
