package fluidui

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"runtime"
	"sync"

	"github.com/wailsapp/wails/v3/internal/fluidui/paintcolor"
)

// A surface's gradient on a renderer with no GPU, which is what wails3 shot draws with.
// The gradient is worked out here, pixel by pixel, and the renderer only places the
// result. Cairo has gradients of its own, but it mixes straight colours, so a fade to
// transparent goes through black on the way: a gradient here mixes premultiplied colours.
//
// gradientPosition and gradientInk are gradientAxis and paintAt, the GPU's versions in
// gpudraw/surface.go and surface_shader.go. They have to agree: this picture is how an
// agent sees what a window will look like.

// gradientPixelLimit keeps a vast box, most of it out of sight, to a sensible picture.
// A smaller one is stretched to fit, which only softens a hard stop.
const gradientPixelLimit = 1 << 24

// gradientPosition says how far along g a point is, in a box of w by h from its corner.
func gradientPosition(g *Gradient, w, h float64) func(x, y float64) float64 {
	cx, cy := g.X0*w, g.Y0*h
	ellipse := func(rx, ry float64) func(x, y float64) float64 {
		return func(x, y float64) float64 { return math.Hypot((x-cx)/rx, (y-cy)/ry) }
	}
	line := func(x0, y0, dx, dy float64) func(x, y float64) float64 {
		return func(x, y float64) float64 { return (x-x0)*dx + (y-y0)*dy }
	}
	switch g.Kind {
	case RadialGradient:
		return ellipse(g.X1*w, g.Y1*h)
	case CircleGradient:
		radius := g.X1 * math.Hypot(max(cx, w-cx), max(cy, h-cy))
		return ellipse(radius, radius)
	case AngledGradient:
		sin, cos := math.Sincos(g.X0 * math.Pi / 180)
		length := max(math.Abs(w*sin)+math.Abs(h*cos), 1e-6)
		return line(w/2-sin*length/2, h/2+cos*length/2, sin/length, -cos/length)
	}
	dx, dy := g.X1-g.X0, g.Y1-g.Y0
	square := max(dx*dx+dy*dy, 1e-6)
	return line(cx, cy, dx/square/w, dy/square/h)
}

// gradientStopInk is a stop as gradientInk reads it, premultiplied.
type gradientStopInk struct {
	offset float64
	ink    [4]float64
}

func gradientInks(stops []ColorStop) []gradientStopInk {
	inks := make([]gradientStopInk, len(stops))
	for i, stop := range stops {
		r, g, b, a := paintcolor.Components(stop.Color)
		inks[i] = gradientStopInk{stop.Offset, [4]float64{float64(r), float64(g), float64(b), float64(a)}}
	}
	return inks
}

// gradientInk is the premultiplied colour at t. Equal offsets make a hard stop, and past
// the first and last stops their colours carry on.
func gradientInk(stops []gradientStopInk, t float64) [4]float64 {
	ink := stops[0].ink
	for i := 1; i < len(stops); i++ {
		lo, hi := stops[i-1].offset, stops[i].offset
		if t >= hi {
			ink = stops[i].ink
		} else if t >= lo && hi > lo {
			f := (t - lo) / (hi - lo)
			a, b := stops[i-1].ink, stops[i].ink
			return [4]float64{a[0] + (b[0]-a[0])*f, a[1] + (b[1]-a[1])*f, a[2] + (b[2]-a[2])*f, a[3] + (b[3]-a[3])*f}
		}
	}
	return ink
}

// gradientBitmap draws g for a box of the size given, at scale pixels a point.
func gradientBitmap(g *Gradient, box Rect, scale float64) *Bitmap {
	width, height := box.W*scale, box.H*scale
	if area := width * height; area > gradientPixelLimit {
		shrink := math.Sqrt(gradientPixelLimit / area)
		width, height = width*shrink, height*shrink
	}
	columns, rows := int(max(1, math.Ceil(width))), int(max(1, math.Ceil(height)))
	pixels := image.NewRGBA(image.Rect(0, 0, columns, rows))
	position, stops := gradientPosition(g, box.W, box.H), gradientInks(g.Stops)
	byte8 := func(v float64) uint8 { return uint8(clamp(v, 0, 1)*255 + .5) }
	for row := range rows {
		y := (float64(row) + .5) * box.H / float64(rows)
		line := pixels.Pix[row*pixels.Stride:]
		for column := range columns {
			ink := gradientInk(stops, position((float64(column)+.5)*box.W/float64(columns), y))
			pixel := line[column*4 : column*4+4 : column*4+4]
			pixel[0], pixel[1], pixel[2], pixel[3] = byte8(ink[0]), byte8(ink[1]), byte8(ink[2]), byte8(ink[3])
		}
	}
	return &Bitmap{pixels: pixels}
}

// gradientCache keeps the pictures of gradients drawn lately, by what they are and their
// size: a gradient painted every frame is worked out once, pixel by pixel, and its picture
// stays the same bitmap, which a GPU renderer keeps as one texture. It belongs to the
// render thread.
var gradientCache = struct {
	sync.Mutex
	pictures map[string]*Bitmap
}{pictures: map[string]*Bitmap{}}

const gradientCacheSize = 64

func cachedGradientBitmap(g *Gradient, box Rect, scale float64) *Bitmap {
	key := fmt.Sprintf("%+v|%.1f|%.1f|%.2f", *g, box.W, box.H, scale)
	gradientCache.Lock()
	defer gradientCache.Unlock()
	if bitmap, ok := gradientCache.pictures[key]; ok {
		return bitmap
	}
	if len(gradientCache.pictures) >= gradientCacheSize {
		clear(gradientCache.pictures) // the ones still drawn come straight back
	}
	bitmap := gradientBitmap(g, box, scale)
	gradientCache.pictures[key] = bitmap
	return bitmap
}

