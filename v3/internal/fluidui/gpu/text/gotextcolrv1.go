package text

import (
	"image"
	"math"
	"sort"

	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/font"
	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/font/opentype"
	"github.com/wailsapp/wails/v3/internal/fluidui/typesetting/font/opentype/tables"
	"golang.org/x/image/math/fixed"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
)

// Color glyphs of COLR version 1, such as the emoji of Android 13 and later: a tree of
// outlines, gradients, transforms and compositions.
// https://learn.microsoft.com/en-us/typography/opentype/spec/colr
//
// The tree is first copied out of the font (colrV1), under its lock, and drawn later.

// affine maps x, y to xx*x + xy*y + dx, yx*x + yy*y + dy.
type affine struct{ xx, yx, xy, yy, dx, dy float64 }

func (a affine) apply(x, y float64) (float64, float64) {
	return a.xx*x + a.xy*y + a.dx, a.yx*x + a.yy*y + a.dy
}

// then is b first, a after it.
func (a affine) then(b affine) affine {
	dx, dy := a.apply(b.dx, b.dy)
	return affine{a.xx*b.xx + a.xy*b.yx, a.yx*b.xx + a.yy*b.yx, a.xx*b.xy + a.xy*b.yy, a.yx*b.xy + a.yy*b.yy, dx, dy}
}

func (a affine) inverse() (affine, bool) {
	det := a.xx*a.yy - a.xy*a.yx
	if math.Abs(det) < 1e-12 {
		return affine{}, false
	}
	i := affine{xx: a.yy / det, yx: -a.yx / det, xy: -a.xy / det, yy: a.xx / det}
	i.dx, i.dy = -(i.xx*a.dx + i.xy*a.dy), -(i.yx*a.dx + i.yy*a.dy)
	return i, true
}

func around(a affine, x, y int16) affine {
	cx, cy := float64(x), float64(y)
	return affine{1, 0, 0, 1, cx, cy}.then(a).then(affine{1, 0, 0, 1, -cx, -cy})
}

func turned(angle tables.Fixed214) affine {
	sin, cos := math.Sincos(f214(angle) * math.Pi)
	return affine{cos, sin, -sin, cos, 0, 0}
}

func skewed(x, y tables.Fixed214) affine {
	return affine{1, math.Tan(f214(y) * math.Pi), math.Tan(-f214(x) * math.Pi), 1, 0, 0}
}

func f214(v tables.Fixed214) float64 { return float64(v) / (1 << 14) }

// ink is a premultiplied color, each part from 0 to 1.
type ink [4]float32

const colrV1InkBytes = 4 * 4

func (a ink) over(b ink) ink {
	rest := 1 - a[3]
	for i := range a {
		a[i] += b[i] * rest
	}
	return a
}

type colrV1Kind int

const (
	colrV1Layers    colrV1Kind = iota // parts, one over the other
	colrV1Glyph                       // parts[0] inside the outline
	colrV1Transform                   // parts[0] moved
	colrV1Composite                   // parts[0], the source, with parts[1], the backdrop
	colrV1Fill                        // shade everywhere
)

type colrV1 struct {
	kind    colrV1Kind
	parts   []*colrV1
	outline []opentype.Segment // in font units
	move    affine
	mode    tables.CompositeMode
	shade   func(x, y float64) ink
}

// These keep a broken font from recursing forever, growing without end, or taking all memory.
const (
	colrV1Depth  = 32
	colrV1Nodes  = 1 << 16 // with the color stops; the largest of Segoe UI Emoji has over 4000
	colrV1Memory = 512     // bytes per square em; the largest of Noto Color Emoji takes 97
)

// colrV1Tree copies the paint of a color glyph. It returns nil if that is of version 0, is
// broken, has no bounds, or takes too much memory. The caller must hold g.shapeMu.
func (g *GoTextFaceSource) colrV1Tree(gid font.GID, paint tables.PaintTable) *colrV1 {
	if _, v0 := paint.(tables.PaintColrLayersResolved); v0 || g.f.COLR == nil {
		return nil
	}
	tree := colrV1Builder{g: g, left: colrV1Nodes, outlines: map[uint16][]opentype.Segment{}}
	n := tree.clipped(gid, tree.node(paint, colrV1Depth))
	if n == nil {
		return nil
	}
	b := g.colrV1Image(gid, n)
	em := float64(g.f.Upem())
	pixels := (b.x1 - b.x0) / em * (b.y1 - b.y0) / em // per square em
	if !n.box().drawable() || pixels*float64(colrV1InkBytes+n.memory()) > colrV1Memory {
		return nil
	}
	return n
}

