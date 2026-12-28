package fluidui

import (
	"image"
	"image/color"
	"math"
)

// --- Time ---

// value is what an element's animations make a property at t, over its value
// without them. Later animations win, as in CSS.
func svgAnimated(animations []cssAnimation, property string, t float64, base string, mix func(from, to string, f float64) string) (string, bool) {
	value, found := base, false
	for _, a := range animations {
		if v, ok := a.value(property, t, value, mix); ok {
			value, found = v, true
		}
	}
	return value, found
}

// delta is how far an element's animation has moved what it holds from where it
// was drawn, in root coordinates.
func (n *svgDyn) delta(t float64) VectorMatrix {
	if !n.moves {
		return svgIdentity
	}
	base := n.transform
	if base == "" {
		base = "none"
	}
	value, ok := svgAnimated(n.animations, "transform", t, base, mixTransforms)
	if !ok {
		return svgIdentity
	}
	list, err := parseSVGTransform(value)
	if err != nil {
		return svgIdentity
	}
	m, err := svgTransformMatrix(list)
	if err != nil {
		return svgIdentity
	}
	o := n.origin
	animated := svgMultiply(VectorMatrix{1, 0, 0, 1, o[0], o[1]}, svgMultiply(m, VectorMatrix{1, 0, 0, 1, -o[0], -o[1]}))
	return svgMultiply(n.parent, svgMultiply(animated, svgMultiply(svgInvert(n.local), svgInvert(n.parent))))
}

func (n *svgDyn) alpha(t float64) float64 {
	if !n.fades {
		return 1
	}
	base := n.opacity
	if base == "" {
		base = "1"
	}
	value, _ := svgAnimated(n.animations, "opacity", t, base, mixNumbers)
	return svgOpacity(value)
}

func svgChainAt(chain []*svgDyn, t float64) (VectorMatrix, float64) {
	m, alpha := svgIdentity, 1.
	for _, n := range chain {
		m = svgMultiply(m, n.delta(t))
		alpha *= n.alpha(t)
	}
	return m, alpha
}

// --- Strokes ---

// pieces is the stroke's dashes, with the pattern offset by offset, as lines in root
// coordinates.
func (s svgTraceStroke) pieces(offset float64) [][][2]float64 {
	total := 0.
	for _, d := range s.dash {
		total += d
	}
	if len(s.dash) == 0 || total <= 0 || s.length <= 0 {
		return s.path.Portion(0, 1)
	}
	position := -offset
	position -= math.Ceil(position/total) * total
	var parts [][][2]float64
	for i := 0; position < s.length && i < 100000; i++ {
		on := s.dash[i%len(s.dash)]
		if i%2 == 0 && on > 0 {
			from, to := max(position, 0), min(position+on, s.length)
			if to > from {
				parts = append(parts, s.path.Portion(from/s.length, to/s.length)...)
			}
		}
		position += on
	}
	return parts
}

