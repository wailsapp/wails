package pdf

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"sort"

	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
	"golang.org/x/image/vector"
)

type graphicsState struct {
	ctm                          matrix
	fill, stroke                 color.NRGBA
	lineWidth                    float64
	lineCap, lineJoin            int
	fillAlpha, strokeAlpha       float64
	font                         *pdfFont
	fontSize, charSpacing        float64
	wordSpacing, hScale, leading float64
	rise                         float64
	renderMode                   int
	fillSpace, strokeSpace       string
}

type textState struct {
	matrix, line matrix
}

type savedState struct {
	graphics graphicsState
	text     textState
	clip     image.Rectangle
	clipMask *image.Alpha
}

type renderer struct {
	doc       *Document
	page      *page
	img       *image.RGBA
	clip      image.Rectangle
	clipMask  *image.Alpha
	layer     *image.RGBA
	state     graphicsState
	text      textState
	stack     []savedState
	fontCache map[*Object]*pdfFont
	fonts     map[string]*pdfFont
	xobjects  map[string]*Object
	shadings  map[string]*Object
	extGState map[string]*Object
	path      *drawPath
	pending   bool
	evenOdd   bool
}

type drawPoint struct{ x, y float64 }

type drawPath struct {
	subpaths [][]drawPoint
	current  []drawPoint
}

func (p *drawPath) move(x, y float64) {
	p.flush()
	p.current = []drawPoint{{x, y}}
}
func (p *drawPath) line(x, y float64) {
	if len(p.current) == 0 {
		p.move(x, y)
		return
	}
	p.current = append(p.current, drawPoint{x, y})
}
func (p *drawPath) close() {
	if len(p.current) > 0 {
		p.current = append(p.current, p.current[0])
		p.flush()
	}
}
func (p *drawPath) flush() {
	if len(p.current) > 1 {
		p.subpaths = append(p.subpaths, p.current)
	}
	p.current = nil
}

func (p *drawPath) clone() *drawPath {
	out := &drawPath{current: append([]drawPoint(nil), p.current...)}
	out.subpaths = make([][]drawPoint, len(p.subpaths))
	for i, sub := range p.subpaths {
		out.subpaths[i] = append([]drawPoint(nil), sub...)
	}
	return out
}
func (p *drawPath) bounds() image.Rectangle {
	p.flush()
	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	for _, sub := range p.subpaths {
		for _, pt := range sub {
			minX = math.Min(minX, pt.x)
			minY = math.Min(minY, pt.y)
			maxX = math.Max(maxX, pt.x)
			maxY = math.Max(maxY, pt.y)
		}
	}
	if math.IsInf(minX, 1) {
		return image.Rectangle{}
	}
	return image.Rect(int(math.Floor(minX)), int(math.Floor(minY)), int(math.Ceil(maxX)), int(math.Ceil(maxY)))
}

func (d *Document) renderPage(p *page, dpi float64) (image.Image, error) {
	scale := dpi / 72
	b := p.box()
	wPt, hPt := b[2]-b[0], b[3]-b[1]
	if wPt <= 0 || hPt <= 0 {
		return nil, fmt.Errorf("pdf: invalid page box")
	}
	var width, height int
	var initial matrix
	switch p.rotate {
	case 90:
		width, height = int(math.Ceil(hPt*scale)), int(math.Ceil(wPt*scale))
		initial = matrix{0, scale, scale, 0, -b[1] * scale, -b[0] * scale}
	case 180:
		width, height = int(math.Ceil(wPt*scale)), int(math.Ceil(hPt*scale))
		initial = matrix{-scale, 0, 0, scale, b[2] * scale, -b[1] * scale}
	case 270:
		width, height = int(math.Ceil(hPt*scale)), int(math.Ceil(wPt*scale))
		initial = matrix{0, -scale, -scale, 0, b[3] * scale, b[2] * scale}
	default:
		width, height = int(math.Ceil(wPt*scale)), int(math.Ceil(hPt*scale))
		initial = matrix{scale, 0, 0, -scale, -b[0] * scale, b[3] * scale}
	}
	if width <= 0 || height <= 0 || width > 16384 || height > 16384 {
		return nil, fmt.Errorf("pdf: unsupported page dimensions %dx%d", width, height)
	}
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	draw.Draw(img, img.Bounds(), image.NewUniform(color.White), image.Point{}, draw.Src)
	r := &renderer{
		doc: d, page: p, img: img, clip: img.Bounds(), fontCache: map[*Object]*pdfFont{},
		fonts: map[string]*pdfFont{}, xobjects: map[string]*Object{}, shadings: map[string]*Object{}, extGState: map[string]*Object{},
		state: graphicsState{
			ctm: initial, fill: color.NRGBA{0, 0, 0, 255}, stroke: color.NRGBA{0, 0, 0, 255},
			lineWidth: 1, fillAlpha: 1, strokeAlpha: 1, fontSize: 12, hScale: 1,
		},
	}
	r.text = textState{matrix: identity(), line: identity()}
	r.loadResources(p.resources)
	content, err := p.content()
	if err != nil {
		return nil, err
	}
	if len(content) > 0 {
		if err := r.execute(content); err != nil {
			return nil, err
		}
	}
	return img, nil
}