// colrV1Builder copies one tree. left is how many more nodes and color stops it may have.
type colrV1Builder struct {
	g        *GoTextFaceSource
	left     int
	outlines map[uint16][]opentype.Segment // each is copied once, however often it is used
}

// spend reports whether the tree may still grow by n.
func (b *colrV1Builder) spend(n int) bool {
	b.left -= n
	return b.left >= 0
}

// clipped is n inside the clip box of the glyph, if it has one.
func (b *colrV1Builder) clipped(gid font.GID, n *colrV1) *colrV1 {
	e, ok := colrClipBoxExtents(b.g.f.COLR.ClipList, gid)
	if n == nil || !ok {
		return n
	}
	left, right, top, bottom := e.XBearing, e.XBearing+e.Width, e.YBearing, e.YBearing+e.Height
	outline := make([]opentype.Segment, 4)
	for i, p := range [4]opentype.SegmentPoint{{X: left, Y: bottom}, {X: right, Y: bottom}, {X: right, Y: top}, {X: left, Y: top}} {
		outline[i].Op, outline[i].Args[0] = opentype.SegmentOpLineTo, p
	}
	outline[0].Op = opentype.SegmentOpMoveTo
	return &colrV1{kind: colrV1Glyph, outline: outline, parts: []*colrV1{n}}
}

func (b *colrV1Builder) node(paint tables.PaintTable, depth int) *colrV1 {
	if depth == 0 || !b.spend(1) {
		return nil
	}
	sub := func(n *colrV1, paints ...tables.PaintTable) *colrV1 {
		for _, p := range paints {
			part := b.node(p, depth-1)
			if part == nil {
				return nil
			}
			n.parts = append(n.parts, part)
		}
		return n
	}
	moved := func(m affine, p tables.PaintTable) *colrV1 {
		return sub(&colrV1{kind: colrV1Transform, move: m}, p)
	}
	fill := func(shade func(x, y float64) ink) *colrV1 { return &colrV1{kind: colrV1Fill, shade: shade} }
	solid := func(index uint16, alpha float64) *colrV1 {
		c, ok := b.g.colrV1Ink(index, alpha)
		if !ok {
			return nil
		}
		return fill(func(_, _ float64) ink { return c })
	}
	gradient := func(l tables.ColorLine, shade func(colorLine) func(x, y float64) ink) *colrV1 {
		line, ok := b.line(l)
		if !ok {
			return nil
		}
		return fill(shade(line))
	}

	switch p := colrV1Static(paint).(type) {
	case tables.PaintColrLayers:
		layers, err := b.g.f.COLR.LayerList.Resolve(p)
		if err != nil {
			return nil
		}
		return sub(&colrV1{kind: colrV1Layers}, layers...)
	case tables.PaintColrLayersResolved: // a version 0 glyph used by a version 1 one
		n := &colrV1{kind: colrV1Layers}
		for _, l := range p {
			if !b.spend(2) {
				return nil
			}
			c := solid(l.PaletteIndex, 1)
			if c == nil {
				return nil
			}
			n.parts = append(n.parts, &colrV1{kind: colrV1Glyph, outline: b.outline(uint16(l.GlyphID)), parts: []*colrV1{c}})
		}
		return n
	case tables.PaintColrGlyph:
		c, ok := b.g.f.GlyphDataColor(font.GID(p.GlyphID))
		if !ok {
			return nil
		}
		return b.clipped(font.GID(p.GlyphID), b.node(c.Paint, depth-1))
	case tables.PaintGlyph:
		return sub(&colrV1{kind: colrV1Glyph, outline: b.outline(p.GlyphID)}, p.Paint)
	case tables.PaintComposite:
		return sub(&colrV1{kind: colrV1Composite, mode: p.CompositeMode}, p.SourcePaint, p.BackdropPaint)

	case tables.PaintSolid:
		return solid(p.PaletteIndex, f214(p.Alpha))
	case tables.PaintLinearGradient:
		return gradient(p.ColorLine, func(l colorLine) func(x, y float64) ink { return linearShade(p, l) })
	case tables.PaintRadialGradient:
		return gradient(p.ColorLine, func(l colorLine) func(x, y float64) ink { return radialShade(p, l) })
	case tables.PaintSweepGradient:
		return gradient(p.ColorLine, func(l colorLine) func(x, y float64) ink { return sweepShade(p, l) })

	case tables.PaintTransform:
		t := p.Transform
		return moved(affine{float64(t.Xx), float64(t.Yx), float64(t.Xy), float64(t.Yy), float64(t.Dx), float64(t.Dy)}, p.Paint)
	case tables.PaintTranslate:
		return moved(affine{1, 0, 0, 1, float64(p.Dx), float64(p.Dy)}, p.Paint)
	case tables.PaintScale:
		return moved(affine{xx: f214(p.ScaleX), yy: f214(p.ScaleY)}, p.Paint)
	case tables.PaintScaleAroundCenter:
		return moved(around(affine{xx: f214(p.ScaleX), yy: f214(p.ScaleY)}, p.CenterX, p.CenterY), p.Paint)
	case tables.PaintScaleUniform:
		return moved(affine{xx: f214(p.Scale), yy: f214(p.Scale)}, p.Paint)
	case tables.PaintScaleUniformAroundCenter:
		return moved(around(affine{xx: f214(p.Scale), yy: f214(p.Scale)}, p.CenterX, p.CenterY), p.Paint)
	case tables.PaintRotate:
		return moved(turned(p.Angle), p.Paint)
	case tables.PaintRotateAroundCenter:
		return moved(around(turned(p.Angle), p.CenterX, p.CenterY), p.Paint)
	case tables.PaintSkew:
		return moved(skewed(p.XSkewAngle, p.YSkewAngle), p.Paint)
	case tables.PaintSkewAroundCenter:
		return moved(around(skewed(p.XSkewAngle, p.YSkewAngle), p.CenterX, p.CenterY), p.Paint)
	}
	return nil
}

