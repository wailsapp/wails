//go:build linux || darwin || windows

package skia

import "math"

// Composited models a separate transparent browser compositor layer. LCD text
// cannot retain its RGB subpixel coverage across such a layer.
func (s *Surface) Composited(alpha float64, draw func()) {
	s.api.CompositedAlpha(s.canvas, float32(alpha))
	defer s.api.Restore(s.canvas)
	draw()
}

// Portal draws into a transparent layer while retaining the target's pixel
// geometry for text over opaque child backgrounds.
func (s *Surface) Portal(draw func()) {
	s.api.PortalLayer(s.canvas)
	defer s.api.Restore(s.canvas)
	draw()
}

func (b Box) native() rect {
	return rect{float32(b.X), float32(b.Y), float32(b.X + b.W), float32(b.Y + b.H)}
}

func (s *Surface) Scale(v float64) { s.api.Scale(s.canvas, float32(v), float32(v)) }
func (s *Surface) Fill(b Box, radius float64, argb uint32) {
	radius = math.Max(0, math.Min(radius, math.Min(b.W, b.H)/2))
	s.RoundedRect(float32(b.X), float32(b.Y), float32(b.W), float32(b.H), float32(radius), argb)
}
func (s *Surface) Border(b Box, radius, width float64, argb uint32) {
	r := Box{b.X + width/2, b.Y + width/2, b.W - width, b.H - width}.native()
	s.paintColor(argb)
	s.api.Style(s.paint, 1)
	s.api.StrokeWidth(s.paint, float32(width))
	s.api.RoundRect(s.canvas, &r, float32(math.Max(0, radius-width/2)), float32(math.Max(0, radius-width/2)), s.paint)
	s.api.Style(s.paint, 0)
}
func (s *Surface) InverseFill(b Box, radius float64, argb uint32) {
	p := s.api.PathNew()
	defer s.api.PathDelete(p)
	r := b.native()
	s.api.PathFill(p, 2) // SkPathFillType::kInverseWinding
	s.api.PathRoundedRect(p, &r, float32(radius), float32(radius), 0)
	s.paintColor(argb)
	s.api.Style(s.paint, 0)
	s.api.DrawPath(s.canvas, p, s.paint)
}
func (s *Surface) Clip(b Box, radius float64, draw func()) {
	s.clipOperation(b, radius, 1, draw)
}
func (s *Surface) Outside(b Box, radius float64, draw func()) {
	s.clipOperation(b, radius, 0, draw)
}
func (s *Surface) clipOperation(b Box, radius float64, operation int32, draw func()) {
	s.api.Save(s.canvas)
	defer s.api.Restore(s.canvas)
	r := b.native()
	s.api.ClipRoundedRect(s.canvas, &r, float32(radius), operation, radius > 0)
	draw()
}
func (s *Surface) Opacity(a float64, draw func()) {
	if s.profile == ChromiumMacOS {
		s.Composited(a, draw)
		return
	}
	s.api.LayerAlpha(s.canvas, nil, float32(a))
	defer s.api.Restore(s.canvas)
	draw()
}

// FloatLayer retains fractional source alpha until compositing onto the target.
// Bounds keep this higher-precision allocation local to the painted primitive.
func (s *Surface) FloatLayer(bounds Box, draw func()) {
	b := bounds.native()
	s.api.FloatLayer(s.canvas, &b)
	defer s.api.Restore(s.canvas)
	draw()
}
func (s *Surface) Line(points [][2]float64, width float64, argb uint32) {
	if len(points) == 0 {
		return
	}
	p := s.api.PathNew()
	defer s.api.PathDelete(p)
	s.api.PathMove(p, float32(points[0][0]), float32(points[0][1]))
	for _, v := range points[1:] {
		s.api.PathLine(p, float32(v[0]), float32(v[1]))
	}
	s.paintColor(argb)
	s.api.Style(s.paint, 1)
	s.api.StrokeWidth(s.paint, float32(width))
	s.api.StrokeCap(s.paint, 1)
	s.api.StrokeJoin(s.paint, 1)
	s.api.DrawPath(s.canvas, p, s.paint)
	s.api.Style(s.paint, 0)
}

func (s *Surface) Polygon(points [][2]float64, argb uint32) {
	if len(points) < 3 {
		return
	}
	p := s.api.PathNew()
	defer s.api.PathDelete(p)
	s.api.PathMove(p, float32(points[0][0]), float32(points[0][1]))
	for _, point := range points[1:] {
		s.api.PathLine(p, float32(point[0]), float32(point[1]))
	}
	s.paintColor(argb)
	s.api.Style(s.paint, 0)
	s.api.DrawPath(s.canvas, p, s.paint)
}
func (s *Surface) Shadow(b Box, radius, blur float64, argb uint32) {
	if blur <= 0 {
		s.Fill(b, radius, argb)
		return
	}

	f := s.api.BlurNew(0, float32(blur/2), true)
	s.api.MaskFilter(s.paint, f)
	s.api.BlurUnref(f)
	s.Fill(b, radius, argb)
	s.api.MaskFilter(s.paint, 0)
}

// At renders SVG geometry in its original viewBox, preserving Skia's stroke
// scaling and rounding instead of scaling each path point in Go.
func (s *Surface) At(x, y, scale float64, draw func()) {
	s.api.Save(s.canvas)
	defer s.api.Restore(s.canvas)
	s.api.Translate(s.canvas, float32(x), float32(y))
	s.api.Scale(s.canvas, float32(scale), float32(scale))
	draw()
}

// WithColor distinguishes a literal CSS colour from a theme token with the same
// byte value. Like other surface operations, it runs on the renderer goroutine.
func (s *Surface) WithColor(argb uint32, c Color, draw func()) {
	if s.palette == nil {
		s.palette = make(map[uint32]Color)
	}
	previous, present := s.palette[argb]
	s.palette[argb] = c
	defer func() {
		if present {
			s.palette[argb] = previous
		} else {
			delete(s.palette, argb)
		}
	}()
	draw()
}

// Hairlines follows Chromium's unantialiased, butt-ended resize handle paths.
func (s *Surface) Hairlines(lines [][2][2]float64, width float64, argb uint32) {
	p := s.api.PathNew()
	defer s.api.PathDelete(p)
	for _, line := range lines {
		s.api.PathMove(p, float32(line[0][0]), float32(line[0][1]))
		s.api.PathLine(p, float32(line[1][0]), float32(line[1][1]))
	}
	s.paintColor(argb)
	s.api.PaintAntialias(s.paint, false)
	defer s.api.PaintAntialias(s.paint, true)
	s.api.Style(s.paint, 1)
	s.api.StrokeWidth(s.paint, float32(width))
	s.api.StrokeCap(s.paint, 0)
	s.api.DrawPath(s.canvas, p, s.paint)
	s.api.Style(s.paint, 0)
}