func (r *renderer) loadResources(res *Object) {
	if res == nil {
		return
	}
	res = r.doc.parser.resolve(res)
	if res == nil || res.kind != objDict {
		return
	}
	if fonts := r.doc.parser.resolve(res.dict["Font"]); fonts != nil && fonts.kind == objDict {
		for name, value := range fonts.dict {
			if f := r.loadFont(value); f != nil {
				r.fonts[name] = f
			}
		}
	}
	if xo := r.doc.parser.resolve(res.dict["XObject"]); xo != nil && xo.kind == objDict {
		for name, value := range xo.dict {
			if v := r.doc.parser.resolve(value); v != nil {
				r.xobjects[name] = v
			}
		}
	}
	if sh := r.doc.parser.resolve(res.dict["Shading"]); sh != nil && sh.kind == objDict {
		for name, value := range sh.dict {
			if v := r.doc.parser.resolve(value); v != nil {
				r.shadings[name] = v
			}
		}
	}
	if gs := r.doc.parser.resolve(res.dict["ExtGState"]); gs != nil && gs.kind == objDict {
		for name, value := range gs.dict {
			if v := r.doc.parser.resolve(value); v != nil {
				r.extGState[name] = v
			}
		}
	}
}

func (r *renderer) push() {
	r.stack = append(r.stack, savedState{graphics: r.state, text: r.text, clip: r.clip, clipMask: r.clipMask})
	if len(r.stack) > 256 {
		r.stack = r.stack[:256]
	}
}
func (r *renderer) pop() {
	if n := len(r.stack); n > 0 {
		s := r.stack[n-1]
		r.stack = r.stack[:n-1]
		r.state, r.text = s.graphics, s.text
		r.clip, r.clipMask = s.clip, s.clipMask
	}
}

func (r *renderer) applyMatrix(m matrix) { r.state.ctm = r.state.ctm.mul(m) }

func (r *renderer) setFillGray(v float64) {
	g := clamp01(v)
	r.state.fill = color.NRGBA{uint8(g * 255), uint8(g * 255), uint8(g * 255), uint8(r.state.fillAlpha * 255)}
}
func (r *renderer) setStrokeGray(v float64) {
	g := clamp01(v)
	r.state.stroke = color.NRGBA{uint8(g * 255), uint8(g * 255), uint8(g * 255), uint8(r.state.strokeAlpha * 255)}
}
func (r *renderer) setFillRGB(red, green, blue float64) {
	r.state.fill = color.NRGBA{uint8(clamp01(red) * 255), uint8(clamp01(green) * 255), uint8(clamp01(blue) * 255), uint8(r.state.fillAlpha * 255)}
}
func (r *renderer) setStrokeRGB(red, green, blue float64) {
	r.state.stroke = color.NRGBA{uint8(clamp01(red) * 255), uint8(clamp01(green) * 255), uint8(clamp01(blue) * 255), uint8(r.state.strokeAlpha * 255)}
}
func (r *renderer) setFillCMYK(c, m, y, k float64) {
	r.setFillRGB((1-c)*(1-k), (1-m)*(1-k), (1-y)*(1-k))
}
func (r *renderer) setStrokeCMYK(c, m, y, k float64) {
	r.setStrokeRGB((1-c)*(1-k), (1-m)*(1-k), (1-y)*(1-k))
}