// svgStrokeOutline is the area a stroke of width along points covers, with round
// joins, as loops that all wind the same way so that filling them nonzero joins them.
func svgStrokeOutline(points [][2]float64, width float64, cap string) VectorPath {
	var outline VectorPath
	half := width / 2
	add := func(loop [][2]float64) {
		area := 0.
		for i := range loop {
			a, b := loop[i], loop[(i+1)%len(loop)]
			area += a[0]*b[1] - b[0]*a[1]
		}
		if area < 0 {
			for i, j := 0, len(loop)-1; i < j; i, j = i+1, j-1 {
				loop[i], loop[j] = loop[j], loop[i]
			}
		}
		outline.loops = append(outline.loops, loop)
		outline.closed = append(outline.closed, true)
	}
	circle := func(c [2]float64) {
		steps := max(8, min(48, int(half*4)))
		loop := make([][2]float64, steps)
		for i := range loop {
			a := 2 * math.Pi * float64(i) / float64(steps)
			loop[i] = [2]float64{c[0] + half*math.Cos(a), c[1] + half*math.Sin(a)}
		}
		add(loop)
	}
	if len(points) < 2 {
		return outline
	}
	first, last := points[0], points[len(points)-1]
	for i := 1; i < len(points); i++ {
		a, b := points[i-1], points[i]
		dx, dy := b[0]-a[0], b[1]-a[1]
		length := math.Hypot(dx, dy)
		if length == 0 {
			continue
		}
		nx, ny := -dy/length*half, dx/length*half
		if cap == "square" {
			if i == 1 {
				a = [2]float64{a[0] - dx/length*half, a[1] - dy/length*half}
			}
			if i == len(points)-1 {
				b = [2]float64{b[0] + dx/length*half, b[1] + dy/length*half}
			}
		}
		add([][2]float64{{a[0] + nx, a[1] + ny}, {b[0] + nx, b[1] + ny}, {b[0] - nx, b[1] - ny}, {a[0] - nx, a[1] - ny}})
		if i < len(points)-1 {
			circle(b)
		}
	}
	if cap == "round" {
		circle(first)
		circle(last)
	}
	return outline
}

// --- Rasterizing ---

// layers turns filled shapes into vector layers, with currentColor as ink.
func (d *svgDocument) layers(fills []svgFill, ink color.NRGBA, opacity float64) []VectorLayer {
	var layers []VectorLayer
	for _, f := range fills {
		alpha := f.opacity * opacity
		layer := VectorLayer{Path: f.path, EvenOdd: f.evenOdd}
		switch {
		case f.paint.gradient != nil:
			box := VectorMatrix{f.bboxRect.W, 0, 0, f.bboxRect.H, f.bboxRect.X, f.bboxRect.Y}
			g, err := d.gradient(f.paint.gradient, box, f.userCTM)
			if err != nil {
				continue
			}
			for i := range g.Stops {
				g.Stops[i].Color.A = uint8(math.Round(float64(g.Stops[i].Color.A) * alpha))
			}
			layer.Gradient = &g
		case f.paint.current:
			layer.Color = ink
			layer.Color.A = uint8(math.Round(float64(ink.A) * alpha))
		default:
			layer.Color = f.paint.color
			layer.Color.A = uint8(math.Round(float64(f.paint.color.A) * alpha))
		}
		layers = append(layers, layer)
	}
	return layers
}

// svgPixels draws layers into premultiplied pixels showing view.
func svgPixels(width, height int, view Rect, layers []VectorLayer) [][4]float64 {
	return svgPixelsInto(nil, width, height, view, layers)
}

func svgPixelsInto(pixels [][4]float64, width, height int, view Rect, layers []VectorLayer) [][4]float64 {
	scaleX, scaleY := float64(width)/view.W, float64(height)/view.H
	if pixels == nil {
		pixels = make([][4]float64, width*height)
	} else {
		clear(pixels)
	}
	coverage := make([]float64, width)
	for _, layer := range layers {
		for row := range height {
			clear(coverage)
			for sample := range vectorSamples {
				y := (float64(row) + (float64(sample)+.5)/vectorSamples) / scaleY
				layer.span(view.Y+y, view.X, scaleX, coverage)
			}
			for column, covered := range coverage {
				if covered <= 0 {
					continue
				}
				ink := layer.Color
				if layer.Gradient != nil {
					ink = layer.Gradient.at(view.X+(float64(column)+.5)/scaleX, view.Y+(float64(row)+.5)/scaleY)
				}
				alpha := min(covered/vectorSamples, 1) * float64(ink.A) / 255
				pixel := &pixels[row*width+column]
				under := 1 - alpha
				pixel[0] = float64(ink.R)/255*alpha + pixel[0]*under
				pixel[1] = float64(ink.G)/255*alpha + pixel[1]*under
				pixel[2] = float64(ink.B)/255*alpha + pixel[2]*under
				pixel[3] = alpha + pixel[3]*under
			}
		}
	}
	return pixels
}