// colrV1Static turns a form for variable fonts into the plain one, with its default values:
// the variation deltas are not applied, as for clip boxes.
func colrV1Static(paint tables.PaintTable) tables.PaintTable {
	switch p := paint.(type) {
	case tables.PaintVarSolid:
		return tables.PaintSolid{PaletteIndex: p.PaletteIndex, Alpha: p.Alpha}
	case tables.PaintVarLinearGradient:
		return tables.PaintLinearGradient{ColorLine: colrV1StaticLine(p.ColorLine), X0: p.X0, Y0: p.Y0, X1: p.X1, Y1: p.Y1, X2: p.X2, Y2: p.Y2}
	case tables.PaintVarRadialGradient:
		return tables.PaintRadialGradient{ColorLine: colrV1StaticLine(p.ColorLine), X0: p.X0, Y0: p.Y0, Radius0: p.Radius0, X1: p.X1, Y1: p.Y1, Radius1: p.Radius1}
	case tables.PaintVarSweepGradient:
		return tables.PaintSweepGradient{ColorLine: colrV1StaticLine(p.ColorLine), CenterX: p.CenterX, CenterY: p.CenterY, StartAngle: p.StartAngle, EndAngle: p.EndAngle}
	case tables.PaintVarTransform:
		t := p.Transform
		return tables.PaintTransform{Paint: p.Paint, Transform: tables.Affine2x3{Xx: t.Xx, Yx: t.Yx, Xy: t.Xy, Yy: t.Yy, Dx: t.Dx, Dy: t.Dy}}
	case tables.PaintVarScale:
		return tables.PaintScale{Paint: p.Paint, ScaleX: p.ScaleX, ScaleY: p.ScaleY}
	case tables.PaintVarScaleAroundCenter:
		return tables.PaintScaleAroundCenter{Paint: p.Paint, ScaleX: p.ScaleX, ScaleY: p.ScaleY, CenterX: p.CenterX, CenterY: p.CenterY}
	case tables.PaintVarScaleUniform:
		return tables.PaintScaleUniform{Paint: p.Paint, Scale: p.Scale}
	case tables.PaintVarScaleUniformAroundCenter:
		return tables.PaintScaleUniformAroundCenter{Paint: p.Paint, Scale: p.Scale, CenterX: p.CenterX, CenterY: p.CenterY}
	case tables.PaintVarRotate:
		return tables.PaintRotate{Paint: p.Paint, Angle: p.Angle}
	case tables.PaintVarRotateAroundCenter:
		return tables.PaintRotateAroundCenter{Paint: p.Paint, Angle: p.Angle, CenterX: p.CenterX, CenterY: p.CenterY}
	case tables.PaintVarSkew:
		return tables.PaintSkew{Paint: p.Paint, XSkewAngle: p.XSkewAngle, YSkewAngle: p.YSkewAngle}
	case tables.PaintVarSkewAroundCenter:
		return tables.PaintSkewAroundCenter{Paint: p.Paint, XSkewAngle: p.XSkewAngle, YSkewAngle: p.YSkewAngle, CenterX: p.CenterX, CenterY: p.CenterY}
	case tables.PaintVarTranslate:
		return tables.PaintTranslate{Paint: p.Paint, Dx: p.Dx, Dy: p.Dy}
	}
	return paint
}

