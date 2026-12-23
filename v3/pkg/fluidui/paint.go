package fluidui

import (
	"image/color"
	"slices"
)

// ThemeColor names a colour of the active theme. A Paint, ColorStop, BoxShadow,
// Recolor or IconOptions that holds one resolves it each time it draws, so it
// follows a light/dark change. It is a color.Color, so fluidui.Solid and the gradient
// constructors take it like any other; read as a plain color.Color it is the
// neutral light theme's value.
type ThemeColor uint8

const (
	ColorBackground ThemeColor = iota + 1
	ColorForeground
	ColorCard
	ColorPopover
	ColorPrimary
	ColorSecondary
	ColorMuted
	ColorMutedForeground
	ColorAccent
	ColorDestructive
	ColorBorder
	ColorSidebar
)

// In returns the colour's value in theme.
func (c ThemeColor) In(theme Theme) color.NRGBA {
	switch c {
	case ColorBackground:
		return theme.Background
	case ColorForeground:
		return theme.Foreground
	case ColorCard:
		return theme.Card
	case ColorPopover:
		return theme.Popover
	case ColorPrimary:
		return theme.Primary
	case ColorSecondary:
		return theme.Secondary
	case ColorMuted:
		return theme.Muted
	case ColorMutedForeground:
		return theme.MutedForeground
	case ColorAccent:
		return theme.Accent
	case ColorDestructive:
		return theme.Destructive
	case ColorBorder:
		return theme.Border
	case ColorSidebar:
		return theme.Sidebar
	}
	return color.NRGBA{}
}

// RGBA makes a ThemeColor a color.Color.
func (c ThemeColor) RGBA() (r, g, b, a uint32) { return c.In(NeutralLight()).RGBA() }

// RGBA makes a ColorStop a color.Color, so a stop placed by Stop can stand among
// the colours of a gradient.
func (s ColorStop) RGBA() (r, g, b, a uint32) {
	if s.Theme != 0 {
		return s.Theme.RGBA()
	}
	return s.Color.RGBA()
}

// Solid paints one colour, or a ThemeColor that follows the theme.
func Solid(c color.Color) Paint {
	if theme, ok := c.(ThemeColor); ok {
		return Paint{Theme: theme}
	}
	return Paint{Color: nrgba(c)}
}

// Stop places a colour at offset, from 0 to 1, among the colours of a gradient.
func Stop(offset float64, c color.Color) ColorStop {
	stop := ColorStop{Offset: offset}
	if theme, ok := c.(ThemeColor); ok {
		stop.Theme = theme
	} else {
		stop.Color = nrgba(c)
	}
	return stop
}

// LinearFill paints a gradient at a CSS angle in degrees: 0 runs up, 90 to the
// right, 180 down. Colors are spaced evenly unless placed with Stop, which works
// as a CSS stop position does. A gradient takes two to eight colours.
func LinearFill(angle float64, colors ...color.Color) Paint {
	return Paint{Gradient: &Gradient{Kind: AngledGradient, X0: angle, Stops: gradientStops(colors)}}
}

// RadialFill paints CSS's default radial gradient: an ellipse from the centre of
// the box that reaches its corners. Colors are spaced as LinearFill spaces them.
func RadialFill(colors ...color.Color) Paint {
	return Paint{Gradient: &Gradient{Kind: RadialGradient, X0: .5, Y0: .5, X1: farthestCornerRadius, Y1: farthestCornerRadius, Stops: gradientStops(colors)}}
}

// farthestCornerRadius is the normalised radius at which an ellipse centred in a
// box passes through its corners: half the box's side, times √2.
const farthestCornerRadius = .7071067811865476

// BitmapFill paints an image over the whole box, cropped to keep its shape and
// centred, as a photo behind a panel wants. Fit and Repeat change that, Position
// moves it, and Over puts a colour or gradient under it.
func BitmapFill(b *Bitmap) Paint {
	return Paint{Image: &ImagePaint{Bitmap: b, Fit: ImageCover, X: .5, Y: .5}}
}

// TileFill repeats an image at its natural size from the top left of the box, one
// image pixel to one logical pixel, as a pattern wants.
func TileFill(b *Bitmap) Paint {
	return Paint{Image: &ImagePaint{Bitmap: b, Fit: ImageNone, Repeat: Repeat}}
}

