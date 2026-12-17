package animations

import (
	"image/color"
	"math"
)

// RGBA is a non-premultiplied colour with channels in 0..255. It is a plain
// value so motions can be compared and stored without retaining image/color
// interfaces or pointers.
type RGBA struct{ R, G, B, A float64 }

// RGB builds an opaque colour.
func RGB(r, g, b uint8) RGBA { return RGBA{float64(r), float64(g), float64(b), 255} }

// FromColor converts a standard colour, including color.NRGBA64 and alpha.
func FromColor(c color.Color) RGBA {
	if c == nil {
		return RGBA{}
	}
	r, g, b, a := c.RGBA() // premultiplied 16-bit
	if a == 0 {
		return RGBA{}
	}
	return RGBA{
		R: float64(r) * 255 / float64(a),
		G: float64(g) * 255 / float64(a),
		B: float64(b) * 255 / float64(a),
		A: float64(a) / 257,
	}
}

// Color returns the standard non-premultiplied colour.
func (c RGBA) Color() color.NRGBA {
	return color.NRGBA{clampByte(c.R), clampByte(c.G), clampByte(c.B), clampByte(c.A)}
}

func clampByte(v float64) uint8 {
	if math.IsNaN(v) || v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return uint8(math.Round(v))
}

// WipeShape selects the geometric reveal for a wipe mask.
type WipeShape uint8

const (
	// WipeRect reveals along a straight edge; Angle chooses the direction.
	WipeRect WipeShape = iota
	// WipeCircle reveals from a point outwards.
	WipeCircle
	// WipeClock reveals a clock hand around a point.
	WipeClock
)

// Wipe is a normalised reveal mask. Progress 0 hides the content and 1 shows
// it. Angle is in degrees; 0 reveals left-to-right, 90 top-to-bottom. Softness
// is the fade width as a fraction of the capture diagonal. OriginX/Y are
// normalised capture coordinates for radial shapes.
type Wipe struct {
	Shape            WipeShape
	Progress         float64
	Angle            float64
	Softness         float64
	OriginX, OriginY float64
}

// Normalized clamps a wipe to its valid range.
func (w Wipe) Normalized() Wipe {
	w.Progress = clamp01(w.Progress)
	if math.IsNaN(w.Angle) || math.IsInf(w.Angle, 0) {
		w.Angle = 0
	}
	w.Angle = math.Mod(w.Angle, 360)
	if w.Angle < 0 {
		w.Angle += 360
	}
	w.Softness = clamp01(w.Softness)
	if math.IsNaN(w.OriginX) || math.IsInf(w.OriginX, 0) {
		w.OriginX = .5
	}
	if math.IsNaN(w.OriginY) || math.IsInf(w.OriginY, 0) {
		w.OriginY = .5
	}
	if w.Shape > WipeClock {
		w.Shape = WipeRect
	}
	return w
}

// property is a bit mask of the fields a Props value explicitly specifies.
// Unspecified fields inherit the visual identity when sampled.
type property uint32

const (
	propX property = 1 << iota
	propY
	propXPercent
	propYPercent
	propScaleX
	propScaleY
	propRotate
	propSkewX
	propSkewY
	propOriginX
	propOriginY
	propOpacity
	propBlur
	propBrightness
	propSaturation
	propRadius
	propColor
	propBackground
	propWipe
	propContrast
	propGrayscale
	propSepia
)

const propAll property = (1 << 22) - 1

// Props is a renderer-neutral visual property set. It is a declarative subset
// of the transforms, opacity, filters and masks FluidUI and the HTML compositor
// understand.
//
// Fields are read directly. The With methods set a field and mark it for
// animation; a zero Go value in a Props means "not specified", not "zero", so
// animating back to zero is explicit and unambiguous.
type Props struct {
	X, Y                   float64 // logical-pixel translation
	XPercent, YPercent     float64 // translation relative to the widget's own size
	ScaleX, ScaleY         float64
	Rotate                 float64 // degrees
	SkewX, SkewY           float64 // degrees
	OriginX, OriginY       float64 // normalised; default .5,.5
	Opacity                float64
	Blur                   float64 // logical pixels
	Brightness, Saturation float64 // 1 is unchanged
	Contrast               float64 // 1 is unchanged
	Grayscale, Sepia       float64 // 0 is unchanged, 1 is complete
	Radius                 float64 // logical pixels
	Color, Background      RGBA
	Wipe                   Wipe
	set                    property
}

