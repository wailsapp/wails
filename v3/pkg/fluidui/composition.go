package fluidui

import (
	"fmt"
	"math"

	"github.com/wailsapp/wails/v3/pkg/fluidui/animations"
)

// Transform acts around a normalised origin in the supplied bounds. Translation
// is in logical pixels and rotation is in radians. Zero scale means identity;
// use Opacity to hide a group. The zero transform is identity.
type Transform struct {
	X, Y, ScaleX, ScaleY, Rotation float64
	OriginX, OriginY               float64
	// Angles are radians; Perspective is camera distance in logical pixels.
	// Zero perspective is orthographic. Z translates towards the camera.
	SkewX, SkewY, RotationX, RotationY, Perspective, Z float64
	BackfaceHidden                                     bool
}

// Point maps a point using this transform and bounds.
func (t Transform) Point(b Rect, x, y float64) (float64, float64) {
	if t.UsesProjection() {
		return t.ProjectiveMatrix(b).Point(x, y)
	}
	sx, sy := t.scales()
	ox, oy := b.X+b.W*t.OriginX, b.Y+b.H*t.OriginY
	x, y = (x-ox)*sx, (y-oy)*sy
	s, c := math.Sincos(t.Rotation)
	return ox + t.X + x*c - y*s, oy + t.Y + x*s + y*c
}

// InversePoint maps an input coordinate back into untransformed widget space.
func (t Transform) InversePoint(b Rect, x, y float64) (float64, float64) {
	if t.UsesProjection() {
		m, ok := t.ProjectiveMatrix(b).Inverse()
		if !ok {
			return math.Inf(1), math.Inf(1)
		}
		return m.Point(x, y)
	}
	sx, sy := t.scales()
	ox, oy := b.X+b.W*t.OriginX, b.Y+b.H*t.OriginY
	x, y = x-ox-t.X, y-oy-t.Y
	s, c := math.Sincos(t.Rotation)
	return ox + (x*c+y*s)/sx, oy + (-x*s+y*c)/sy
}

func (t Transform) scales() (float64, float64) {
	sx, sy := t.ScaleX, t.ScaleY
	if sx == 0 {
		sx = 1
	}
	if sy == 0 {
		sy = 1
	}
	return sx, sy
}

// FadeEdges gives the width of an alpha fade at each edge in logical pixels.
// Zero leaves that edge unchanged. A mask fades the composed group once.
type FadeEdges struct{ Top, Right, Bottom, Left float64 }

// Composition combines transform, group opacity and edge masking in one GPU
// pass. Bounds is the complete capture area, including shadows or overflow.
// FadeBounds optionally gives the mask rectangle; zero uses capture bounds.
type Composition struct {
	Opacity   float64
	Transform Transform
	// Matrix optionally applies an affine mapping after Transform, in logical
	// drawing coordinates: [a,b,c,d,tx,ty]. All zeros means identity.
	Matrix [6]float64
	// Projection applies after Transform and Matrix; zero is identity.
	Projection ProjectiveMatrix
	Fade       FadeEdges
	FadeBounds Rect
	// Wipe reveals the composed group through a moving mask. Nil keeps the
	// ordinary opacity and edge-fade composition.
	Wipe *animations.Wipe
	// Filter applies blur, brightness, saturation, contrast, greyscale and
	// sepia to the composed group. The zero value is neutral.
	Filter Filter
	Shader *TransitionShaderEffect
}

type CompositionBackend interface {
	Compose(Rect, Composition, func())
}

// WithComposition uses a bounded, reusable GPU target. Unsupported backends
// preserve opacity but omit transforms and fades. It does not change layout.
func (r *Renderer) WithComposition(bounds Rect, options Composition, draw func()) error {
	if err := validateComposition(options); err != nil {
		return err
	}
	if options.Shader != nil && options.Shader.Effect == TransitionCustom {
		if err := r.ValidateTransitionShader(options.Shader.Shader); err != nil {
			return err
		}
	}
	if draw == nil || options.Opacity <= 0 || !validRenderBounds(bounds) {
		return nil
	}
	if backend, ok := r.gpu.(CompositionBackend); ok {
		backend.Compose(bounds, options, draw)
	} else {
		r.WithOpacity(options.Opacity, draw)
	}
	return nil
}

func validateComposition(o Composition) error {
	if s := o.Shader; s != nil {
		if !finite(s.Progress) || s.Progress < 0 || s.Progress > 1 || !finite(s.Amount) || math.Abs(s.Amount) > 1e6 || !finite(s.Softness) || s.Softness < 0 || s.Softness > 1 {
			return fmt.Errorf("invalid transition shader values")
		}
		switch s.Effect {
		case TransitionDissolve, TransitionPixelate, TransitionRipple:
		case TransitionCustom:
			if err := validateComponentTransition(ComponentTransitionSpec{Effect: TransitionCustom, Shader: s.Shader}); err != nil {
				return err
			}
		default:
			return fmt.Errorf("invalid transition shader effect")
		}
	}

	t, m := o.Transform, o.Matrix
	for _, v := range []float64{o.Opacity, t.X, t.Y, t.ScaleX, t.ScaleY, t.Rotation, t.OriginX, t.OriginY, t.SkewX, t.SkewY, t.RotationX, t.RotationY, t.Z, o.Fade.Top, o.Fade.Right, o.Fade.Bottom, o.Fade.Left, m[0], m[1], m[2], m[3], m[4], m[5]} {
		if !finite(v) || math.Abs(v) > 1e6 {
			return fmt.Errorf("composition values must be finite and bounded")
		}
	}
	for _, v := range o.Projection {
		if !finite(v) || math.Abs(v) > 1e12 {
			return fmt.Errorf("invalid composition projection")
		}
	}
	if !finite(t.Perspective) || t.Perspective < 0 || t.Perspective > 1e12 {
		return fmt.Errorf("perspective must be finite, nonnegative and bounded")
	}
	if o.Opacity < 0 || o.Opacity > 1 || min(o.Fade.Top, o.Fade.Right, o.Fade.Bottom, o.Fade.Left) < 0 {
		return fmt.Errorf("invalid composition opacity or fade width")
	}
	if o.FadeBounds != (Rect{}) && !validRenderBounds(o.FadeBounds) {
		return fmt.Errorf("invalid fade bounds")
	}
	if !o.Filter.Identity() {
		f := o.Filter.Normalize()
		for _, v := range []float64{f.Blur, f.Brightness, f.Saturation, f.Contrast, f.Grayscale, f.Sepia} {
			if !finite(v) {
				return fmt.Errorf("filter values must be finite")
			}
		}
	}
	if o.Wipe != nil {
		w := o.Wipe.Normalized()
		for _, v := range []float64{w.Progress, w.Angle, w.Softness, w.OriginX, w.OriginY} {
			if !finite(v) {
				return fmt.Errorf("wipe values must be finite")
			}
		}
	}
	return nil
}
