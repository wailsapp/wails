package fluidui

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"github.com/wailsapp/wails/v3/internal/fluidui/paintcolor"
	"github.com/wailsapp/wails/v3/internal/fluidui/skia"
)

type Rect struct{ X, Y, W, H float64 }

func validRenderBounds(b Rect) bool {
	return finite(b.X) && finite(b.Y) && finite(b.W) && finite(b.H) && b.W > 0 && b.H > 0 &&
		math.Abs(b.X) <= 1e7 && math.Abs(b.Y) <= 1e7 && b.W <= 1e6 && b.H <= 1e6
}

func (r Rect) Contains(x, y float64) bool { return x >= r.X && y >= r.Y && x < r.X+r.W && y < r.Y+r.H }
func (r Rect) Inset(v float64) Rect       { return Rect{r.X + v, r.Y + v, r.W - 2*v, r.H - 2*v} }

// Renderer owns a native surface. Use it on one goroutine and call Close when finished.
// pixelSnapped matches Blink's background painting without changing text layout.
func (b Rect) pixelSnapped() Rect {
	x, y := math.Round(b.X), math.Round(b.Y)
	return Rect{x, y, math.Round(b.X+b.W) - x, math.Round(b.Y+b.H) - y}
}

type Renderer struct {
	gpu              gpuBackend
	skia             *skia.Surface
	fontFile         string
	surface, context uintptr
	pangoContext     uintptr
	width, height    int
	scale            float64
	Theme            Theme
	Font             string
	textFamily       FontFamily
	textScale        float64
	inTooltip        bool
	textDirection    Direction
	paletteTheme     Theme
	layers           map[string]*Renderer
	motionGPU        motionGPUCache
	textEffect       TextEffect
	textTint         color.Color
	panel            *panelPaint // the panel being painted; see panel_paint.go
	skin             Skin        // the painting UI's skin; see paintPart
}

// NewRenderer creates the legacy CPU/Cairo reference renderer. Native
// applications should use newGPURenderer with a GPU backend.
func NewRenderer(width, height int, scale float64, theme Theme) (*Renderer, error) {
	if width <= 0 || height <= 0 || width > 16384 || height > 16384 || scale <= 0 || math.IsNaN(scale) || math.IsInf(scale, 0) {
		return nil, fmt.Errorf("invalid surface dimensions or scale")
	}
	if err := loadNative(); err != nil {
		return nil, err
	}
	s := native.c.SurfaceCreate(0, int32(width), int32(height))
	if status := native.c.SurfaceStatus(s); status != 0 {
		native.c.SurfaceDestroy(s)
		return nil, fmt.Errorf("cairo surface status %d", status)
	}
	r := &Renderer{surface: s, context: native.c.Create(s), width: width, height: height, scale: scale, Theme: theme, Font: "Inter"}
	native.c.Scale(r.context, scale, scale)
	options := native.c.FontOptionsCreate()
	native.c.FontOptionsAntialias(options, 2)
	native.c.FontOptionsHintMetrics(options, 1)
	native.c.SetFontOptions(r.context, options)
	native.c.FontOptionsDestroy(options)
	// Pango's default font map belongs to the current OS thread. Each renderer
	// needs its own map and context: Go may move it between threads, and another
	// renderer may paint concurrently without sharing Pango's mutable caches.
	// FreeType/fontconfig exposes RegisterFont's process-local fonts on every
	// platform; Pango's native Windows and macOS defaults ignore fontconfig.
	fontMap := native.p.CreateFontMap(1) // CAIRO_FONT_TYPE_FT
	if fontMap == 0 {
		r.Close()
		return nil, fmt.Errorf("Pango was built without the FreeType/fontconfig font map")
	}
	r.pangoContext = native.p.CreateContext(fontMap)
	native.p.Unref(fontMap) // The context retains its own reference.
	native.p.UpdateContext(r.context, r.pangoContext)
	native.p.RoundPositions(r.pangoContext, 0)
	return r, nil
}

// Scale returns the number of render-target pixels per logical UI point.
// It is fixed for this renderer's lifetime; changing density requires a new surface.
func (r *Renderer) Scale() float64 { return r.scale }

