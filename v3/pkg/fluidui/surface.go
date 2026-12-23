package fluidui

import (
	"fmt"
	"image/color"
)

// ColorStop is a colour at a normalised position in a gradient. Theme, when set,
// names a colour of the active theme and is used instead of Color.
type ColorStop struct {
	Offset float64
	Color  color.NRGBA
	Theme  ThemeColor `json:",omitempty"`
}

type GradientKind uint8

const (
	LinearGradient GradientKind = iota
	RadialGradient
	// AngledGradient is a linear gradient at the CSS angle X0, in degrees: 0 points
	// up and angles turn clockwise. Its stops stay square to the angle in a box of
	// any shape, and reach the corners, as CSS does.
	AngledGradient
	// CircleGradient is a circle centred at (X0,Y0). Its radius is X1 times the
	// distance from there to the box's farthest corner, so X1 of 1 is CSS's default.
	CircleGradient
)

// Gradient uses normalised box coordinates. Linear gradients run from (X0,Y0)
// to (X1,Y1). Radial gradients are ellipses centred at (X0,Y0), with radii
// (X1,Y1). AngledGradient and CircleGradient say what their coordinates mean.
// Stops are ordered, in [0,1], and limited to eight. Equal offsets make a hard
// stop. Colors interpolate in premultiplied sRGB.
type Gradient struct {
	Kind           GradientKind
	X0, Y0, X1, Y1 float64
	Stops          []ColorStop
}

// Paint fills a surface in layers, as CSS backgrounds do: Color at the bottom,
// Gradient over it, Image over both, so a transparent stop or image shows what is
// under it. Theme, when set, names a colour of the active theme and is used
// instead of Color, so the paint follows a theme change.
//
// A surface's Border takes Color, Theme and Gradient, not Image.
type Paint struct {
	Color    color.NRGBA
	Gradient *Gradient
	Theme    ThemeColor  `json:",omitempty"`
	Image    *ImagePaint `json:",omitempty"`
}

// ImageRepeat says along which axes an image paint tiles.
type ImageRepeat uint8

const (
	NoRepeat ImageRepeat = iota
	Repeat
	RepeatX
	RepeatY
)

// ImagePaint is the image layer of a Paint. Fit sizes one copy of the image in the
// box as ImageFit does, and an empty Fit is ImageCover; ImageNone keeps one image
// pixel to one logical pixel. X and Y place that copy like CSS percentages: 0 at
// the left or top of the box, .5 centred, 1 at the right or bottom. Repeat tiles
// it from there. Fade takes the image out, from 0 (as it is) to 1 (gone), and a
// morph uses it to change images.
//
// A nil Bitmap paints no image. A saved snapshot holds no pixels, so an image
// comes back from JSON without one.
type ImagePaint struct {
	Bitmap *Bitmap `json:"-"`
	Fit    ImageFit
	Repeat ImageRepeat
	X, Y   float64
	Fade   float64
}

// Tile is where one copy of the image lands in box, in the box's coordinates. It
// is empty for a paint with no image.
func (p ImagePaint) Tile(box Rect) Rect {
	width, height := p.Bitmap.Size()
	if width == 0 || height == 0 {
		return Rect{}
	}
	fit := p.Fit
	if fit == "" {
		fit = ImageCover
	}
	_, tile, err := bitmapRects(box, width, height, fit)
	if err != nil {
		return Rect{}
	}
	tile.X, tile.Y = box.X+(box.W-tile.W)*p.X, box.Y+(box.H-tile.H)*p.Y
	return tile
}

// BoxShadow follows CSS box-shadow geometry, in logical pixels. The first
// shadow in a list paints on top. Inset shadows paint above the fill, below the
// border and content. Outer shadows never darken the box interior. Theme, when
// set, names a colour of the active theme and is used instead of Color, so the
// shadow follows a theme change.
type BoxShadow struct {
	X, Y, Blur, Spread float64
	Color              color.NRGBA
	Inset              bool
	Theme              ThemeColor `json:",omitempty"`
}

// SurfaceStyle decorates a rounded box without changing layout or clipping its
// children. Set Widget.Glass separately for a refractive backdrop material.
type SurfaceStyle struct {
	Radius      float64
	Fill        Paint
	Border      Paint
	BorderWidth float64
	Shadows     []BoxShadow
}

// SurfaceParts names parts of a SurfaceStyle.
type SurfaceParts uint8

const (
	SurfaceFill SurfaceParts = 1 << iota
	SurfaceBorder
	SurfaceShadow
	SurfaceRadius

	allSurfaceParts = SurfaceFill | SurfaceBorder | SurfaceShadow | SurfaceRadius
)

// maxSurfaceShadows is how many shadows a surface can have.
const maxSurfaceShadows = 8

// SurfaceBackend is an optional GPU capability. Styles are validated and borrowed
// for the duration of the call. Return false without drawing when unsupported.
type SurfaceBackend interface {
	DrawSurface(Rect, SurfaceStyle) bool
}