// FillGradient paints a gradient over a rounded box, as Fill paints one colour. Its
// coordinates are the box's, X0..X1 and Y0..Y1 from 0 to 1 across it for a linear one.
func (r *Renderer) FillGradient(b Rect, radius float64, g Gradient) error {
	if r.gpuGradient(b, SurfaceStyle{Radius: radius, Fill: Paint{Gradient: &g}}) {
		return nil
	}
	return r.fillGradient(b, radius, &g)
}

// BorderGradient strokes a rounded box's border with a gradient, as Border does with
// one colour.
func (r *Renderer) BorderGradient(b Rect, radius, width float64, g Gradient) error {
	if width > 0 && r.gpuGradient(b, SurfaceStyle{Radius: radius, BorderWidth: width, Border: Paint{Gradient: &g}}) {
		return nil
	}
	return r.strokeGradient(b, radius, width, &g)
}

// gpuGradient has a GPU work a gradient out as it draws it, as it does a surface's. The
// picture fillGradient makes is for a renderer with no GPU: made again for every size a
// box passes through, a window being resized would make one a frame, pixel by pixel.
func (r *Renderer) gpuGradient(b Rect, style SurfaceStyle) bool {
	backend, ok := r.gpu.(SurfaceBackend)
	if !ok || !validRenderBounds(b) || validateSurface(&style) != nil {
		return false
	}
	return backend.DrawSurface(b, style)
}

// fillGradient paints g over a rounded box.
func (r *Renderer) fillGradient(b Rect, radius float64, g *Gradient) error {
	if r.context == 0 && validRenderBounds(b) && finite(radius) {
		if native, ok := r.gpu.(gpuBackendLinearGradient); ok {
			if angle, from, to, ok := twoStopAngle(g); ok {
				native.FillLinearGradient(b, radius, angle, from, to)
				return nil
			}
		}
	}
	bitmap := cachedGradientBitmap(g, b, r.scale)
	if r.context == 0 {
		return r.DrawBitmap(b, bitmap, ImageFill, radius)
	}
	return r.cairoGradient(b, bitmap, func() {
		r.roundedPath(b, radius)
		native.c.Fill(r.context)
	})
}

// strokeGradient paints g over the inner edge of a rounded box, where Border strokes. The
// gradient is the box's, so that it runs on from one side of the border to the other.
func (r *Renderer) strokeGradient(b Rect, radius, width float64, g *Gradient) (err error) {
	if r.context == 0 && validRenderBounds(b) && finite(radius) && finite(width) && width > 0 {
		if native, ok := r.gpu.(gpuBackendLinearGradient); ok {
			if angle, from, to, ok := twoStopAngle(g); ok {
				r.clip(b, radius, func() {
					r.outside(b.Inset(width), max(0, radius-width), func() { native.FillLinearGradient(b, radius, angle, from, to) })
				})
				return nil
			}
		}
	}
	bitmap := cachedGradientBitmap(g, b, r.scale)
	if r.context == 0 {
		r.clip(b, radius, func() {
			r.outside(b.Inset(width), max(0, radius-width), func() { err = r.DrawBitmap(b, bitmap, ImageFill, 0) })
		})
		return err
	}
	return r.cairoGradient(b, bitmap, func() {
		r.roundedPath(b.Inset(width/2), max(0, radius-width/2))
		native.c.LineWidth(r.context, width)
		native.c.Stroke(r.context)
	})
}

// cairoGradient makes a gradient's picture, stretched over box, the colour that paint
// draws with. A source keeps the scale it was set under, and the scale has to be gone
// again by the time paint draws: it would change the width of a stroke.
func (r *Renderer) cairoGradient(box Rect, bitmap *Bitmap, paint func()) error {
	bgra := bitmap.cairoPixels()
	var pin runtime.Pinner
	pin.Pin(&bgra[0])
	defer pin.Unpin()
	width, height := bitmap.Size()
	surface := native.c.SurfaceForData(&bgra[0], 0, int32(width), int32(height), int32(bitmap.pixels.Stride))
	defer native.c.SurfaceDestroy(surface)
	if status := native.c.SurfaceStatus(surface); status != 0 {
		return fmt.Errorf("gradient surface status %d", status)
	}
	x, y := box.W/float64(width), box.H/float64(height)
	native.c.Save(r.context)
	defer native.c.Restore(r.context)
	native.c.Translate(r.context, box.X, box.Y)
	native.c.Scale(r.context, x, y)
	native.c.SourceSurface(r.context, surface, 0, 0)
	pattern := native.c.GetSource(r.context)
	native.c.PatternFilter(pattern, 4) // CAIRO_FILTER_BILINEAR.
	native.c.PatternExtend(pattern, 3) // CAIRO_EXTEND_PAD: nothing fades at the box's edge.
	native.c.Scale(r.context, 1/x, 1/y)
	native.c.Translate(r.context, -box.X, -box.Y)
	paint()
	return nil
}

// gpuBackendLinearGradient optionally paints a two-colour linear gradient at an angle
// on the GPU, with no picture of it made first.
type gpuBackendLinearGradient interface {
	FillLinearGradient(b Rect, radius, angle float64, from, to color.Color)
}

// twoStopAngle is g as a gradient that runs straight from one colour at one side of
// its box to another at the other, which a GPU backend draws without a picture.
func twoStopAngle(g *Gradient) (angle float64, from, to color.NRGBA, ok bool) {
	if g.Kind != AngledGradient || len(g.Stops) != 2 || g.Stops[0].Offset != 0 || g.Stops[1].Offset != 1 || !finite(g.X0) {
		return 0, from, to, false
	}
	return g.X0, g.Stops[0].Color, g.Stops[1].Color, true
}