// NewProps returns an empty property set. Unspecified properties sample as their
// visual identity, so NewProps().WithOpacity(1) is the fully visible state.
func NewProps() Props { return Props{} }

// Identity returns a fully specified, neutral property set.
func Identity() Props {
	p := Props{}
	p.set = propAll
	p.ScaleX, p.ScaleY = 1, 1
	p.OriginX, p.OriginY = .5, .5
	p.Opacity = 1
	p.Brightness, p.Saturation, p.Contrast = 1, 1, 1
	return p
}

// Clone returns an independent copy.
func (p Props) Clone() Props { return p }

// Resolved fills every unspecified property with its visual identity.
func (p Props) Resolved() Props {
	r := p
	if r.set&propScaleX == 0 {
		r.ScaleX = 1
	}
	if r.set&propScaleY == 0 {
		r.ScaleY = 1
	}
	if r.set&propOriginX == 0 {
		r.OriginX = .5
	}
	if r.set&propOriginY == 0 {
		r.OriginY = .5
	}
	if r.set&propOpacity == 0 {
		r.Opacity = 1
	}
	if r.set&propBrightness == 0 {
		r.Brightness = 1
	}
	if r.set&propSaturation == 0 {
		r.Saturation = 1
	}
	if r.set&propContrast == 0 {
		r.Contrast = 1
	}
	if r.set&propWipe == 0 {
		r.Wipe = Wipe{Progress: 1, OriginX: .5, OriginY: .5}
	}
	return r
}

// Merge overlays other's specified properties onto p. It is the primitive
// behind variant inheritance and keyframe composition.
func (p Props) Merge(other Props) Props {
	for _, bit := range allProperties {
		if other.set&bit == 0 {
			continue
		}
		switch bit {
		case propX:
			p.X = other.X
		case propY:
			p.Y = other.Y
		case propXPercent:
			p.XPercent = other.XPercent
		case propYPercent:
			p.YPercent = other.YPercent
		case propScaleX:
			p.ScaleX = other.ScaleX
		case propScaleY:
			p.ScaleY = other.ScaleY
		case propRotate:
			p.Rotate = other.Rotate
		case propSkewX:
			p.SkewX = other.SkewX
		case propSkewY:
			p.SkewY = other.SkewY
		case propOriginX:
			p.OriginX = other.OriginX
		case propOriginY:
			p.OriginY = other.OriginY
		case propOpacity:
			p.Opacity = other.Opacity
		case propBlur:
			p.Blur = other.Blur
		case propBrightness:
			p.Brightness = other.Brightness
		case propSaturation:
			p.Saturation = other.Saturation
		case propRadius:
			p.Radius = other.Radius
		case propColor:
			p.Color = other.Color
		case propBackground:
			p.Background = other.Background
		case propWipe:
			p.Wipe = other.Wipe
		case propContrast:
			p.Contrast = other.Contrast
		case propGrayscale:
			p.Grayscale = other.Grayscale
		case propSepia:
			p.Sepia = other.Sepia
		}
		p.set |= bit
	}
	return p
}

// HasAny reports whether p specifies any property.
func (p Props) HasAny() bool { return p.set != 0 }

// HasTransform reports whether any translate, scale, rotate, skew or origin
// property is explicitly specified.
func (p Props) HasTransform() bool {
	return p.set&(propX|propY|propXPercent|propYPercent|propScaleX|propScaleY|propRotate|propSkewX|propSkewY|propOriginX|propOriginY) != 0
}

// HasForeground reports whether a foreground colour is specified. A background
// colour alone leaves text painting unchanged.
func (p Props) HasForeground() bool { return p.set&propColor != 0 }

// HasOpacity reports whether opacity is explicitly specified.
func (p Props) HasOpacity() bool { return p.set&propOpacity != 0 }

// HasWipe reports whether a wipe mask is explicitly specified.
func (p Props) HasWipe() bool { return p.set&propWipe != 0 }

// HasColor reports whether a foreground or background colour is specified.
func (p Props) HasColor() bool { return p.set&(propColor|propBackground) != 0 }

// HasFilter reports whether any compositor filter property is specified.
func (p Props) HasFilter() bool {
	return p.set&(propBlur|propBrightness|propSaturation|propContrast|propGrayscale|propSepia) != 0
}