func svgBitmap(pixels [][4]float64, width, height int) (*Bitmap, error) {
	result := image.NewNRGBA(image.Rect(0, 0, width, height))
	for i, pixel := range pixels {
		if pixel[3] <= 0 {
			continue
		}
		to := func(v float64) uint8 { return uint8(math.Round(clamp(v/pixel[3], 0, 1) * 255)) }
		result.SetNRGBA(i%width, i/width, color.NRGBA{to(pixel[0]), to(pixel[1]), to(pixel[2]), uint8(math.Round(clamp(pixel[3], 0, 1) * 255))})
	}
	return NewBitmap(result)
}

// raster is an item's picture over the whole viewBox at width by height pixels, made
// once for each size and ink.
func (d *svgDocument) raster(item *svgItem, width, height int, ink color.NRGBA) (*Bitmap, error) {
	if c := item.cached; c != nil && c.width == width && c.height == height && c.ink == ink {
		return c.bitmap, nil
	}
	pixels, err := d.rasterPixels(nil, item, width, height, ink)
	if err != nil {
		return nil, err
	}
	bitmap, err := svgBitmap(pixels, width, height)
	if err != nil {
		return nil, err
	}
	item.cached = &svgRasterCache{width: width, height: height, ink: ink, bitmap: bitmap}
	return bitmap, nil
}

type svgRasterCache struct {
	width, height int
	ink           color.NRGBA
	bitmap        *Bitmap
	colors        []*Bitmap // a sweep's clip, in each of its colours
}

func (d *svgDocument) rasterPixels(scratch [][4]float64, item *svgItem, width, height int, ink color.NRGBA) ([][4]float64, error) {
	view := d.view
	pixels := svgPixelsInto(scratch, width, height, view, d.layers(item.fills, ink, 1))
	scale := float64(width) / view.W
	keep := func(weights []float64) {
		for i := range pixels {
			for c := range 4 {
				pixels[i][c] *= weights[i]
			}
		}
	}
	if item.clip != nil {
		keep(svgCoverage(width, height, view, item.clip.paths, item.clip.odd))
	}
	if m := item.still; m != nil {
		keep(svgMaskWeights(width, height, view, m.region, svgPixels(width, height, view, d.layers(m.fills, ink, 1))))
	}
	if item.blur > 0 {
		sharp := pixels
		if item.sharpToo {
			sharp = append([][4]float64(nil), pixels...)
		}
		gaussian(pixels, width, height, item.blur*scale)
		if item.sharpToo {
			for i := range pixels {
				under := 1 - sharp[i][3]
				for c := range 4 {
					pixels[i][c] = sharp[i][c] + pixels[i][c]*under
				}
			}
		}
	}
	if item.offsetX != 0 || item.offsetY != 0 {
		pixels = svgShift(pixels, width, height, int(math.Round(item.offsetX*scale)), int(math.Round(item.offsetY*scale)))
	}
	return pixels, nil
}

// svgCoverage is how much of each pixel the paths cover.
func svgCoverage(width, height int, view Rect, paths []VectorPath, odd []bool) []float64 {
	layers := make([]VectorLayer, len(paths))
	for i, path := range paths {
		layers[i] = VectorLayer{Path: path, Color: color.NRGBA{255, 255, 255, 255}, EvenOdd: odd[i]}
	}
	pixels := svgPixels(width, height, view, layers)
	weights := make([]float64, len(pixels))
	for i, pixel := range pixels {
		weights[i] = pixel[3]
	}
	return weights
}

// svgMaskWeights is a mask's luminance, inside its region.
func svgMaskWeights(width, height int, view Rect, region Rect, mask [][4]float64) []float64 {
	weights := make([]float64, len(mask))
	scaleX, scaleY := float64(width)/view.W, float64(height)/view.H
	for i, pixel := range mask {
		x, y := view.X+(float64(i%width)+.5)/scaleX, view.Y+(float64(i/width)+.5)/scaleY
		if x < region.X || y < region.Y || x > region.X+region.W || y > region.Y+region.H {
			continue
		}
		weights[i] = .2125*pixel[0] + .7154*pixel[1] + .0721*pixel[2]
	}
	return weights
}

