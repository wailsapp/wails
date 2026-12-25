package gpudraw

import (
	"image/color"
	"math"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// DrawSurface renders decoration directly into the current target. Gradients
// and shadow coverage are evaluated per fragment, without intermediate images.
func (b *Backend) DrawSurface(bounds fluidui.Rect, style fluidui.SurfaceStyle) bool {
	if b.closed || !validRect(bounds) {
		return false
	}
	if b.drawSolidSurface(bounds, style) {
		return true
	}
	if loadShader(&b.shared.surface, surfaceShader) != nil {
		return false
	}
	if b.recording() {
		style.Shadows = append([]fluidui.BoxShadow(nil), style.Shadows...)
		style.Fill.Gradient, style.Border.Gradient = copyGradient(style.Fill.Gradient), copyGradient(style.Border.Gradient)
		if image := style.Fill.Image; image != nil {
			copied := *image
			style.Fill.Image = &copied
		}
		b.recCall(&Entry{Op: OpSurface, r: bounds, x: style})
		defer b.recEnd()
	}
	b.Flush()
	r := b.physical(bounds)
	radius := math.Min(style.Radius*b.scale, math.Min(r.W, r.H)/2)
	for _, inset := range []bool{false, true} {
		if inset {
			if style.Fill.Gradient != nil { // (CSS: the colour shows through the gradient)
				b.surfacePaint(r, radius, 0, fluidui.Paint{Color: style.Fill.Color}, nil)
			}
			b.surfacePaint(r, radius, 0, style.Fill, nil)
			b.surfaceImage(bounds, r, radius, style)
		}
		for i := len(style.Shadows) - 1; i >= 0; i-- {
			s := style.Shadows[i]
			if s.Inset == inset {
				shadowBox, shadowRadius := r, radius
				if inset {
					shadowBox = r.Inset(style.BorderWidth * b.scale)
					shadowRadius = max(0, radius-style.BorderWidth*b.scale)
				}
				b.surfacePaint(shadowBox, shadowRadius, 0, fluidui.Paint{Color: s.Color}, &s)
			}
		}
	}
	if style.BorderWidth > 0 {
		b.surfacePaint(r, radius, style.BorderWidth*b.scale, style.Border, nil)
	}
	return true
}

// Solid panels have the same rounded coverage in the shape shader.
// Record them as ordinary fills and borders so scrolling a panel into
// view needn't compile the image and shadow shader on the first replay.
func (b *Backend) drawSolidSurface(bounds fluidui.Rect, style fluidui.SurfaceStyle) bool {
	if len(style.Shadows) != 0 || style.Fill.Gradient != nil || style.Fill.Image != nil || style.Border.Gradient != nil {
		return false
	}
	if style.Fill.Color.A != 0 {
		b.Fill(bounds, style.Radius, style.Fill.Color)
	}
	if style.BorderWidth > 0 && style.Border.Color.A != 0 {
		b.Border(bounds, style.Radius, style.BorderWidth, style.Border.Color)
	}
	return true
}

func (b *Backend) surfacePaint(r fluidui.Rect, radius, stroke float64, paint fluidui.Paint, shadow *fluidui.BoxShadow) {
	if paint.Gradient == nil && paint.Color.A == 0 {
		return
	}
	u := b.clipUniforms()
	u["SurfaceBox"] = []float32{float32(r.X), float32(r.Y), float32(r.W), float32(r.H)}
	u["SurfaceRadius"], u["SurfaceStroke"] = float32(radius), float32(stroke)
	putPaintUniforms(u, paint, r)
	area := r.Inset(-1)
	if shadow != nil {
		area = b.surfaceShadowUniforms(u, r, radius, *shadow)
	}
	b.shaderQuad(b.shared.surface, area, u, nil)
}

// gradientAxis is the gradient's geometry as the shader reads it, in physical pixels
// from the box's corner: for a linear gradient a point and the rate its stops advance
// along each axis, and for a radial one a centre and radii. An AngledGradient and a
// CircleGradient depend on the box's shape, so they can only be known here.
func gradientAxis(g *fluidui.Gradient, box fluidui.Rect) [4]float32 {
	w, h := box.W, box.H
	x, y := g.X0*w, g.Y0*h
	switch g.Kind {
	case fluidui.RadialGradient:
		return [4]float32{float32(x), float32(y), float32(g.X1 * w), float32(g.Y1 * h)}
	case fluidui.CircleGradient:
		radius := g.X1 * math.Hypot(math.Max(x, w-x), math.Max(y, h-y))
		return [4]float32{float32(x), float32(y), float32(radius), float32(radius)}
	case fluidui.AngledGradient:
		sin, cos := math.Sincos(g.X0 * math.Pi / 180)
		length := math.Max(math.Abs(w*sin)+math.Abs(h*cos), 1e-6)
		dx, dy := sin/length, -cos/length
		return [4]float32{float32(w/2 - sin*length/2), float32(h/2 + cos*length/2), float32(dx), float32(dy)}
	}
	dx, dy := g.X1-g.X0, g.Y1-g.Y0
	square := math.Max(dx*dx+dy*dy, 1e-6)
	return [4]float32{float32(x), float32(y), float32(dx / square / w), float32(dy / square / h)}
}

func putPaintUniforms(u map[string]any, paint fluidui.Paint, box fluidui.Rect) {
	var offsets [8]float32
	var colors [32]float32
	count, kind := 1, 0
	var axis [4]float32
	colors[0], colors[1], colors[2], colors[3] = colorFloats(paint.Color)
	if g := paint.Gradient; g != nil {
		count, kind = min(len(g.Stops), 8), 1
		if g.Kind == fluidui.RadialGradient || g.Kind == fluidui.CircleGradient {
			kind = 2
		}
		axis = gradientAxis(g, box)
		for i, stop := range g.Stops[:count] {
			offsets[i] = float32(stop.Offset)
			colors[i*4], colors[i*4+1], colors[i*4+2], colors[i*4+3] = colorFloats(stop.Color)
		}
	}
	u["PaintKind"], u["PaintAxis"], u["StopCount"] = kind, axis[:], count
	u["StopOffsets"], u["StopColors"] = offsets[:], colors[:]
}

func (b *Backend) surfaceShadowUniforms(u map[string]any, r fluidui.Rect, radius float64, s fluidui.BoxShadow) fluidui.Rect {
	spread := s.Spread * b.scale
	mode := 1
	if s.Inset {
		spread = -spread
		mode = 2
	}
	box := r.Inset(-spread)
	box.X += s.X * b.scale
	box.Y += s.Y * b.scale
	u["ShadowMode"] = mode
	u["ShadowBox"] = []float32{float32(box.X), float32(box.Y), float32(box.W), float32(box.H)}
	cornerSpread := spread
	if spread > radius {
		ratio := radius/spread - 1
		cornerSpread *= 1 + ratio*ratio*ratio
	}
	u["ShadowRadius"] = float32(max(0, min(radius+cornerSpread, min(box.W, box.H)/2)))
	u["ShadowBlur"] = float32(s.Blur * b.scale)
	if s.Inset {
		return r.Inset(-1)
	}
	return box.Inset(-max(1, s.Blur*b.scale*3))
}

func (b *Backend) shaderQuad(shader *gpu.Shader, area fluidui.Rect, uniforms map[string]any, source *gpu.Image) {
	if !validRect(area) {
		return
	}
	if b.quad(rectCorners(area), rectCorners(area), [4]float64{}, color.NRGBA{255, 255, 255, 255}) {
		b.submitShader(shader, uniforms, source)
	}
}