// Equal reports whether two property sets specify the same values.
func (p Props) Equal(q Props) bool {
	if p.set != q.set {
		return false
	}
	a, b := p.Resolved(), q.Resolved()
	return a.X == b.X && a.Y == b.Y && a.XPercent == b.XPercent && a.YPercent == b.YPercent && a.ScaleX == b.ScaleX && a.ScaleY == b.ScaleY &&
		a.Rotate == b.Rotate && a.SkewX == b.SkewX && a.SkewY == b.SkewY &&
		a.OriginX == b.OriginX && a.OriginY == b.OriginY && a.Opacity == b.Opacity &&
		a.Blur == b.Blur && a.Brightness == b.Brightness && a.Saturation == b.Saturation &&
		a.Contrast == b.Contrast && a.Grayscale == b.Grayscale && a.Sepia == b.Sepia &&
		a.Radius == b.Radius && a.Color == b.Color && a.Background == b.Background && a.Wipe == b.Wipe
}

// ResolvedEqual compares the visual values of two property sets regardless of
// which properties each side explicitly specified.
func (p Props) ResolvedEqual(q Props) bool {
	a, b := p.Resolved(), q.Resolved()
	return a.X == b.X && a.Y == b.Y && a.XPercent == b.XPercent && a.YPercent == b.YPercent && a.ScaleX == b.ScaleX && a.ScaleY == b.ScaleY &&
		a.Rotate == b.Rotate && a.SkewX == b.SkewX && a.SkewY == b.SkewY &&
		a.OriginX == b.OriginX && a.OriginY == b.OriginY && a.Opacity == b.Opacity &&
		a.Blur == b.Blur && a.Brightness == b.Brightness && a.Saturation == b.Saturation &&
		a.Contrast == b.Contrast && a.Grayscale == b.Grayscale && a.Sepia == b.Sepia &&
		a.Radius == b.Radius && a.Color == b.Color && a.Background == b.Background && a.Wipe == b.Wipe
}

// Properties returns the count of explicitly specified properties; it is
// mainly useful in tests and diagnostics.
func (p Props) Properties() int {
	n := 0
	for bits := p.set; bits != 0; bits &= bits - 1 {
		n++
	}
	return n
}

var allProperties = []property{
	propX, propY, propXPercent, propYPercent, propScaleX, propScaleY, propRotate, propSkewX, propSkewY,
	propOriginX, propOriginY, propOpacity, propBlur, propBrightness,
	propSaturation, propContrast, propGrayscale, propSepia, propRadius,
	propColor, propBackground, propWipe,
}

func (p Props) with(bit property, apply func(*Props)) Props {
	apply(&p)
	p.set |= bit
	return p
}

func (p Props) WithX(v float64) Props { return p.with(propX, func(q *Props) { q.X = v }) }
func (p Props) WithY(v float64) Props { return p.with(propY, func(q *Props) { q.Y = v }) }
func (p Props) WithXPercent(v float64) Props {
	return p.with(propXPercent, func(q *Props) { q.XPercent = v })
}
func (p Props) WithYPercent(v float64) Props {
	return p.with(propYPercent, func(q *Props) { q.YPercent = v })
}
func (p Props) WithTranslate(x, y float64) Props {
	return p.WithX(x).WithY(y)
}
func (p Props) WithScale(v float64) Props {
	return p.WithScaleX(v).WithScaleY(v)
}
func (p Props) WithScaleX(v float64) Props {
	return p.with(propScaleX, func(q *Props) { q.ScaleX = v })
}
func (p Props) WithScaleY(v float64) Props {
	return p.with(propScaleY, func(q *Props) { q.ScaleY = v })
}
func (p Props) WithRotate(degrees float64) Props {
	return p.with(propRotate, func(q *Props) { q.Rotate = degrees })
}
func (p Props) WithSkew(x, y float64) Props {
	return p.WithSkewX(x).WithSkewY(y)
}
func (p Props) WithSkewX(v float64) Props {
	return p.with(propSkewX, func(q *Props) { q.SkewX = v })
}
func (p Props) WithSkewY(v float64) Props {
	return p.with(propSkewY, func(q *Props) { q.SkewY = v })
}
func (p Props) WithOrigin(x, y float64) Props {
	return p.WithOriginX(x).WithOriginY(y)
}
func (p Props) WithOriginX(v float64) Props {
	return p.with(propOriginX, func(q *Props) { q.OriginX = v })
}
func (p Props) WithOriginY(v float64) Props {
	return p.with(propOriginY, func(q *Props) { q.OriginY = v })
}
func (p Props) WithOpacity(v float64) Props {
	return p.with(propOpacity, func(q *Props) { q.Opacity = v })
}
func (p Props) WithBlur(v float64) Props {
	return p.with(propBlur, func(q *Props) { q.Blur = v })
}
func (p Props) WithBrightness(v float64) Props {
	return p.with(propBrightness, func(q *Props) { q.Brightness = v })
}
func (p Props) WithSaturation(v float64) Props {
	return p.with(propSaturation, func(q *Props) { q.Saturation = v })
}
func (p Props) WithContrast(v float64) Props {
	return p.with(propContrast, func(q *Props) { q.Contrast = v })
}
func (p Props) WithGrayscale(v float64) Props {
	return p.with(propGrayscale, func(q *Props) { q.Grayscale = v })
}
func (p Props) WithSepia(v float64) Props {
	return p.with(propSepia, func(q *Props) { q.Sepia = v })
}
func (p Props) WithRadius(v float64) Props {
	return p.with(propRadius, func(q *Props) { q.Radius = v })
}
func (p Props) WithColor(c RGBA) Props {
	return p.with(propColor, func(q *Props) { q.Color = c })
}
func (p Props) WithBackground(c RGBA) Props {
	return p.with(propBackground, func(q *Props) { q.Background = c })
}
func (p Props) WithWipe(w Wipe) Props {
	return p.with(propWipe, func(q *Props) { q.Wipe = w })
}