func (r *Renderer) Close() {
	for _, layer := range r.layers {
		layer.Close()
	}
	r.layers = nil
	r.motionGPU = motionGPUCache{}
	if r.gpu != nil {
		r.gpu.Close()
		r.gpu = nil
	}
	if r.pangoContext != 0 {
		native.p.Unref(r.pangoContext)
		r.pangoContext = 0
	}
	if r.skia != nil {
		r.skia.Close()
		r.skia = nil
	}
	if r.context != 0 {
		native.c.Destroy(r.context)
		native.c.SurfaceDestroy(r.surface)
		r.context = 0
		r.surface = 0
	}
}

func (r *Renderer) Image() *image.RGBA {
	if r.gpu != nil {
		panic("GPU renderer has no CPU frame image; present its GPU render target")
	}
	if r.skia != nil {
		return r.skia.Image()
	}
	img := image.NewRGBA(image.Rect(0, 0, r.width, r.height))
	copySurface(r.surface, img.Pix, r.width, r.height)
	return img
}

func (r *Renderer) source(c color.Color) {
	red, green, blue, a := paintcolor.StraightComponents(c)
	native.c.Source(r.context, float64(red), float64(green), float64(blue), float64(a))
}
func (r *Renderer) Clear() {
	if r.gpu != nil {
		r.gpu.Clear(r.Theme.Background)
		return
	}
	if r.skia != nil {
		r.updatePalette()
		r.skia.Clear(argb(r.Theme.Background))
		return
	}
	r.source(r.Theme.Background)
	native.c.Paint(r.context)
}

func (r *Renderer) roundedPath(b Rect, radius float64) {
	c := native.c
	c.NewPath(r.context)
	radius = math.Max(0, math.Min(radius, math.Min(b.W, b.H)/2))
	if radius == 0 {
		c.Rectangle(r.context, b.X, b.Y, b.W, b.H)
		return
	}
	c.Arc(r.context, b.X+b.W-radius, b.Y+radius, radius, -math.Pi/2, 0)
	c.Arc(r.context, b.X+b.W-radius, b.Y+b.H-radius, radius, 0, math.Pi/2)
	c.Arc(r.context, b.X+radius, b.Y+b.H-radius, radius, math.Pi/2, math.Pi)
	c.Arc(r.context, b.X+radius, b.Y+radius, radius, math.Pi, 3*math.Pi/2)
	c.ClosePath(r.context)
}

func (r *Renderer) Fill(b Rect, radius float64, c color.Color) {
	if r.panel != nil && r.panelFill(b, radius, Paint{Color: nrgba(c)}) {
		return
	}
	if r.gpu != nil {
		r.gpu.Fill(b, radius, c)
		return
	}
	if r.skia != nil {
		r.skiaPaint(c, func(ink uint32) { r.skia.Fill(skiaBox(b), radius, ink) })
		return
	}
	r.roundedPath(b, radius)
	r.source(c)
	native.c.Fill(r.context)
}
func (r *Renderer) Border(b Rect, radius, width float64, c color.Color) {
	if r.panel != nil {
		var mine bool
		if radius, mine = r.panelBorder(b, radius, width, c); mine {
			return
		}
	}
	if r.gpu != nil {
		r.gpu.Border(b, radius, width, c)
		return
	}
	if r.skia != nil {
		r.skiaPaint(c, func(ink uint32) { r.skia.Border(skiaBox(b), radius, width, ink) })
		return
	}
	r.roundedPath(b.Inset(width/2), math.Max(0, radius-width/2))
	r.source(c)
	native.c.LineWidth(r.context, width)
	native.c.Stroke(r.context)
}