func colrV1StaticLine(l tables.VarColorLine) tables.ColorLine {
	out := tables.ColorLine{Extend: l.Extend}
	for _, s := range l.ColorStops {
		out.ColorStops = append(out.ColorStops, tables.ColorStop{StopOffset: s.StopOffset, PaletteIndex: s.PaletteIndex, Alpha: s.Alpha})
	}
	return out
}

func (b *colrV1Builder) outline(gid uint16) []opentype.Segment {
	segs, ok := b.outlines[gid]
	if !ok {
		o, _ := b.g.f.GlyphDataOutline(opentype.GID(gid))
		segs = append(segs, o.Segments...)
		b.outlines[gid] = segs
	}
	return segs
}

// box is a rectangle in font units. What fills everything has an infinite one.
type box struct{ x0, y0, x1, y1 float64 }

var everywhere = box{math.Inf(-1), math.Inf(-1), math.Inf(1), math.Inf(1)}

func (b box) empty() bool { return !(b.x0 < b.x1 && b.y0 < b.y1) }

// drawable reports whether an image can hold it: coordinates in a font have 16 bits.
func (b box) drawable() bool {
	return !b.empty() && min(b.x0, b.y0) >= math.MinInt16 && max(b.x1, b.y1) <= math.MaxInt16
}

func (b box) and(c box) box {
	return box{max(b.x0, c.x0), max(b.y0, c.y0), min(b.x1, c.x1), min(b.y1, c.y1)}
}

func (b box) or(c box) box {
	if b.empty() {
		return c
	} else if c.empty() {
		return b
	}
	return box{min(b.x0, c.x0), min(b.y0, c.y0), max(b.x1, c.x1), max(b.y1, c.y1)}
}

// box holds all that n draws. It can be larger, as curves are within their control points.
func (n *colrV1) box() box {
	around := func(points func(add func(x, y float64))) box {
		b := box{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}
		points(func(x, y float64) { b = box{min(b.x0, x), min(b.y0, y), max(b.x1, x), max(b.y1, y)} })
		return b
	}
	switch n.kind {
	case colrV1Layers:
		var all box
		for _, p := range n.parts {
			all = all.or(p.box())
		}
		return all
	case colrV1Glyph:
		return n.parts[0].box().and(around(func(add func(x, y float64)) {
			for _, s := range n.outline {
				for _, a := range s.ArgsSlice() {
					add(float64(a.X), float64(a.Y))
				}
			}
		}))
	case colrV1Transform:
		b := n.parts[0].box()
		if b.empty() || b == everywhere {
			return b
		}
		return around(func(add func(x, y float64)) {
			for _, c := range [4][2]float64{{b.x0, b.y0}, {b.x1, b.y0}, {b.x0, b.y1}, {b.x1, b.y1}} {
				add(n.move.apply(c[0], c[1]))
			}
		})
	case colrV1Composite:
		src, dst := n.parts[0].box(), n.parts[1].box()
		switch n.mode {
		case tables.CompositeClear:
			return box{}
		case tables.CompositeSrc, tables.CompositeSrcOut, tables.CompositeDestAtop:
			return src
		case tables.CompositeDest, tables.CompositeDestOut, tables.CompositeSrcAtop:
			return dst
		case tables.CompositeSrcIn, tables.CompositeDestIn:
			return src.and(dst)
		}
		return src.or(dst)
	}
	return everywhere
}