func svgShift(pixels [][4]float64, width, height, dx, dy int) [][4]float64 {
	moved := make([][4]float64, len(pixels))
	for y := range height {
		for x := range width {
			sx, sy := x-dx, y-dy
			if sx >= 0 && sy >= 0 && sx < width && sy < height {
				moved[y*width+x] = pixels[sy*width+sx]
			}
		}
	}
	return moved
}

// --- Masks drawn in strips ---

// maskSampler resolves the animated transforms and gradients once for all
// the strips of this mask at time t. Only the sample coordinate changes.
func (d *svgDocument) maskSampler(m *svgMaskUse, t float64, ink color.NRGBA) func(float64) float64 {
	type strip struct {
		from, to, center float64
		color            color.NRGBA
		gradient         VectorGradient
		opacity, fade    float64
	}
	lo, hi := m.region.X, m.region.X+m.region.W
	if m.axis == 1 {
		lo, hi = m.region.Y, m.region.Y+m.region.H
	}
	strips := make([]strip, 0, len(m.rects))
	for _, r := range m.rects {
		moved, fade := svgChainAt(r.chain, t)
		whole := svgMultiply(moved, r.ctm)
		box := svgPathBounds(svgRectPath(r.rect).Transform(whole))
		s := strip{from: box.X, to: box.X + box.W, center: box.Y + box.H/2, opacity: r.opacity, fade: fade, color: r.paint.color}
		if m.axis == 1 {
			s.from, s.to, s.center = box.Y, box.Y+box.H, box.X+box.W/2
		}
		switch {
		case r.paint.gradient != nil:
			g, err := d.gradient(r.paint.gradient, VectorMatrix{r.rect.W, 0, 0, r.rect.H, r.rect.X, r.rect.Y}, whole)
			if err != nil || len(g.Stops) == 0 {
				continue
			}
			s.gradient = g
		case r.paint.current:
			s.color = ink
		case r.paint.none:
			continue
		}
		strips = append(strips, s)
	}
	return func(u float64) float64 {
		if u < lo || u > hi {
			return 0
		}
		light := 0.
		for _, s := range strips {
			if u < s.from || u > s.to {
				continue
			}
			c := s.color
			if len(s.gradient.Stops) != 0 {
				x, y := u, s.center
				if m.axis == 1 {
					x, y = y, x
				}
				c = s.gradient.at(x, y)
			}
			a := float64(c.A) / 255 * s.opacity * s.fade
			l := (.2125*float64(c.R) + .7154*float64(c.G) + .0721*float64(c.B)) / 255
			light = l*a + light*(1-a)
		}
		return light
	}
}

// strips draws draw through a moving mask: a strip at a time across span, each as
// strong as the mask is there. Strips the mask treats alike are drawn as one.
func (d *svgDocument) strips(r *Renderer, m *svgMaskUse, t float64, ink color.NRGBA, span, whole Rect, place func(x, y float64) (float64, float64), unit float64, draw func()) {
	from, to := span.X, span.X+span.W
	if m.axis == 1 {
		from, to = span.Y, span.Y+span.H
	}
	if to <= from {
		return
	}
	step := 1 / unit // a device pixel, in root units
	count := min(2048, int(math.Ceil((to-from)/step)))
	if count <= 0 {
		return
	}
	step = (to - from) / float64(count)
	sample := d.maskSampler(m, t, ink)
	start, level := from, sample(from+step/2)
	flush := func(end float64) {
		if level <= 1./512 {
			return
		}
		var clip Rect
		if m.axis == 0 {
			x0, _ := place(start, 0)
			x1, _ := place(end, 0)
			x0, x1 = svgSnap(r, x0), svgSnap(r, x1)
			clip = Rect{X: x0, Y: whole.Y, W: x1 - x0, H: whole.H}
		} else {
			_, y0 := place(0, start)
			_, y1 := place(0, end)
			y0, y1 = svgSnap(r, y0), svgSnap(r, y1)
			clip = Rect{X: whole.X, Y: y0, W: whole.W, H: y1 - y0}
		}
		if clip.W <= 0 || clip.H <= 0 {
			return
		}
		r.Clip(clip, 0, func() {
			if level >= 1-1./512 {
				draw()
			} else {
				r.WithOpacity(level, draw)
			}
		})
	}
	for i := 1; i < count; i++ {
		u := from + step*float64(i)
		next := sample(u + step/2)
		if math.Abs(next-level) > 1./255 {
			flush(u)
			start, level = u, next
		}
	}
	flush(to)
}