// box follows Blink's rounded-border bleed avoidance. Translucent borders
// over translucent backgrounds share a clipped layer; opaque backgrounds can
// be painted directly without allocating and copying a card-sized layer.
func (r *Renderer) box(b Rect, radius float64, bg, border color.Color) {
	if r.panel != nil && r.panelBox(b, radius, bg, border) {
		return
	}
	if r.skia != nil && radius > 0 && paintcolor.Alpha(bg) > 0 && paintcolor.Alpha(bg) < 1 && paintcolor.Alpha(border) > 0 && paintcolor.Alpha(border) < 1 {
		r.clip(b, radius, func() {
			r.opacity(1, func() {
				r.Fill(b, 0, bg)
				r.skiaPaint(border, func(ink uint32) { r.skia.InverseFill(skiaBox(b.Inset(1)), math.Max(0, radius-1), ink) })
			})
		})
		return
	}
	if paintcolor.Alpha(bg) > 0 {
		paint := func() {
			if paintcolor.Alpha(border) == 1 && radius > 0 {
				r.Fill(b.Inset(.5), math.Max(0, radius-.5), bg)
			} else {
				r.Fill(b, radius, bg)
			}
		}
		if r.skia != nil && paintcolor.Alpha(bg) < 1 {
			// The byte raster fast path rounds source alpha before blending.
			// Keep unlayered CSS backgrounds in floating point until restore;
			// the rounded translucent border branch above deliberately uses
			// the browser's separate byte layer instead.
			r.skia.FloatLayer(skiaBox(b), paint)
		} else {
			paint()
		}
	}
	if paintcolor.Alpha(border) > 0 {
		r.Border(b, radius, 1, border)
	}
}

func (r *Renderer) clip(b Rect, radius float64, draw func()) {
	if r.gpu != nil {
		r.gpu.Clip(b, radius, draw)
		return
	}
	if r.skia != nil {
		r.skia.Clip(skiaBox(b), radius, draw)
		return
	}
	native.c.Save(r.context)
	r.roundedPath(b, radius)
	native.c.Clip(r.context)
	draw()
	native.c.Restore(r.context)
}

func (r *Renderer) composited(alpha float64, draw func()) {
	if r.gpu != nil {
		r.gpu.Opacity(alpha, draw)
		return
	}
	if r.skia != nil {
		r.skia.Composited(alpha, draw)
		return
	}
	r.opacity(alpha, draw)
}

// WithOpacity composites everything drawn by draw as one transparent group.
// Values are clamped to [0, 1]; NaN is treated as 1. Zero skips drawing, while
// one avoids allocating a layer. The current clip is preserved.
func (r *Renderer) WithOpacity(value float64, draw func()) {
	if math.IsNaN(value) || value >= 1 {
		draw()
		return
	}
	if value <= 0 {
		return
	}
	r.composited(value, draw)
}

func (r *Renderer) portal(draw func()) {
	if r.gpu != nil {
		r.gpu.Portal(draw)
		return
	}
	if r.skia != nil {
		r.skia.Portal(draw)
		return
	}
	draw()
}

func (r *Renderer) grayscaleText(draw func()) {
	if r.skia != nil {
		r.skia.WithGrayscale(draw)
		return
	}
	draw()
}

func (r *Renderer) layout(label string, size float64, weight int) uintptr {
	l := native.p.CreateLayout(r.pangoContext)
	family, _ := r.fontForText(weight)
	f := native.p.FontCreate(fmt.Sprintf("%s %gpx", family, size))
	native.p.FontWeight(f, int32(weight))
	native.p.SetFont(l, f)
	native.p.FontFree(f)
	native.p.SetText(l, label, -1)
	return l
}

func (r *Renderer) Measure(label string, size float64, weight int) (float64, float64) {
	size *= r.TextScale()
	if r.gpu != nil {
		return r.gpu.Measure(label, size, weight)
	}
	if r.skia != nil {
		family, file := r.fontForText(weight)
		return r.skia.MeasureText(family, file, label, size, weight)
	}
	l := r.layout(label, size, weight)
	defer native.p.Unref(l)
	var w, h int32
	native.p.GetSize(l, &w, &h)
	return float64(w) / 1024, float64(h) / 1024
}

// WithTextTint overrides the foreground colour of text painted in draw. It is
// used by animated colour properties and restored even on panic. A nil tint
// clears the override.
func (r *Renderer) WithTextTint(tint color.Color, draw func()) {
	previous := r.textTint
	r.textTint = tint
	defer func() { r.textTint = previous }()
	draw()
}

// WithTextEffect installs a per-glyph text effect for the nested draw. The
// previous effect is restored even when draw panics. Backends without
// gpuTextEffect paint the ordinary text, so the callback always remains usable.
func (r *Renderer) WithTextEffect(effect TextEffect, draw func()) {
	previous := r.textEffect
	r.textEffect = effect
	defer func() { r.textEffect = previous }()
	draw()
}