// memory is how many bytes per pixel draw needs at once for n, besides the picture it draws to.
func (n *colrV1) memory() int {
	most := 0
	for _, p := range n.parts {
		most = max(most, p.memory())
	}
	switch n.kind {
	case colrV1Glyph:
		return most + 1 // the mask
	case colrV1Composite:
		return most + 2*colrV1InkBytes // the source and the backdrop
	}
	return most
}

// colrV1Image is what the image of a glyph covers: its clip box, or else what n draws.
func (g *GoTextFaceSource) colrV1Image(gid font.GID, n *colrV1) box {
	if e, ok := colrClipBoxExtents(g.f.COLR.ClipList, gid); ok {
		return box{float64(e.XBearing), float64(e.YBearing + e.Height), float64(e.XBearing + e.Width), float64(e.YBearing)}
	}
	return n.box()
}

// colrV1Extents are the bounds of a glyph of version 1, if it can be drawn.
//
// The caller must hold g.shapeMu.
func (g *GoTextFaceSource) colrV1Extents(gid font.GID, paint tables.PaintTable) (font.GlyphExtents, bool) {
	n := g.colrV1Tree(gid, paint)
	if n == nil {
		return font.GlyphExtents{}, false
	}
	b := g.colrV1Image(gid, n)
	return font.GlyphExtents{XBearing: float32(b.x0), YBearing: float32(b.y1), Width: float32(b.x1 - b.x0), Height: float32(b.y0 - b.y1)}, true
}

// colrV1Ink is a color of the default palette. 0xFFFF is the color of the text, for which
// white stands, as in version 0. It reports false for one that the palette does not have.
func (g *GoTextFaceSource) colrV1Ink(index uint16, alpha float64) (ink, bool) {
	a := float32(max(0, min(1, alpha)))
	if index == 0xffff {
		return ink{a, a, a, a}, true
	}
	if len(g.f.CPAL) == 0 || int(index) >= len(g.f.CPAL[0]) {
		return ink{}, false
	}
	c := g.f.CPAL[0][index]
	a *= float32(c.Alpha) / 255
	return ink{float32(c.Red) / 255 * a, float32(c.Green) / 255 * a, float32(c.Blue) / 255 * a, a}, true
}

// colorLine gives the color at a place along a gradient.
type colorLine struct {
	extend tables.Extend
	at     []float64
	inks   []ink
}

func (b *colrV1Builder) line(l tables.ColorLine) (colorLine, bool) {
	if !b.spend(len(l.ColorStops)) {
		return colorLine{}, false
	}
	stops := append([]tables.ColorStop(nil), l.ColorStops...)
	sort.SliceStable(stops, func(i, j int) bool { return stops[i].StopOffset < stops[j].StopOffset })
	line := colorLine{extend: l.Extend}
	for _, s := range stops {
		c, ok := b.g.colrV1Ink(s.PaletteIndex, f214(s.Alpha))
		if !ok {
			return colorLine{}, false
		}
		line.at = append(line.at, f214(s.StopOffset))
		line.inks = append(line.inks, c)
	}
	return line, true
}