// Interpolate blends two property sets. Fields specified by either side are
// present in the result; an unspecified side uses its visual identity. This is
// how an initial state of {opacity: 0, y: 24} animates cleanly to {opacity: 1}
// without leaving y at 24.
func Interpolate(a, b Props, t float64) Props {
	t = math.Max(0, math.Min(1, t))
	ar, br := a.Resolved(), b.Resolved()
	out := a
	out.set |= b.set
	lerp := func(x, y float64) float64 { return x + (y-x)*t }
	out.X, out.Y = lerp(ar.X, br.X), lerp(ar.Y, br.Y)
	out.XPercent, out.YPercent = lerp(ar.XPercent, br.XPercent), lerp(ar.YPercent, br.YPercent)
	out.ScaleX, out.ScaleY = lerp(ar.ScaleX, br.ScaleX), lerp(ar.ScaleY, br.ScaleY)
	out.Rotate = lerp(ar.Rotate, br.Rotate)
	out.SkewX, out.SkewY = lerp(ar.SkewX, br.SkewX), lerp(ar.SkewY, br.SkewY)
	out.OriginX, out.OriginY = lerp(ar.OriginX, br.OriginX), lerp(ar.OriginY, br.OriginY)
	out.Opacity = lerp(ar.Opacity, br.Opacity)
	out.Blur = lerp(ar.Blur, br.Blur)
	out.Brightness = lerp(ar.Brightness, br.Brightness)
	out.Saturation = lerp(ar.Saturation, br.Saturation)
	out.Contrast = lerp(ar.Contrast, br.Contrast)
	out.Grayscale = lerp(ar.Grayscale, br.Grayscale)
	out.Sepia = lerp(ar.Sepia, br.Sepia)
	out.Radius = lerp(ar.Radius, br.Radius)
	out.Color = lerpRGBA(ar.Color, br.Color, t)
	out.Background = lerpRGBA(ar.Background, br.Background, t)
	out.Wipe = lerpWipe(ar.Wipe, br.Wipe, t)
	// Resolved fills the unset parts; keep only the union of explicitly set
	// fields so a later Merge can still inherit them.
	out.set = a.set | b.set
	return out
}

func lerpRGBA(a, b RGBA, t float64) RGBA {
	lerp := func(x, y float64) float64 { return x + (y-x)*t }
	return RGBA{lerp(a.R, b.R), lerp(a.G, b.G), lerp(a.B, b.B), lerp(a.A, b.A)}
}

func lerpWipe(a, b Wipe, t float64) Wipe {
	a, b = a.Normalized(), b.Normalized()
	lerp := func(x, y float64) float64 { return x + (y-x)*t }
	angle := lerp(a.Angle, b.Angle)
	// Take the shortest path around the circle.
	if b.Angle-a.Angle > 180 {
		angle = a.Angle + (b.Angle-360-a.Angle)*t
	} else if a.Angle-b.Angle > 180 {
		angle = a.Angle + (b.Angle+360-a.Angle)*t
	}
	return Wipe{
		Shape:    b.Shape,
		Progress: lerp(a.Progress, b.Progress),
		Angle:    angle,
		Softness: lerp(a.Softness, b.Softness),
		OriginX:  lerp(a.OriginX, b.OriginX),
		OriginY:  lerp(a.OriginY, b.OriginY),
	}
}