// DrawSurface paints a CSS-like box decoration. GPU backends render the full style.
// With no GPU, as in wails3 shot, gradients paint in full, an image is drawn once
// and inset shadows are left out. Theme colours resolve against r.Theme.
func (r *Renderer) DrawSurface(bounds Rect, style SurfaceStyle) error {
	if err := validateSurface(&style); err != nil {
		return err
	}
	if !validRenderBounds(bounds) {
		return nil
	}
	if r.panel != nil {
		var done func()
		style, done = r.panelSurface(bounds, style)
		defer done()
	}
	style = resolveSurface(style, r.Theme)
	if backend, ok := r.gpu.(SurfaceBackend); ok && backend.DrawSurface(bounds, style) {
		return nil
	}
	for i := len(style.Shadows) - 1; i >= 0; i-- {
		s := style.Shadows[i]
		if s.Inset {
			continue
		}
		r.outside(bounds, style.Radius, func() {
			b := bounds.Inset(-s.Spread)
			b.X += s.X
			b.Y += s.Y
			r.shadow(b, max(0, style.Radius+s.Spread), s.Blur, s.Color)
		})
	}
	r.Fill(bounds, style.Radius, style.Fill.Color) // (CSS: the colour shows through a gradient)
	if gradient := style.Fill.Gradient; gradient != nil {
		if err := r.fillGradient(bounds, style.Radius, gradient); err != nil {
			return err
		}
	}
	if image := style.Fill.Image; image != nil {
		if err := r.DrawBitmap(bounds, image.Bitmap, ImageCover, style.Radius); err != nil {
			return err
		}
	}
	if style.BorderWidth > 0 {
		if gradient := style.Border.Gradient; gradient != nil {
			return r.strokeGradient(bounds, style.Radius, style.BorderWidth, gradient)
		}
		r.Border(bounds, style.Radius, style.BorderWidth, style.Border.Color)
	}
	return nil
}

func validateSurface(s *SurfaceStyle) error {
	if s == nil {
		return nil
	}
	if !finite(s.Radius) || s.Radius < 0 || s.Radius > 1e6 || !finite(s.BorderWidth) || s.BorderWidth < 0 || s.BorderWidth > 1e6 || len(s.Shadows) > maxSurfaceShadows {
		return fmt.Errorf("surface requires finite nonnegative radius/border and at most eight shadows")
	}
	for _, p := range []Paint{s.Fill, s.Border} {
		if err := validateGradient(p.Gradient); err != nil {
			return err
		}
		if p.Theme > ColorSidebar {
			return fmt.Errorf("unknown theme colour %d", p.Theme)
		}
	}
	if s.Border.Image != nil {
		return fmt.Errorf("a surface border cannot be an image; use a color or a gradient")
	}
	if err := validateImagePaint(s.Fill.Image); err != nil {
		return err
	}
	for _, shadow := range s.Shadows {
		for _, value := range []float64{shadow.X, shadow.Y, shadow.Blur, shadow.Spread} {
			if !finite(value) || value < -1e4 || value > 1e4 {
				return fmt.Errorf("surface shadow values must be finite and within [-10000,10000]")
			}
		}
		if shadow.Blur < 0 {
			return fmt.Errorf("surface shadow blur must be nonnegative")
		}
	}
	return nil
}

func validateGradient(g *Gradient) error {
	if g == nil {
		return nil
	}
	if g.Kind > CircleGradient || len(g.Stops) < 2 || len(g.Stops) > 8 {
		return fmt.Errorf("gradient requires a supported kind and two to eight stops")
	}
	for _, v := range []float64{g.X0, g.Y0, g.X1, g.Y1} {
		if !finite(v) || v < -1e4 || v > 1e4 {
			return fmt.Errorf("gradient coordinates must be finite and within [-10000,10000]")
		}
	}
	if g.Kind == RadialGradient && (g.X1 <= 0 || g.Y1 <= 0) || g.Kind == CircleGradient && g.X1 <= 0 {
		return fmt.Errorf("radial gradient radii must be positive")
	}
	last := 0.0
	for _, stop := range g.Stops {
		if !finite(stop.Offset) || stop.Offset < last || stop.Offset > 1 {
			return fmt.Errorf("gradient stops must be ordered within [0,1]")
		}
		if stop.Theme > ColorSidebar {
			return fmt.Errorf("unknown theme colour %d", stop.Theme)
		}
		last = stop.Offset
	}
	return nil
}

func validateImagePaint(p *ImagePaint) error {
	if p == nil {
		return nil
	}
	switch p.Fit {
	case "", ImageFill, ImageContain, ImageCover, ImageNone, ImageScaleDown:
	default:
		return fmt.Errorf("unknown image fit %q", p.Fit)
	}
	if p.Repeat > RepeatY {
		return fmt.Errorf("unknown image repeat %d", p.Repeat)
	}
	if !finite(p.X) || !finite(p.Y) || p.X < -1e4 || p.X > 1e4 || p.Y < -1e4 || p.Y > 1e4 {
		return fmt.Errorf("image position must be finite and within [-10000,10000]")
	}
	if !finite(p.Fade) || p.Fade < 0 || p.Fade > 1 {
		return fmt.Errorf("image fade must be from 0 to 1")
	}
	return nil
}

// Elevation returns a fresh shadow recipe. Levels clamp to [0,4]; level zero is
// flat. Dark themes retain contact definition with a subtle light outline,
// supplied by the surface border rather than by changing shadow hue.
func Elevation(level int) []BoxShadow {
	level = max(0, min(4, level))
	if level == 0 {
		return nil
	}
	d := float64(level)
	return []BoxShadow{
		{Y: d, Blur: 2 * d, Spread: -d / 2, Color: color.NRGBA{A: 28}},
		{Y: 2 * d * d, Blur: 4 * d * d, Spread: -d, Color: color.NRGBA{A: 24}},
	}
}