func (l colorLine) ink(t float64) ink {
	n := len(l.at)
	if n == 0 || math.IsNaN(t) {
		return ink{}
	}
	first, last := l.at[0], l.at[n-1]
	if span := last - first; span > 0 {
		switch l.extend {
		case tables.ExtendRepeat:
			u := (t - first) / span
			t = first + span*(u-math.Floor(u))
		case tables.ExtendReflect:
			u := math.Mod(math.Abs((t-first)/span), 2)
			t = first + span*min(u, 2-u)
		}
	}
	if t < first {
		return l.inks[0]
	}
	i := sort.Search(n, func(i int) bool { return l.at[i] > t })
	if i == n {
		return l.inks[n-1]
	}
	k, out := float32((t-l.at[i-1])/(l.at[i]-l.at[i-1])), ink{}
	for j := range out {
		out[j] = l.inks[i-1][j]*(1-k) + l.inks[i][j]*k
	}
	return out
}

func noShade(_, _ float64) ink { return ink{} }

func linearShade(p tables.PaintLinearGradient, line colorLine) func(x, y float64) ink {
	x0, y0 := float64(p.X0), float64(p.Y0)
	dx, dy := float64(p.X1)-x0, float64(p.Y1)-y0
	// The color changes only across the line from p0 to p2.
	nx, ny := -(float64(p.Y2) - y0), float64(p.X2)-x0
	n := nx*nx + ny*ny
	if n == 0 {
		return noShade
	}
	k := (dx*nx + dy*ny) / n
	dx, dy = nx*k, ny*k
	d := dx*dx + dy*dy
	if d == 0 {
		return noShade
	}
	return func(x, y float64) ink { return line.ink(((x-x0)*dx + (y-y0)*dy) / d) }
}

func radialShade(p tables.PaintRadialGradient, line colorLine) func(x, y float64) ink {
	x0, y0, r0 := float64(p.X0), float64(p.Y0), float64(p.Radius0)
	dx, dy, dr := float64(p.X1)-x0, float64(p.Y1)-y0, float64(p.Radius1)-r0
	if dx == 0 && dy == 0 && dr == 0 {
		return noShade
	}
	a := dx*dx + dy*dy - dr*dr
	return func(x, y float64) ink {
		// The circle at t has its center at p0+t*d and the radius r0+t*dr. The point gets the
		// color of the last circle through it.
		px, py := x-x0, y-y0
		b, c := px*dx+py*dy+r0*dr, px*px+py*py-r0*r0
		if math.Abs(a) < 1e-9 {
			if b == 0 {
				return ink{}
			}
			if t := c / (2 * b); r0+t*dr >= 0 {
				return line.ink(t)
			}
			return ink{}
		}
		disc := b*b - a*c
		if disc < 0 {
			return ink{}
		}
		root := math.Sqrt(disc)
		t, u := (b+root)/a, (b-root)/a
		if t < u {
			t, u = u, t
		}
		if r0+t*dr >= 0 {
			return line.ink(t)
		}
		if r0+u*dr >= 0 {
			return line.ink(u)
		}
		return ink{}
	}
}

func sweepShade(p tables.PaintSweepGradient, line colorLine) func(x, y float64) ink {
	cx, cy := float64(p.CenterX), float64(p.CenterY)
	from, to := (f214(p.StartAngle)+1)/2, (f214(p.EndAngle)+1)/2 // in turns
	if from == to && line.extend != tables.ExtendPad {
		return noShade
	}
	return func(x, y float64) ink {
		turn := math.Atan2(y-cy, x-cx) / (2 * math.Pi)
		if turn < 0 {
			turn++
		}
		if from == to { // the first color up to the angle, and the last from there
			if turn < from {
				return line.ink(math.Inf(-1))
			}
			return line.ink(math.Inf(1))
		}
		return line.ink((turn - from) / (to - from))
	}
}

// ---------- drawing ----------

type colrV1Picture struct {
	w, h int
	pix  []ink
}

func newColrV1Picture(w, h int) *colrV1Picture {
	return &colrV1Picture{w, h, make([]ink, w*h)}
}