// Fit sizes the paint's image. A paint with no image is returned as it is.
func (p Paint) Fit(fit ImageFit) Paint { return p.withImage(func(m *ImagePaint) { m.Fit = fit }) }

// Repeat tiles the paint's image. A paint with no image is returned as it is.
func (p Paint) Repeat(repeat ImageRepeat) Paint {
	return p.withImage(func(m *ImagePaint) { m.Repeat = repeat })
}

// Position places the paint's image like CSS percentages: 0,0 at the top left of
// the box, .5,.5 centred, 1,1 at the bottom right.
func (p Paint) Position(x, y float64) Paint {
	return p.withImage(func(m *ImagePaint) { m.X, m.Y = x, y })
}

func (p Paint) withImage(change func(*ImagePaint)) Paint {
	if p.Image != nil {
		image := *p.Image
		change(&image)
		p.Image = &image
	}
	return p
}

// Over puts p on top of under: a transparent part of p's image or gradient shows
// what is under it. What p holds itself stays on top. The layers keep their order
// whichever way they are joined, so an image is always over a gradient.
func (p Paint) Over(under Paint) Paint {
	if p.Gradient != nil {
		under.Gradient = p.Gradient
	}
	if p.Image != nil {
		under.Image = p.Image
	}
	if p.Color.A != 0 || p.Theme != 0 {
		under.Color, under.Theme = p.Color, p.Theme
	}
	return under
}

func nrgba(c color.Color) color.NRGBA {
	if c == nil {
		return color.NRGBA{}
	}
	return color.NRGBAModel.Convert(c).(color.NRGBA)
}

// gradientStops places colours as CSS places stops: the ends default to 0 and 1, a
// run of unplaced stops is spaced evenly between its neighbours, and a stop before
// an earlier one moves up to it.
func gradientStops(colors []color.Color) []ColorStop {
	stops := make([]ColorStop, len(colors))
	placed := make([]bool, len(colors))
	for i, c := range colors {
		if stop, ok := c.(ColorStop); ok {
			stops[i], placed[i] = stop, true
		} else {
			stops[i] = Stop(0, c)
		}
	}
	if len(stops) == 0 {
		return stops
	}
	placed[0] = placed[0] || len(stops) > 0
	if last := len(stops) - 1; !placed[last] {
		stops[last].Offset, placed[last] = 1, true
	}
	for i := 1; i < len(stops); i++ {
		if placed[i] {
			stops[i].Offset = max(stops[i].Offset, stops[i-1].Offset)
			continue
		}
		end := i
		for !placed[end] {
			end++
		}
		from, to := stops[i-1].Offset, max(stops[end].Offset, stops[i-1].Offset)
		for j := i; j < end; j++ {
			stops[j].Offset, placed[j] = from+(to-from)*float64(j-i+1)/float64(end-i+1), true
		}
	}
	return stops
}

// resolveSurface returns style with its theme colours looked up in theme. It copies
// only what it changes, so a style with none costs nothing.
func resolveSurface(style SurfaceStyle, theme Theme) SurfaceStyle {
	style.Fill, style.Border = resolvePaint(style.Fill, theme), resolvePaint(style.Border, theme)
	if !slices.ContainsFunc(style.Shadows, func(s BoxShadow) bool { return s.Theme != 0 }) {
		return style
	}
	style.Shadows = slices.Clone(style.Shadows) // the widget's own stay themed
	for i, shadow := range style.Shadows {
		if shadow.Theme != 0 {
			style.Shadows[i].Color, style.Shadows[i].Theme = shadow.Theme.In(theme), 0
		}
	}
	return style
}

func resolvePaint(p Paint, theme Theme) Paint {
	if p.Theme != 0 {
		p.Color, p.Theme = p.Theme.In(theme), 0
	}
	g := p.Gradient
	if g == nil {
		return p
	}
	themed := false
	for i := range g.Stops {
		themed = themed || g.Stops[i].Theme != 0
	}
	if !themed {
		return p
	}
	resolved := *g
	resolved.Stops = make([]ColorStop, len(g.Stops))
	for i, stop := range g.Stops {
		if stop.Theme != 0 {
			stop.Color, stop.Theme = stop.Theme.In(theme), 0
		}
		resolved.Stops[i] = stop
	}
	p.Gradient = &resolved
	return p
}