// svgSnap rounds a logical coordinate to the device pixel grid, so that strips meet
// with no seam between them.
func svgSnap(r *Renderer, v float64) float64 {
	pixel := 1 / r.Scale()
	return math.Round(v/pixel) * pixel
}

// --- Drawing ---

// paint draws the document into dest, as it is t seconds in, with currentColor ink.
func (d *svgDocument) paint(r *Renderer, dest Rect, t float64, reduced bool, ink color.NRGBA) error {
	s, err := d.scene(reduced)
	if err != nil {
		return err
	}
	if math.IsInf(t, 1) {
		// The end: where it rests, or for an animation that repeats for ever, its start.
		t = s.end
		if math.IsInf(t, 1) {
			t = 0
		}
	}
	view := d.view
	k := math.Min(dest.W/view.W, dest.H/view.H)
	if k <= 0 || !finite(k) {
		return nil
	}
	ox, oy := dest.X+(dest.W-view.W*k)/2, dest.Y+(dest.H-view.H*k)/2
	place := func(x, y float64) (float64, float64) { return ox + (x-view.X)*k, oy + (y-view.Y)*k }
	unit := k * r.Scale() // device pixels in a root unit
	width, height := int(math.Ceil(view.W*unit)), int(math.Ceil(view.H*unit))
	if width <= 0 || height <= 0 || width > 16384 || height > 16384 {
		return nil
	}
	whole := Rect{X: ox, Y: oy, W: view.W * k, H: view.H * k}
	d.mu.Lock()
	defer d.mu.Unlock()
	r.Clip(whole, 0, func() {
		for _, item := range s.items {
			moved, fade := svgChainAt(item.chain, t)
			alpha := fade * item.opacity
			if alpha <= 0 {
				continue
			}
			masked := func(span Rect, draw func()) {
				if item.mask == nil {
					draw()
					return
				}
				d.strips(r, item.mask, t, ink, span, whole, place, unit, draw)
			}
			switch item.kind {
			case svgRaster:
				bitmap, err2 := d.raster(item, width, height, ink)
				if err2 != nil {
					err = err2
					return
				}
				at := whole
				if moved[1] == 0 && moved[2] == 0 {
					x0, y0 := svgApply(moved, view.X, view.Y)
					x1, y1 := svgApply(moved, view.X+view.W, view.Y+view.H)
					px0, py0 := place(x0, y0)
					px1, py1 := place(x1, y1)
					at = Rect{X: px0, Y: py0, W: px1 - px0, H: py1 - py0}
				}
				// At rest on the pixel grid, it is the picture as rasterised, not a resampled copy.
				if math.Abs(at.W-whole.W) < 1e-6 && math.Abs(at.H-whole.H) < 1e-6 {
					pixel := 1 / r.Scale()
					at = Rect{X: math.Round(at.X/pixel) * pixel, Y: math.Round(at.Y/pixel) * pixel, W: float64(width) * pixel, H: float64(height) * pixel}
				}
				span := svgPathBounds(svgRectPath(view).Transform(moved))
				r.WithOpacity(alpha, func() {
					masked(span, func() { _ = r.DrawBitmap(at, bitmap, ImageFill, 0) })
				})
			case svgTrace:
				d.drawTrace(r, item, t, moved, alpha, ink, place, k, masked)
			case svgSweep:
				if err2 := d.drawSweep(r, item, t, moved, alpha, ink, place, unit, width, height, whole, masked); err2 != nil {
					err = err2
					return
				}
			}
		}
	})
	return err
}