// draw puts n over the picture. m maps font units to pixels; mask, when set, says how much
// of each pixel to draw.
func (d *colrV1Picture) draw(n *colrV1, m affine, mask []uint8) {
	switch n.kind {
	case colrV1Layers:
		for _, p := range n.parts {
			d.draw(p, m, mask)
		}
	case colrV1Transform:
		d.draw(n.parts[0], m.then(n.move), mask)
	case colrV1Glyph:
		if inside := d.cover(n.outline, m, mask); inside != nil {
			d.draw(n.parts[0], m, inside)
		}
	case colrV1Fill:
		back, ok := m.inverse()
		if !ok {
			return
		}
		for i := range d.pix {
			if mask != nil && mask[i] == 0 {
				continue
			}
			x, y := back.apply(float64(i%d.w)+0.5, float64(i/d.w)+0.5)
			d.put(i, n.shade(x, y), mask)
		}
	case colrV1Composite:
		src, dst := newColrV1Picture(d.w, d.h), newColrV1Picture(d.w, d.h)
		src.draw(n.parts[0], m, nil)
		dst.draw(n.parts[1], m, nil)
		for i := range d.pix {
			if mask == nil || mask[i] != 0 {
				d.put(i, composed(n.mode, src.pix[i], dst.pix[i]), mask)
			}
		}
	}
}

func (d *colrV1Picture) put(i int, c ink, mask []uint8) {
	if mask != nil {
		k := float32(mask[i]) / 255
		for j := range c {
			c[j] *= k
		}
	}
	d.pix[i] = c.over(d.pix[i])
}

// cover is how much of each pixel the outline covers, within mask. It is nil for none.
func (d *colrV1Picture) cover(outline []opentype.Segment, m affine, mask []uint8) []uint8 {
	if len(outline) == 0 {
		return nil
	}
	segs := make([]opentype.Segment, len(outline))
	for i, s := range outline {
		segs[i].Op = s.Op
		for j, a := range s.Args {
			x, y := m.apply(float64(a.X), float64(a.Y))
			segs[i].Args[j].X, segs[i].Args[j].Y = float32(x), float32(y)
		}
	}
	out := image.NewAlpha(image.Rect(0, 0, d.w, d.h))
	newGlyphRasterizer(d.w, d.h, segs, fixed.Point26_6{}, fixed.Rectangle26_6{}).Draw(out, out.Bounds(), image.Opaque, image.Point{})
	if mask != nil {
		for i, v := range out.Pix {
			out.Pix[i] = uint8(int(v) * int(mask[i]) / 255)
		}
	}
	return out.Pix
}

func composed(mode tables.CompositeMode, s, d ink) ink {
	var fs, fd float32 // Porter-Duff: how much of each stays
	switch mode {
	case tables.CompositeClear:
	case tables.CompositeSrc:
		fs = 1
	case tables.CompositeDest:
		fd = 1
	case tables.CompositeSrcOver:
		fs, fd = 1, 1-s[3]
	case tables.CompositeDestOver:
		fs, fd = 1-d[3], 1
	case tables.CompositeSrcIn:
		fs = d[3]
	case tables.CompositeDestIn:
		fd = s[3]
	case tables.CompositeSrcOut:
		fs = 1 - d[3]
	case tables.CompositeDestOut:
		fd = 1 - s[3]
	case tables.CompositeSrcAtop:
		fs, fd = d[3], 1-s[3]
	case tables.CompositeDestAtop:
		fs, fd = 1-d[3], s[3]
	case tables.CompositeXor:
		fs, fd = 1-d[3], 1-s[3]
	case tables.CompositePlus:
		fs, fd = 1, 1
	default:
		out := ink{3: s[3] + d[3] - s[3]*d[3]}
		var a, b, mixed [3]float32 // not premultiplied
		for i := range 3 {
			if s[3] > 0 {
				a[i] = s[i] / s[3]
			}
			if d[3] > 0 {
				b[i] = d[i] / d[3]
			}
			mixed[i] = blended(mode, a[i], b[i])
		}
		switch mode {
		case tables.CompositeHslHue:
			mixed = withLuminosity(withSaturation(a, saturation(b)), luminosity(b))
		case tables.CompositeHslSaturation:
			mixed = withLuminosity(withSaturation(b, saturation(a)), luminosity(b))
		case tables.CompositeHslColor:
			mixed = withLuminosity(a, luminosity(b))
		case tables.CompositeHslLuminosity:
			mixed = withLuminosity(b, luminosity(a))
		}
		for i := range 3 {
			out[i] = s[i]*(1-d[3]) + d[i]*(1-s[3]) + s[3]*d[3]*mixed[i]
		}
		return out
	}
	var out ink
	for i := range out {
		out[i] = min(1, s[i]*fs+d[i]*fd)
	}
	return out
}