func clamp01(v float64) float64 {
	if math.IsNaN(v) || v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func (r *renderer) pathPoint(x, y float64) (float64, float64) { return r.state.ctm.apply(x, y) }

func (r *renderer) ensurePath() *drawPath {
	if r.path == nil {
		r.path = &drawPath{}
	}
	return r.path
}
func (r *renderer) moveTo(x, y float64) {
	dx, dy := r.pathPoint(x, y)
	r.ensurePath().move(dx, dy)
}
func (r *renderer) lineTo(x, y float64) {
	dx, dy := r.pathPoint(x, y)
	r.ensurePath().line(dx, dy)
}
func (r *renderer) curveTo(x1, y1, x2, y2, x3, y3 float64) {
	cx1, cy1 := r.pathPoint(x1, y1)
	cx2, cy2 := r.pathPoint(x2, y2)
	cx3, cy3 := r.pathPoint(x3, y3)
	p := r.ensurePath()
	var last drawPoint
	if len(p.current) == 0 {
		last = drawPoint{cx1, cy1}
		p.current = []drawPoint{last}
	} else {
		last = p.current[len(p.current)-1]
	}
	const steps = 16
	for i := 1; i <= steps; i++ {
		t := float64(i) / steps
		mt := 1 - t
		x := mt*mt*mt*last.x + 3*mt*mt*t*cx1 + 3*mt*t*t*cx2 + t*t*t*cx3
		y := mt*mt*mt*last.y + 3*mt*mt*t*cy1 + 3*mt*t*t*cy2 + t*t*t*cy3
		p.current = append(p.current, drawPoint{x, y})
	}
}
func (r *renderer) closePath() { r.ensurePath().close() }

func (p *drawPath) quadTo(cx, cy, x, y float64) {
	if len(p.current) == 0 {
		p.current = []drawPoint{{cx, cy}}
	}
	last := p.current[len(p.current)-1]
	const steps = 10
	for i := 1; i <= steps; i++ {
		t := float64(i) / steps
		mt := 1 - t
		p.current = append(p.current, drawPoint{
			x: mt*mt*last.x + 2*mt*t*cx + t*t*x,
			y: mt*mt*last.y + 2*mt*t*cy + t*t*y,
		})
	}
}

func (p *drawPath) cubeTo(x1, y1, x2, y2, x3, y3 float64) {
	if len(p.current) == 0 {
		p.current = []drawPoint{{x1, y1}}
	}
	last := p.current[len(p.current)-1]
	const steps = 14
	for i := 1; i <= steps; i++ {
		t := float64(i) / steps
		mt := 1 - t
		p.current = append(p.current, drawPoint{
			x: mt*mt*mt*last.x + 3*mt*mt*t*x1 + 3*mt*t*t*x2 + t*t*t*x3,
			y: mt*mt*mt*last.y + 3*mt*mt*t*y1 + 3*mt*t*t*y2 + t*t*t*y3,
		})
	}
}
func (r *renderer) rect(x, y, w, h float64) {
	r.moveTo(x, y)
	r.lineTo(x+w, y)
	r.lineTo(x+w, y+h)
	r.lineTo(x, y+h)
	r.closePath()
}

func (r *renderer) fillPath(stroke, evenOdd bool) {
	p := r.path
	if p == nil {
		return
	}
	r.path = nil
	r.paintPath(p, !stroke, stroke, evenOdd, false)
}

// paintPath fills and/or strokes one path through the current clip mask. The
// B/b operators need both passes from a single path, so path consumption is
// separated from painting.
func (r *renderer) paintPath(p *drawPath, fill, stroke, evenOdd, closeSubpaths bool) {
	if p == nil {
		return
	}
	if closeSubpaths {
		p.close()
	}
	p.flush()
	if len(p.subpaths) == 0 {
		return
	}
	if r.pending {
		// W can be followed directly by a painting operator. Apply the clip
		// from a copy so the same path can still be filled/stroked.
		r.path = p.clone()
		r.applyClip()
		r.evenOdd = false
	}
	bounds := r.beginPaint(p.bounds().Inset(-2))
	if bounds.Empty() {
		r.endPaint(bounds)
		return
	}
	if fill {
		r.fillSubpaths(p, r.state.fill, evenOdd, bounds)
	}
	if stroke {
		r.strokeSubpaths(p, r.state.stroke, bounds, r.state.lineWidth*r.state.ctm.scale())
	}
	r.endPaint(bounds)
}

// dst returns the surface for the current paint operation. When a non-trivial
// clip mask is active, primitives are composed on a transparent layer first
// and then masked into the page.
func (r *renderer) dst() *image.RGBA {
	if r.clipMask == nil {
		return r.img
	}
	if r.layer == nil {
		r.layer = image.NewRGBA(r.img.Bounds())
	}
	return r.layer
}

func (r *renderer) beginPaint(bounds image.Rectangle) image.Rectangle {
	bounds = bounds.Intersect(r.clip).Intersect(r.img.Bounds())
	if r.clipMask != nil && !bounds.Empty() {
		if r.layer == nil {
			r.layer = image.NewRGBA(r.img.Bounds())
		}
		draw.Draw(r.layer, bounds, image.Transparent, image.Point{}, draw.Src)
	}
	return bounds
}

func (r *renderer) endPaint(bounds image.Rectangle) {
	if r.clipMask != nil && !bounds.Empty() {
		draw.DrawMask(r.img, bounds, r.layer, bounds.Min, r.clipMask, bounds.Min, draw.Over)
	}
}

func (r *renderer) fillSubpaths(p *drawPath, ink color.NRGBA, evenOdd bool, clip image.Rectangle) {
	if ink.A == 0 || clip.Empty() {
		return
	}
	if evenOdd {
		mask := rasterizeEvenOdd(p, r.img.Bounds())
		if mask != nil {
			draw.DrawMask(r.dst(), clip, image.NewUniform(ink), image.Point{}, mask, clip.Min, draw.Over)
		}
		return
	}
	z := vector.NewRasterizer(clip.Dx(), clip.Dy())
	ox, oy := float64(clip.Min.X), float64(clip.Min.Y)
	for _, sub := range p.subpaths {
		if len(sub) < 2 {
			continue
		}
		z.MoveTo(float32(sub[0].x-ox), float32(sub[0].y-oy))
		for _, pt := range sub[1:] {
			z.LineTo(float32(pt.x-ox), float32(pt.y-oy))
		}
		z.ClosePath()
	}
	z.Draw(r.dst(), clip, image.NewUniform(ink), image.Point{})
}

func (r *renderer) strokeSubpaths(p *drawPath, ink color.NRGBA, clip image.Rectangle, width float64) {
	if ink.A == 0 {
		return
	}
	width = math.Max(.2, width)
	half := width / 2
	z := vector.NewRasterizer(clip.Dx(), clip.Dy())
	ox, oy := float64(clip.Min.X), float64(clip.Min.Y)
	for _, sub := range p.subpaths {
		for i := 1; i < len(sub); i++ {
			ax, ay := sub[i-1].x-ox, sub[i-1].y-oy
			bx, by := sub[i].x-ox, sub[i].y-oy
			dx, dy := bx-ax, by-ay
			length := math.Hypot(dx, dy)
			if length < 1e-6 {
				continue
			}
			nx, ny := -dy/length*half, dx/length*half
			z.MoveTo(float32(ax+nx), float32(ay+ny))
			z.LineTo(float32(bx+nx), float32(by+ny))
			z.LineTo(float32(bx-nx), float32(by-ny))
			z.LineTo(float32(ax-nx), float32(ay-ny))
			z.ClosePath()
			if r.state.lineCap == 1 {
				z.MoveTo(float32(ax-half), float32(ay-half))
				z.LineTo(float32(ax+half), float32(ay-half))
				z.LineTo(float32(ax+half), float32(ay+half))
				z.LineTo(float32(ax-half), float32(ay+half))
				z.ClosePath()
			}
		}
	}
	z.Draw(r.dst(), clip, image.NewUniform(ink), image.Point{})
}

func (r *renderer) applyClip() {
	if r.path == nil {
		return
	}
	r.path.flush()
	box := r.path.bounds().Inset(-1)
	if box.Empty() {
		r.clip = image.Rectangle{}
		r.path = nil
		r.pending = false
		return
	}
	var mask *image.Alpha
	if r.evenOdd {
		mask = rasterizeEvenOdd(r.path, r.img.Bounds())
	} else {
		mask = rasterizeNonzero(r.path, r.img.Bounds())
	}
	if mask == nil {
		r.path = nil
		r.pending = false
		return
	}
	if r.clipMask == nil {
		r.clipMask = mask
	} else {
		for y := box.Min.Y; y < box.Max.Y; y++ {
			if y < 0 || y >= r.img.Bounds().Dy() {
				continue
			}
			for x := box.Min.X; x < box.Max.X; x++ {
				if x < 0 || x >= r.img.Bounds().Dx() {
					continue
				}
				off := y*r.img.Bounds().Dx() + x
				r.clipMask.Pix[off] = uint8(int(r.clipMask.Pix[off]) * int(mask.Pix[off]) / 255)
			}
		}
	}
	r.clip = r.clip.Intersect(box).Intersect(r.img.Bounds())
	r.path = nil
	r.pending = false
}

func rasterizeNonzero(p *drawPath, bounds image.Rectangle) *image.Alpha {
	mask := image.NewAlpha(bounds)
	z := vector.NewRasterizer(bounds.Dx(), bounds.Dy())
	for _, sub := range p.subpaths {
		if len(sub) < 2 {
			continue
		}
		z.MoveTo(float32(sub[0].x), float32(sub[0].y))
		for _, pt := range sub[1:] {
			z.LineTo(float32(pt.x), float32(pt.y))
		}
		z.ClosePath()
	}
	z.Draw(mask, bounds, image.NewUniform(color.Alpha{A: 255}), image.Point{})
	return mask
}

// rasterizeEvenOdd fills the path with the even-odd rule using a scanline
// sampler. vector.Rasterizer only implements non-zero winding, so this path is
// kept separate; it is also used for even-odd clip paths.
func rasterizeEvenOdd(p *drawPath, bounds image.Rectangle) *image.Alpha {
	mask := image.NewAlpha(bounds)
	if len(p.subpaths) == 0 {
		return mask
	}
	w := bounds.Dx()
	cover := make([]float32, w)
	const subSamples = 4
	for py := 0; py < bounds.Dy(); py++ {
		for i := range cover {
			cover[i] = 0
		}
		for sy := 0; sy < subSamples; sy++ {
			y := float64(py) + (float64(sy)+0.5)/subSamples
			var xs []float64
			for _, sub := range p.subpaths {
				if len(sub) < 2 {
					continue
				}
				for i := 0; i < len(sub); i++ {
					a := sub[i]
					b := sub[(i+1)%len(sub)]
					if a.y == b.y {
						continue
					}
					if (a.y <= y && b.y > y) || (b.y <= y && a.y > y) {
						t := (y - a.y) / (b.y - a.y)
						xs = append(xs, a.x+t*(b.x-a.x))
					}
				}
			}
			if len(xs) < 2 {
				continue
			}
			sort.Float64s(xs)
			for i := 0; i+1 < len(xs); i += 2 {
				x0, x1 := xs[i], xs[i+1]
				if x1 <= 0 || x0 >= float64(w) {
					continue
				}
				if x0 < 0 {
					x0 = 0
				}
				if x1 > float64(w) {
					x1 = float64(w)
				}
				first, last := int(math.Floor(x0)), int(math.Floor(x1))
				for x := first; x <= last && x < w; x++ {
					if x < 0 {
						continue
					}
					lo := math.Max(x0, float64(x))
					hi := math.Min(x1, float64(x+1))
					if hi > lo {
						cover[x] += float32(hi-lo) / subSamples
					}
				}
			}
		}
		for x, c := range cover {
			if c <= 0 {
				continue
			}
			if c > 1 {
				c = 1
			}
			mask.Pix[py*w+x] = uint8(math.Round(float64(c) * 255))
		}
	}
	return mask
}

func (r *renderer) endPath() {
	if r.pending {
		r.applyClip()
	}
	r.path = nil
	r.pending = false
	r.evenOdd = false
}

func (r *renderer) drawText(data []byte) {
	if r.state.font == nil || len(data) == 0 {
		return
	}
	codes := decodeCodes(data, r.state.font.twoByte)
	for _, code := range codes {
		if r.state.renderMode == 3 || r.state.renderMode == 7 {
			r.advanceText(r.state.font.widthFor(code), code == 32)
			continue
		}
		// Trm = [Tfs*Th 0 0 Tfs 0 Trise] * Tm * CTM. Glyph outlines are in
		// font em units (the sfnt rasteriser is asked for a 1000-unit em), so
		// this matrix also incorporates the 1/1000 glyph-space scale.
		trm := r.state.ctm.mul(r.text.matrix).mul(matrix{
			r.state.fontSize * r.state.hScale, 0, 0, r.state.fontSize, 0, r.state.rise,
		})
		f := r.state.font
		if prog, gid, ok := f.glyphForCode(code); ok {
			r.drawGlyphOutline(prog, gid, trm)
		} else if text := f.textFor(code); text != "" {
			for _, runeValue := range text {
				if prog, gid, ok := f.fallbackGlyphForRune(runeValue); ok {
					r.drawGlyphOutline(prog, gid, trm)
				}
			}
		}
		r.advanceText(f.widthFor(code), code == 32)
	}
}

// drawGlyphOutline rasterises a glyph through an arbitrary text matrix, so
// rotated, skewed and horizontally scaled glyph runs stay attached to their
// baseline instead of being painted upright.
func (r *renderer) drawGlyphOutline(prog *sfnt.Font, gid sfnt.GlyphIndex, trm matrix) {
	if prog == nil || gid == 0 {
		return
	}
	var buf sfnt.Buffer
	segments, err := prog.LoadGlyph(&buf, gid, fixed.Int26_6(1000<<6), nil)
	if err != nil || len(segments) == 0 {
		return
	}
	p := &drawPath{}
	tr := func(pt fixed.Point26_6) (float64, float64) {
		// sfnt reports glyph-space Y growing down; PDF text space grows up.
		return trm.apply(float64(pt.X)/(64*1000), -float64(pt.Y)/(64*1000))
	}
	for _, seg := range segments {
		switch seg.Op {
		case sfnt.SegmentOpMoveTo:
			x, y := tr(seg.Args[0])
			p.move(x, y)
		case sfnt.SegmentOpLineTo:
			x, y := tr(seg.Args[0])
			p.line(x, y)
		case sfnt.SegmentOpQuadTo:
			cx, cy := tr(seg.Args[0])
			x, y := tr(seg.Args[1])
			p.quadTo(cx, cy, x, y)
		case sfnt.SegmentOpCubeTo:
			x1, y1 := tr(seg.Args[0])
			x2, y2 := tr(seg.Args[1])
			x3, y3 := tr(seg.Args[2])
			p.cubeTo(x1, y1, x2, y2, x3, y3)
		}
	}
	p.flush()
	if len(p.subpaths) == 0 {
		return
	}
	bounds := r.beginPaint(p.bounds().Inset(-2))
	if bounds.Empty() {
		r.endPaint(bounds)
		return
	}
	mode := r.state.renderMode
	if mode == 0 || mode == 2 || mode == 4 || mode == 6 {
		r.fillSubpaths(p, r.state.fill, false, bounds)
	}
	if mode == 1 || mode == 2 || mode == 5 || mode == 6 {
		// The glyph matrix includes Tfs; the line width lives in unscaled text
		// space, so remove the font-size factor before use.
		size := math.Max(.01, math.Abs(r.state.fontSize))
		r.strokeSubpaths(p, r.state.stroke, bounds, r.state.lineWidth*trm.scale()/size)
	}
	r.endPaint(bounds)
}

func decodeCodes(data []byte, twoByte bool) []int {
	if twoByte {
		codes := make([]int, 0, len(data)/2)
		for i := 0; i+1 < len(data); i += 2 {
			codes = append(codes, int(data[i])<<8|int(data[i+1]))
		}
		return codes
	}
	codes := make([]int, len(data))
	for i, b := range data {
		codes[i] = int(b)
	}
	return codes
}

func (r *renderer) advanceText(width float64, space bool) {
	advance := width / 1000 * r.state.fontSize * r.state.hScale
	advance += r.state.charSpacing * r.state.hScale
	if space {
		advance += r.state.wordSpacing * r.state.hScale
	}
	r.moveAlongText(advance)
}

// moveAlongText moves the text position along the baseline, in text space units.
func (r *renderer) moveAlongText(x float64) {
	r.text.matrix.e += x * r.text.matrix.a
	r.text.matrix.f += x * r.text.matrix.b
}

func (r *renderer) showArray(items []*Object) {
	for _, item := range items {
		if item == nil {
			continue
		}
		switch item.kind {
		case objString:
			r.drawText(item.data)
		case objNumber:
			r.moveAlongText(-item.num / 1000 * r.state.fontSize * r.state.hScale)
		}
	}
}

func (r *renderer) showString(data []byte) { r.drawText(data) }

func (r *renderer) nextLine() {
	r.text.line = r.text.line.mul(matrix{1, 0, 0, 1, 0, -r.state.leading})
	r.text.matrix = r.text.line
}

func (r *renderer) moveText(x, y float64) {
	r.text.line = r.text.line.mul(matrix{1, 0, 0, 1, x, y})
	r.text.matrix = r.text.line
}