func svgInk(p svgPaint, ink color.NRGBA) color.NRGBA {
	if p.current {
		return ink
	}
	return p.color
}

func (d *svgDocument) drawTrace(r *Renderer, item *svgItem, t float64, moved VectorMatrix, alpha float64, ink color.NRGBA,
	place func(x, y float64) (float64, float64), k float64, masked func(Rect, func())) {
	s := item.trace
	base := s.offset
	if base == "" {
		base = "0"
	}
	offset := svgNumberOr(base, 0, 0)
	for _, n := range s.offsetNode {
		if v, ok := svgAnimated(n.animations, "stroke-dashoffset", t, base, mixNumbers); ok {
			offset = svgNumberOr(v, 0, 0)
		}
	}
	pieces := s.pieces(offset)
	if len(pieces) == 0 {
		return
	}
	c := svgInk(s.paint, ink)
	alpha *= s.opacity * float64(c.A) / 255
	c.A = 255
	if alpha <= 0 {
		return
	}
	width := s.width * k * svgScaleOf(moved)
	pixel := 1 / r.Scale()
	var placed [][][2]float64
	var span Rect
	for i, piece := range pieces {
		points := make([][2]float64, 0, len(piece))
		for _, p := range piece {
			x, y := svgApply(moved, p[0], p[1])
			if i == 0 && len(points) == 0 {
				span = Rect{X: x, Y: y}
			}
			span = svgGrow(span, x, y)
			x, y = place(x, y)
			// Leave out points within a pixel of the last: where a translucent stroke's
			// short lines overlap, it darkens.
			if n := len(points); n == 0 || math.Hypot(x-points[n-1][0], y-points[n-1][1]) >= pixel {
				points = append(points, [2]float64{x, y})
			} else if len(points) > 0 && len(points) == len(piece)-1 {
				points = append(points, [2]float64{x, y})
			}
		}
		if len(points) == 1 {
			points = append(points, points[0])
		}
		placed = append(placed, points)
	}
	line := func(points [][2]float64, w float64) {
		// A line thinner than a pixel is drawn a pixel wide and as faint as the part of
		// the pixel it would cover, as a browser draws it.
		if w >= pixel {
			r.Stroke(points, w, c)
			return
		}
		r.WithOpacity(w/pixel, func() { r.Stroke(points, pixel, c) })
	}
	pad := (s.glow*2 + s.width) * 2
	span = Rect{X: span.X - pad, Y: span.Y - pad, W: span.W + 2*pad, H: span.H + 2*pad}
	r.WithOpacity(alpha, func() {
		masked(span, func() {
			for _, points := range placed {
				if s.glow > 0 {
					// A blur over a moving stroke is drawn as a soft halo around it.
					r.WithOpacity(.3, func() { line(points, width+2*s.glow*k*svgScaleOf(moved)) })
				}
				line(points, width)
			}
		})
	})
}

func svgGrow(r Rect, x, y float64) Rect {
	x0, y0 := min(r.X, x), min(r.Y, y)
	x1, y1 := max(r.X+r.W, x), max(r.Y+r.H, y)
	return Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
}