// blended mixes one part of the source s with that of the backdrop d.
// https://www.w3.org/TR/compositing-1/#blendingseparable
func blended(mode tables.CompositeMode, s, d float32) float32 {
	switch mode {
	case tables.CompositeScreen:
		return s + d - s*d
	case tables.CompositeOverlay:
		return blended(tables.CompositeHardLight, d, s)
	case tables.CompositeDarken:
		return min(s, d)
	case tables.CompositeLighten:
		return max(s, d)
	case tables.CompositeColorDodge:
		if d == 0 {
			return 0
		} else if s >= 1 {
			return 1
		}
		return min(1, d/(1-s))
	case tables.CompositeColorBurn:
		if d >= 1 {
			return 1
		} else if s <= 0 {
			return 0
		}
		return 1 - min(1, (1-d)/s)
	case tables.CompositeHardLight:
		if s <= 0.5 {
			return 2 * s * d
		}
		return blended(tables.CompositeScreen, 2*s-1, d)
	case tables.CompositeSoftLight:
		if s <= 0.5 {
			return d - (1-2*s)*d*(1-d)
		}
		k := float32(math.Sqrt(float64(d)))
		if d <= 0.25 {
			k = ((16*d-12)*d + 4) * d
		}
		return d + (2*s-1)*(k-d)
	case tables.CompositeDifference:
		return max(s-d, d-s)
	case tables.CompositeExclusion:
		return s + d - 2*s*d
	}
	return s * d // multiply
}

// These are Lum, Sat, SetLum and SetSat of
// https://www.w3.org/TR/compositing-1/#blendingnonseparable

func luminosity(c [3]float32) float32 { return 0.3*c[0] + 0.59*c[1] + 0.11*c[2] }

func saturation(c [3]float32) float32 { return max(c[0], c[1], c[2]) - min(c[0], c[1], c[2]) }

func withLuminosity(c [3]float32, l float32) [3]float32 {
	d := l - luminosity(c)
	for i := range c {
		c[i] += d
	}
	low, high := min(c[0], c[1], c[2]), max(c[0], c[1], c[2])
	for i := range c {
		if low < 0 {
			c[i] = l + (c[i]-l)*l/(l-low)
		}
		if high > 1 {
			c[i] = l + (c[i]-l)*(1-l)/(high-l)
		}
	}
	return c
}

func withSaturation(c [3]float32, s float32) [3]float32 {
	low, span := min(c[0], c[1], c[2]), saturation(c)
	if span == 0 {
		return [3]float32{}
	}
	for i := range c {
		c[i] = (c[i] - low) * s / span
	}
	return c
}

// colrV1Pixels draws the glyph. The size and the offsets follow segmentsToImage.
func colrV1Pixels(n *colrV1, scale float64, subpixelOffset fixed.Point26_6, bounds fixed.Rectangle26_6) *image.RGBA {
	w, h := (bounds.Max.X - bounds.Min.X).Ceil(), (bounds.Max.Y - bounds.Min.Y).Ceil()
	if n == nil || w <= 0 || h <= 0 {
		return nil
	}
	picture := newColrV1Picture(w+1, h+1)
	picture.draw(n, affine{
		xx: scale, yy: -scale,
		dx: float64(fixed26_6ToFloat32(-bounds.Min.X + subpixelOffset.X)),
		dy: float64(fixed26_6ToFloat32(-bounds.Min.Y + subpixelOffset.Y)),
	}, nil)
	out := image.NewRGBA(image.Rect(0, 0, picture.w, picture.h))
	for i, c := range picture.pix {
		for j, v := range c {
			out.Pix[4*i+j] = uint8(max(0, min(1, v))*255 + 0.5)
		}
	}
	return out
}

func colrV1ToImage(n *colrV1, scale float64, subpixelOffset fixed.Point26_6, bounds fixed.Rectangle26_6) *gpu.Image {
	if pixels := colrV1Pixels(n, scale, subpixelOffset, bounds); pixels != nil {
		return gpu.NewImageFromImage(pixels)
	}
	return nil
}