func (r *Renderer) Text(b Rect, label string, size float64, weight int, c color.Color, center bool) {
	size *= r.TextScale()
	if r.textTint != nil {
		c = r.textTint
	}
	if r.gpu != nil {
		if r.textEffect != nil {
			if gpu, ok := r.gpu.(gpuTextEffect); ok {
				gpu.TextWithEffect(b, label, size, weight, c, center, 0, r.textEffect)
				return
			}
		}
		r.gpu.Text(b, label, size, weight, c, center, 0)
		return
	}
	if r.skia != nil {
		family, file := r.fontForText(weight)
		if !center && r.textDirection == RightToLeft {
			width, _ := r.skia.MeasureText(family, file, label, size, weight)
			b.X += b.W - width
		}
		r.skiaPaint(c, func(ink uint32) { r.skia.Text(skiaBox(b), family, file, label, size, weight, ink, center) })
		return
	}
	l := r.layout(label, size, weight)
	defer native.p.Unref(l)
	var w, h int32
	native.p.GetSize(l, &w, &h)
	x, y := b.X, b.Y+(b.H-float64(h)/1024)/2
	if center {
		x += (b.W - float64(w)/1024) / 2
	} else if r.textDirection == RightToLeft {
		x += b.W - float64(w)/1024
	}
	r.source(c)
	native.c.MoveTo(r.context, x, y)
	native.p.ShowLayout(r.context, l)
}

// bodyText matches the reference's inherited 21px body line height. The text-sm
// components use 20px; centring the odd line height adds half a logical pixel.
func (r *Renderer) bodyText(b Rect, label string, c color.Color) {
	b.Y += .5
	r.Text(b, label, 14, 400, c, false)
}

func (r *Renderer) line(points [][2]float64, width float64, c color.Color) {
	if r.gpu != nil {
		r.gpu.Line(points, width, c)
		return
	}
	if r.skia != nil {
		r.skiaPaint(c, func(ink uint32) { r.skia.Line(points, width, ink) })
		return
	}
	if len(points) == 0 {
		return
	}
	native.c.NewPath(r.context)
	native.c.MoveTo(r.context, points[0][0], points[0][1])
	for _, p := range points[1:] {
		native.c.LineTo(r.context, p[0], p[1])
	}
	r.source(c)
	native.c.LineWidth(r.context, width)
	native.c.LineCap(r.context, 1)
	native.c.LineJoin(r.context, 1)
	native.c.Stroke(r.context)
}

// Clip limits drawing to a rounded rectangle. The callback runs inside the
// clip and must not retain the renderer. Nesting is supported, and popup
// portals deliberately escape the clip. It does not change layout.
func (r *Renderer) Clip(bounds Rect, radius float64, draw func()) {
	if draw == nil || !validRenderBounds(bounds) {
		return
	}
	r.clip(bounds, max(0, radius), draw)
}

// ClipOutside limits drawing to outside a rounded rectangle: within Clip, a ring
// such as a border is what is left between the two. Experimental.
func (r *Renderer) ClipOutside(bounds Rect, radius float64, draw func()) {
	if draw == nil || !validRenderBounds(bounds) {
		return
	}
	radius = max(0, radius)
	if r.gpu != nil || r.skia != nil {
		r.outside(bounds, radius, draw)
		return
	}
	c := native.c
	c.Save(r.context)
	r.roundedPath(bounds, radius)
	c.Rectangle(r.context, -1e6, -1e6, 2e6, 2e6)
	c.FillRule(r.context, 1) // even-odd: the big rectangle less the rounded one
	c.Clip(r.context)
	draw()
	c.Restore(r.context)
}

// Stroke draws a polyline with round caps and joins. Coordinates are in the
// renderer's current logical space, so a canvas can stroke mapped points
// directly. Nonfinite points reject the whole path; zero width draws nothing.
func (r *Renderer) Stroke(points [][2]float64, width float64, c color.Color) {
	if len(points) < 2 || !finite(width) || width <= 0 {
		return
	}
	for _, p := range points {
		if !finite(p[0]) || !finite(p[1]) {
			return
		}
	}
	r.line(points, width, c)
}