// drawSweep draws a filled rectangle that moves under a still clip path: the clip's
// shape in each of the rectangle's colours, a strip at a time.
func (d *svgDocument) drawSweep(r *Renderer, item *svgItem, t float64, moved VectorMatrix, alpha float64, ink color.NRGBA,
	place func(x, y float64) (float64, float64), unit float64, width, height int, whole Rect, masked func(Rect, func())) error {
	s := item.sweep
	rectCTM := svgMultiply(moved, s.ctm)
	box := svgPathBounds(svgRectPath(s.rect).Transform(rectCTM))
	var g *VectorGradient
	colors := []color.NRGBA{svgInk(s.paint, ink)}
	if s.paint.gradient != nil {
		resolved, err := d.gradient(s.paint.gradient, VectorMatrix{s.rect.W, 0, 0, s.rect.H, s.rect.X, s.rect.Y}, rectCTM)
		if err != nil {
			return err
		}
		g = &resolved
		colors = colors[:0]
		for _, stop := range resolved.Stops {
			colors = append(colors, stop.Color)
		}
	}
	// The clip's shape, once in each colour.
	c := item.cached
	if c == nil || c.width != width || c.height != height || c.ink != ink || len(c.colors) != len(colors) {
		c = &svgRasterCache{width: width, height: height, ink: ink}
		for _, solid := range colors {
			solid.A = 255
			layers := make([]VectorLayer, len(s.clip.paths))
			for i, path := range s.clip.paths {
				layers[i] = VectorLayer{Path: path, Color: solid, EvenOdd: s.clip.odd[i]}
			}
			bitmap, err := svgBitmap(svgPixels(width, height, d.view, layers), width, height)
			if err != nil {
				return err
			}
			c.colors = append(c.colors, bitmap)
		}
		item.cached = c
	}
	view := d.view
	pixel := 1 / r.Scale()
	vx, vy := place(view.X, view.Y)
	at := Rect{X: math.Round(vx/pixel) * pixel, Y: math.Round(vy/pixel) * pixel, W: float64(width) * pixel, H: float64(height) * pixel}
	axis := 0
	if g != nil && math.Abs(g.Y2-g.Y1) > math.Abs(g.X2-g.X1) {
		axis = 1
	}
	from, to := box.X, box.X+box.W
	if axis == 1 {
		from, to = box.Y, box.Y+box.H
	}
	count := min(1024, int(math.Ceil((to-from)*unit)))
	if count <= 0 {
		return nil
	}
	step := (to - from) / float64(count)
	alpha *= s.opacity
	r.WithOpacity(alpha, func() {
		masked(box, func() {
			for i := range count {
				u0 := from + step*float64(i)
				mid := u0 + step/2
				var clip Rect
				if axis == 0 {
					x0, _ := place(u0, 0)
					x1, _ := place(u0+step, 0)
					x0, x1 = svgSnap(r, x0), svgSnap(r, x1)
					clip = Rect{X: x0, Y: whole.Y, W: x1 - x0, H: whole.H}
				} else {
					_, y0 := place(0, u0)
					_, y1 := place(0, u0+step)
					y0, y1 = svgSnap(r, y0), svgSnap(r, y1)
					clip = Rect{X: whole.X, Y: y0, W: whole.W, H: y1 - y0}
				}
				if clip.W <= 0 || clip.H <= 0 {
					continue
				}
				// Which two colours it is between there, and how far.
				lower, upper, f := 0, 0, 0.
				if g != nil {
					x, y := mid, box.Y+box.H/2
					if axis == 1 {
						x, y = box.X+box.W/2, mid
					}
					lower, upper, f = g.between(x, y)
				}
				r.Clip(clip, 0, func() {
					a := float64(colors[lower].A)/255*(1-f) + float64(colors[upper].A)/255*f
					if a <= 0 {
						return
					}
					r.WithOpacity(a, func() {
						_ = r.DrawBitmap(at, c.colors[lower], ImageFill, 0)
						if upper != lower && f > 0 {
							r.WithOpacity(f, func() { _ = r.DrawBitmap(at, c.colors[upper], ImageFill, 0) })
						}
					})
				})
			}
		})
	})
	return nil
}

