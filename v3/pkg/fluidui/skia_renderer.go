package fluidui

import (
	"fmt"
	"image/color"
	"math"
	"path/filepath"

	"github.com/wailsapp/wails/v3/internal/fluidui/paintcolor"
	"github.com/wailsapp/wails/v3/internal/fluidui/skia"
)

func newSkiaRenderer(width, height int, scale float64, theme Theme, options skia.Options) (*Renderer, error) {
	if scale <= 0 || math.IsNaN(scale) || math.IsInf(scale, 0) {
		return nil, fmt.Errorf("invalid surface scale")
	}
	font, err := filepath.Abs(options.FontFile)
	if err != nil {
		return nil, err
	}
	if options.Library == "" {
		options.Library = skia.DefaultLibrary()
	}
	s, err := skia.NewWithProfile(options.Library, width, height, options.Profile)
	if err != nil {
		return nil, err
	}
	if err = s.FontReady(font); err != nil {
		s.Close()
		return nil, err
	}
	s.Scale(scale)
	r := &Renderer{skia: s, fontFile: font, width: width, height: height, scale: scale, Theme: theme, Font: "Inter"}
	r.updatePalette()
	return r, nil
}

func argb(c color.Color) uint32 {
	if c == nil {
		return 0
	}
	v := color.NRGBAModel.Convert(c).(color.NRGBA)
	return uint32(v.A)<<24 | uint32(v.R)<<16 | uint32(v.G)<<8 | uint32(v.B)
}
func skiaBox(b Rect) skia.Box { return skia.Box{X: b.X, Y: b.Y, W: b.W, H: b.H} }

func (r *Renderer) opacity(value float64, draw func()) {
	if r.gpu != nil {
		r.gpu.Opacity(value, draw)
		return
	}
	if r.skia != nil {
		r.skia.Opacity(value, draw)
		return
	}
	native.c.PushGroup(r.context)
	draw()
	native.c.PopGroup(r.context)
	native.c.PaintAlpha(r.context, value)
}

func (r *Renderer) shadow(b Rect, radius, blur float64, c color.Color) {
	if r.panel != nil && r.panelShadow(b, radius, blur, c) {
		return
	}
	if r.gpu != nil {
		r.gpu.Shadow(b, radius, blur, c)
		return
	}
	if r.skia != nil {
		r.skiaPaint(c, func(ink uint32) { r.skia.Shadow(skiaBox(b), radius, blur, ink) })
	}
}

func (r *Renderer) outside(b Rect, radius float64, draw func()) {
	if r.panel != nil {
		radius = r.panel.radiusOf(radius)
	}
	if r.gpu != nil {
		r.gpu.Outside(b, radius, draw)
		return
	}
	if r.skia != nil {
		r.skia.Outside(skiaBox(b), radius, draw)
	}
}

func (r *Renderer) shadowXs(b Rect, radius float64, opaque bool) {
	r.shadowClip(b, radius, opaque, func() { r.shadow(Rect{b.X, b.Y + 1, b.W, b.H}, radius, 2, alpha(rgb(0), .05)) })
}

func (r *Renderer) shadowClip(b Rect, radius float64, opaque bool, draw func()) {
	if opaque {
		b = b.Inset(1)
		radius = math.Max(0, radius-1)
	}
	r.outside(b, radius, draw)
}

// browserComposited preserves the transparent raster tiles used by macOS
// Chromium for scrolling contents and panels retained after CSS animation.
func (r *Renderer) browserComposited(draw func()) {
	if r.skia != nil && r.skia.Profile() == skia.ChromiumMacOS {
		r.composited(1, draw)
		return
	}
	draw()
}

func skiaColor(c color.Color) skia.Color {
	r, g, b, a := paintcolor.StraightComponents(c)
	return skia.Color{R: r, G: g, B: b, A: a}
}

// skiaPaint uses the reference palette for byte theme tokens and preserves
// fractional components for other standard Go colours and paint multipliers.
func (r *Renderer) skiaPaint(c color.Color, draw func(uint32)) {
	base, opacity := paintcolor.Base(c)
	key := argb(base)
	ink := skiaColor(base)
	if _, ok := base.(color.NRGBA); ok {
		if opacity == 1 {
			draw(key)
			return
		}
		ink = r.skia.ResolveColor(key)
	}
	ink.A *= float32(opacity)
	r.skia.WithColor(key, ink, func() { draw(key) })
}