// StrokeDashed strokes a polyline in dashes: dash[0] on and dash[1] off, or dash[0] for
// both, in logical pixels. offset moves the pattern backwards along the line, which is
// how a dashed line is made to march.
func (r *Renderer) StrokeDashed(points [][2]float64, width float64, c color.Color, dash []float64, offset float64) {
	if len(points) < 2 || len(dash) == 0 {
		return
	}
	dashOn, dashOff := dash[0], dash[0]
	if len(dash) > 1 {
		dashOff = dash[1]
	}
	cycle := dashOn + dashOff
	if cycle <= .01 {
		r.Stroke(points, width, c)
		return
	}
	// The offset moves the pattern backwards along the polyline.
	position := -offset
	if position < 0 {
		position += math.Ceil(-position/cycle) * cycle
	}
	drawing := position < dashOn
	remaining := dashOn - position
	if !drawing {
		remaining = cycle - position
	}
	for i := 1; i < len(points); i++ {
		ax, ay := points[i-1][0], points[i-1][1]
		bx, by := points[i][0], points[i][1]
		dx, dy := bx-ax, by-ay
		length := math.Hypot(dx, dy)
		if length < 1e-6 {
			continue
		}
		ux, uy := dx/length, dy/length
		consumed := 0.0
		for consumed < length-1e-6 {
			step := math.Min(remaining, length-consumed)
			if drawing && step > .01 {
				sx, sy := ax+ux*consumed, ay+uy*consumed
				ex, ey := ax+ux*(consumed+step), ay+uy*(consumed+step)
				r.Stroke([][2]float64{{sx, sy}, {ex, ey}}, width, c)
			}
			consumed += step
			remaining -= step
			if remaining <= 1e-6 {
				drawing = !drawing
				remaining = dashOn
				if !drawing {
					remaining = dashOff
				}
			}
		}
	}
}

func (r *Renderer) svgLine(x, y, size float64, points [][2]float64, c color.Color) {
	scale := size / 24
	if r.skia != nil {
		r.skiaPaint(c, func(ink uint32) { r.skia.At(x, y, scale, func() { r.skia.Line(points, 2, ink) }) })
		return
	}
	world := make([][2]float64, len(points))
	for i, p := range points {
		world[i] = [2]float64{x + p[0]*scale, y + p[1]*scale}
	}
	r.line(world, 2*scale, c)
}
func (r *Renderer) svgCircle(x, y, size float64, c color.Color) {
	if r.skia != nil {
		r.skia.At(x, y, size/24, func() {
			r.skiaPaint(c, func(ink uint32) { r.skia.Fill(skia.Box{X: 2, Y: 2, W: 20, H: 20}, 10, ink) })
			r.skiaPaint(c, func(ink uint32) { r.skia.Border(skia.Box{X: 1, Y: 1, W: 22, H: 22}, 11, 2, ink) })
		})
		return
	}
	b := Rect{x + size/24, y + size/24, size * 22 / 24, size * 22 / 24}
	r.Fill(b, b.W/2, c)
}

func (r *Renderer) literalColor(c color.Color, draw func()) {
	if r.skia != nil {
		base, _ := paintcolor.Base(c)
		r.skia.WithColor(argb(base), skiaColor(base), draw)
		return
	}
	draw()
}

func (r *Renderer) resizer(b Rect) {
	// Chromium's pointer resizer occupies the 15px scrollbar corner within
	// the one-pixel border. Each pair of paths uses literal 60% black/white.
	x, y := b.X+b.W-2, b.Y+b.H-16
	paths := [][2][2]float64{{{x, y + 7}, {x - 7, y + 14}}, {{x, y + 11}, {x - 3, y + 14}}}
	for _, c := range []color.Color{alpha(rgb(0), .6), alpha(rgb(0xffffff), .6)} {
		r.literalColor(c, func() {
			if r.skia != nil {
				r.skiaPaint(c, func(ink uint32) { r.skia.Hairlines(paths, 1, ink) })
			} else {
				for _, path := range paths {
					r.line(path[:], 1, c)
				}
			}
		})
		for i := range paths {
			paths[i][0][1]++
			paths[i][1][0]++
		}
	}
}