// between finds the stops either side of a point, and how far it is from the lower
// to the upper.
func (g VectorGradient) between(x, y float64) (int, int, float64) {
	dx, dy := g.X2-g.X1, g.Y2-g.Y1
	span := dx*dx + dy*dy
	t := 0.
	if span > 0 {
		t = clamp(((x-g.X1)*dx+(y-g.Y1)*dy)/span, 0, 1)
	}
	if len(g.Stops) == 0 || t <= g.Stops[0].Offset {
		return 0, 0, 0
	}
	for i := 1; i < len(g.Stops); i++ {
		if t <= g.Stops[i].Offset {
			f := 1.
			if gap := g.Stops[i].Offset - g.Stops[i-1].Offset; gap > 0 {
				f = (t - g.Stops[i-1].Offset) / gap
			}
			return i - 1, i, f
		}
	}
	last := len(g.Stops) - 1
	return last, last, 0
}

// rasterize is the finished picture, at width by height pixels, made without a
// renderer: what is still, as it is at the end, under its masks there. Strokes are
// filled as their outlines.
func (d *svgDocument) rasterize(width, height int, ink color.NRGBA) (*Bitmap, error) {
	s, err := d.scene(false)
	if err != nil {
		return nil, err
	}
	t := s.end
	if math.IsInf(t, 1) {
		t = 0
	}
	view := d.view
	total := make([][4]float64, width*height)
	// Once composited into total, the item buffer can be cleared and
	// reused by the next item. It never escapes this decode.
	var scratch [][4]float64
	scaleX := float64(width) / view.W
	over := func(pixels [][4]float64, alpha float64, mask []float64, vertical bool) {
		for i, p := range pixels {
			if p[3] <= 0 {
				continue
			}
			a := alpha
			if mask != nil {
				if vertical {
					a *= mask[i/width]
				} else {
					a *= mask[i%width]
				}
				if a <= 0 {
					continue
				}
			}
			under := 1 - p[3]*a
			for c := range 4 {
				total[i][c] = p[c]*a + total[i][c]*under
			}
		}
	}
	for _, item := range s.items {
		_, alpha := svgChainAt(item.chain, t)
		alpha *= item.opacity
		if alpha <= 0 {
			continue
		}
		var mask []float64
		vertical := false
		if m := item.mask; m != nil {
			// The mask changes along one axis. Sample once per column or row.
			sample := d.maskSampler(m, t, ink)
			start, count := view.X, width
			vertical = m.axis == 1
			if vertical {
				start, count = view.Y, height
			}
			mask = make([]float64, count)
			for i := range mask {
				mask[i] = sample(start + (float64(i)+.5)/scaleX)
			}
		}
		switch item.kind {
		case svgRaster:
			scratch, err = d.rasterPixels(scratch, item, width, height, ink)
			if err != nil {
				return nil, err
			}
			over(scratch, alpha, mask, vertical)
		case svgTrace:
			offset := svgNumberOr(svgOr(item.trace.offset, "0"), 0, 0)
			for _, n := range item.trace.offsetNode {
				if v, ok := svgAnimated(n.animations, "stroke-dashoffset", t, svgOr(item.trace.offset, "0"), mixNumbers); ok {
					offset = svgNumberOr(v, 0, 0)
				}
			}
			var fills []svgFill
			for _, piece := range item.trace.pieces(offset) {
				fills = append(fills, svgFill{path: svgStrokeOutline(piece, item.trace.width, item.trace.cap), paint: item.trace.paint, opacity: item.trace.opacity})
			}
			if len(fills) != 0 {
				scratch = svgPixelsInto(scratch, width, height, view, d.layers(fills, ink, 1))
				over(scratch, alpha, mask, vertical)
			}
		case svgSweep:
			// A sweep that has ended has gone by; one at rest shows the rectangle's
			// colour under the clip.
			continue
		}
	}
	return svgBitmap(total, width, height)
}
