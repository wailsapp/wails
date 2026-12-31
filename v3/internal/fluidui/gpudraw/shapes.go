package gpudraw

import (
	"image/color"
	"math"
	"slices"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/paintcolor"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

func (b *Backend) Fill(r fluidui.Rect, radius float64, c color.Color) {
	if b.recording() {
		if e := b.fillRun(radius, c); e != nil {
			b.fillOnto(e, r, radius, c)
			return
		}
		b.recCall(&Entry{Op: OpFill, r: r, f: [4]float64{radius}, c: c})
		defer b.recEnd()
	}
	b.rounded(r, radius, 0, c)
}

func (b *Backend) Border(r fluidui.Rect, radius, width float64, c color.Color) {
	if !finite(width) || width <= 0 {
		return
	}
	if b.recording() {
		b.recCall(&Entry{Op: OpBorder, r: r, f: [4]float64{radius, width}, c: c})
		defer b.recEnd()
	}
	b.rounded(r, radius, width*b.scale, c)
}

func (b *Backend) Shadow(r fluidui.Rect, radius, blur float64, c color.Color) {
	if b.recording() {
		b.recCall(&Entry{Op: OpShadow, r: r, f: [4]float64{radius, blur}, c: c})
		defer b.recEnd()
	}
	if !finite(blur) || blur <= 0 {
		b.Fill(r, radius, c)
		return
	}
	b.rounded(r, radius, -blur*b.scale/2, c)
}

// rounded draws the rounded rectangle and returns it in physical pixels (false: it drew
// nothing).
func (b *Backend) rounded(r fluidui.Rect, radius, stroke float64, c color.Color) (fluidui.Rect, bool) {
	if b.closed || paintcolor.Alpha(c) == 0 || !validRect(r) || !finite(radius) {
		return fluidui.Rect{}, false
	}
	r = b.physical(r)
	drawn := r
	radius = math.Max(0, math.Min(radius*b.scale, math.Min(r.W, r.H)/2))
	pad := 1.0
	if stroke < 0 {
		pad += -stroke * 5
	}
	x, y, halfW, halfH := r.X+r.W/2, r.Y+r.H/2, r.W/2, r.H/2
	b.prepare(false, nil)
	b.quad([4][2]float64{{x - halfW - pad, y - halfH - pad}, {x + halfW + pad, y - halfH - pad}, {x - halfW - pad, y + halfH + pad}, {x + halfW + pad, y + halfH + pad}},
		[4][2]float64{{-halfW - pad, -halfH - pad}, {halfW + pad, -halfH - pad}, {-halfW - pad, halfH + pad}, {halfW + pad, halfH + pad}},
		[4]float64{halfW, halfH, radius, stroke}, c)
	return drawn, true
}

func (b *Backend) quad(destination, source [4][2]float64, custom [4]float64, c color.Color) bool {
	return b.appendQuad(destination, source, custom, c, false)
}

func (b *Backend) textureQuad(destination, source [4][2]float64, custom [4]float64, c color.Color) bool {
	return b.appendQuad(destination, source, custom, c, true)
}

func (b *Backend) appendQuad(destination, source [4][2]float64, custom [4]float64, c color.Color, textured bool) bool {
	measure := b.measuringText || b.measuring() // measuringText is not muted
	if measure || len(b.clips) != 0 {
		d := &destination
		x0, y0, x1, y1 := d[0][0], d[0][1], d[0][0], d[0][1]
		for i := 1; i < 4; i++ {
			x0, y0, x1, y1 = lo(x0, d[i][0]), lo(y0, d[i][1]), hi(x1, d[i][0]), hi(y1, d[i][1])
		}
		if b.measuringText {
			b.textBox.add(x0, y0, x1, y1)
		} else if measure {
			b.ink(x0, y0, x1, y1)
		}
		if b.clipsRect(x0, y0, x1, y1) {
			return false
		}
	}
	start := uint32(len(b.vertices))
	r, g, blue, a := colorFloats(c)
	rgba := [4]float32{r, g, blue, a}
	b.vertices = slices.Grow(b.vertices, 4)[:len(b.vertices)+4]
	out := (*[4]gpu.Vertex)(b.vertices[start:])
	if custom[0] == 0 && textured {
		// Interpolate source-local coordinates independently of atlas placement.
		// Nearest copies do not use them. Keep fractional source crops; only the
		// integer anchor is removed.
		origin := [2]float64{math.Floor(source[0][0]), math.Floor(source[0][1])}
		writeFilteredQuadVertices(out, &destination, &source, &rgba, &origin)
	} else {
		writeQuadVertices(out, &destination, &source, &rgba, &custom)
	}
	if textured {
		mode := float32(-1)
		if custom[0] > 0 {
			mode = -2
		}
		for i := range out {
			out[i].Custom0 = mode
			out[i].Custom3 = b.glyphCurve // the texture shader's smoothing curve, 0 for none
		}
	}
	b.indices = append(b.indices, start, start+1, start+2, start+1, start+3, start+2)
	b.shared.stats.Primitives++
	return true
}

func (b *Backend) Line(points [][2]float64, width float64, c color.Color) {
	if b.closed || len(points) < 2 || paintcolor.Alpha(c) == 0 || !finite(width) || width <= 0 {
		return
	}
	if b.recording() {
		b.recCall(&Entry{Op: OpLine, f: [4]float64{width}, c: c, pts: b.recPoints(points)})
		defer b.recEnd()
	}
	var small [3][2]float64
	clean := small[:0]
	if len(points) > len(small) {
		clean = make([][2]float64, 0, len(points))
	}
	for _, p := range points {
		if !finite(p[0]) || !finite(p[1]) {
			return
		}
		if len(clean) == 0 || math.Hypot(p[0]-clean[len(clean)-1][0], p[1]-clean[len(clean)-1][1]) > 1e-6 {
			clean = append(clean, p)
		}
	}
	if len(clean) < 2 {
		return
	}
	if len(clean) > 3 {
		clean = collapseCollinear(clean)
	}
	if len(clean) == 2 {
		b.lineSegment(clean[0], clean[1], width, c)
		return
	}
	if len(clean) == 3 {
		b.lineJoint(clean, width, c)
		return
	}
	// Existing longer paths retain their segment renderer. All current
	// translucent trails and corner brackets use the union path above.
	for i := 1; i < len(clean); i++ {
		b.lineSegment(clean[i-1], clean[i], width, c)
	}
}

func (b *Backend) lineSegment(a, z [2]float64, width float64, c color.Color) {
	dx, dy := (z[0]-a[0])*b.scale, (z[1]-a[1])*b.scale
	length := math.Hypot(dx, dy)
	ux, uy := dx/length, dy/length
	radius := width * b.scale / 2
	halfW, halfH := length/2+radius, radius
	cx, cy := (a[0]+z[0])*b.scale/2, (a[1]+z[1])*b.scale/2
	local := [4][2]float64{{-halfW - 1, -halfH - 1}, {halfW + 1, -halfH - 1}, {-halfW - 1, halfH + 1}, {halfW + 1, halfH + 1}}
	var destination [4][2]float64
	for j, p := range local {
		destination[j] = [2]float64{cx + p[0]*ux - p[1]*uy, cy + p[0]*uy + p[1]*ux}
	}
	b.prepare(false, nil)
	b.quad(destination, local, [4]float64{halfW, halfH, radius, 0}, c)
}

func (b *Backend) lineJoint(points [][2]float64, width float64, c color.Color) {
	a, m, z := points[0], points[1], points[2]
	dx, dy := (m[0]-a[0])*b.scale, (m[1]-a[1])*b.scale
	length := math.Hypot(dx, dy)
	ux, uy := dx/length, dy/length
	zx, zy := (z[0]-a[0])*b.scale, (z[1]-a[1])*b.scale
	cx, cy := zx*ux+zy*uy, -zx*uy+zy*ux
	radius := width * b.scale / 2
	pad := radius + 1
	left, right := math.Min(0, cx)-pad, math.Max(length, cx)+pad
	top, bottom := math.Min(0, cy)-pad, math.Max(0, cy)+pad
	local := [4][2]float64{{left, top}, {right, top}, {left, bottom}, {right, bottom}}
	var destination [4][2]float64
	for i, p := range local {
		destination[i] = [2]float64{a[0]*b.scale + p[0]*ux - p[1]*uy, a[1]*b.scale + p[0]*uy + p[1]*ux}
	}
	b.prepare(false, nil)
	if !b.quad(destination, local, [4]float64{length, cx, cy, radius}, c) {
		return
	}
	// Shader vertex colours are arbitrary floats, not clamped by Ebitengine.
	// A negative alpha tags the two-segment union; the shader restores its
	// sign before blending. RGB keeps its original premultiplied values.
	for i := len(b.vertices) - 4; i < len(b.vertices); i++ {
		b.vertices[i].ColorA = -b.vertices[i].ColorA
	}
}

func collapseCollinear(points [][2]float64) [][2]float64 {
	a, z := points[0], points[1]
	dx, dy := z[0]-a[0], z[1]-a[1]
	length := math.Hypot(dx, dy)
	lo, hi := 0.0, length
	low, high := a, z
	for _, p := range points[2:] {
		if math.Abs(cross(a, z, p)) > 1e-7*length {
			return points
		}
		distance := ((p[0]-a[0])*dx + (p[1]-a[1])*dy) / length
		if distance < lo {
			lo, low = distance, p
		}
		if distance > hi {
			hi, high = distance, p
		}
	}
	points[0], points[1] = low, high
	return points[:2]
}

// Polygon uses ear-clipping so concave widget paths are filled correctly.
func (b *Backend) Polygon(points [][2]float64, c color.Color) {
	if b.recording() {
		b.recCall(&Entry{Op: OpPolygon, c: c, pts: b.recPoints(points)})
		defer b.recEnd()
	}
	if b.closed || len(points) < 3 || paintcolor.Alpha(c) == 0 {
		return
	}
	for _, p := range points {
		if !finite(p[0]) || !finite(p[1]) {
			return
		}
	}
	if b.polygonClipped(points) {
		return
	}
	triangles := triangulate(points)
	if len(triangles) == 0 {
		return
	}
	b.prepare(false, nil)
	start := uint32(len(b.vertices))
	r, g, blue, a := colorFloats(c)
	// A one-pixel coverage fringe keeps polygon edges antialiased without
	// breaking the shape batch (the ribbon study contains many polygons).
	direction := polygonDirection(points)
	for i, p := range points {
		previous, next := points[(i+len(points)-1)%len(points)], points[(i+1)%len(points)]
		nx, ny := fringeNormal(previous, p, next, direction)
		x, y := p[0]*b.scale, p[1]*b.scale
		b.vertices = append(b.vertices,
			gpu.Vertex{DstX: float32(x - nx*.5), DstY: float32(y - ny*.5), ColorR: r, ColorG: g, ColorB: blue, ColorA: a, Custom2: -1},
			gpu.Vertex{DstX: float32(x + nx*.5), DstY: float32(y + ny*.5), Custom2: -1})
	}
	if b.measuring() { // (the fringe's corners reach past the points at sharp angles)
		vs := b.vertices[start:] // (finite: the points were checked)
		x0, y0, x1, y1 := vs[0].DstX, vs[0].DstY, vs[0].DstX, vs[0].DstY
		for _, v := range vs[1:] {
			x0, y0, x1, y1 = min(x0, v.DstX), min(y0, v.DstY), max(x1, v.DstX), max(y1, v.DstY)
		}
		b.ink(float64(x0)-1, float64(y0)-1, float64(x1)+1, float64(y1)+1)
	}
	for _, index := range triangles {
		b.indices = append(b.indices, start+index*2)
	}
	for i := range points {
		a, z := start+uint32(i)*2, start+uint32((i+1)%len(points))*2
		b.indices = append(b.indices, a, z, a+1, a+1, z, z+1)
	}
	b.shared.stats.Primitives++
}

// polygonClipped avoids tessellating a path rejected by an ordinary clip. Keep
// the original recording and its raw fringe extent so scrolling can reveal it.
func (b *Backend) polygonClipped(points [][2]float64) bool {
	if len(b.clips) == 0 {
		return false
	}
	x0, y0 := points[0][0]*b.scale, points[0][1]*b.scale
	x1, y1 := x0, y0
	for _, p := range points[1:] {
		x, y := p[0]*b.scale, p[1]*b.scale
		x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x), max(y1, y)
	}
	// fringeNormal's components are bounded by 8: the half-pixel fringe
	// reaches at most four physical pixels, with one more for ink coverage.
	if !finite(x0) || !finite(y0) || !finite(x1) || !finite(y1) || !b.clipsRect(x0-5, y0-5, x1+5, y1+5) {
		return false
	}
	if b.measuring() {
		direction := polygonDirection(points)
		var box inkBox
		for i, p := range points {
			previous, next := points[(i+len(points)-1)%len(points)], points[(i+1)%len(points)]
			nx, ny := fringeNormal(previous, p, next, direction)
			x, y := p[0]*b.scale, p[1]*b.scale
			a, c := float32(x-nx*.5), float32(x+nx*.5)
			d, e := float32(y-ny*.5), float32(y+ny*.5)
			if !finite(float64(a)) || !finite(float64(c)) || !finite(float64(d)) || !finite(float64(e)) {
				return false
			}
			box.add(float64(min(a, c)), float64(min(d, e)), float64(max(a, c)), float64(max(d, e)))
		}
		// These are the same float32 vertices and one-pixel expansion as the
		// ordinary path. A rejected invalid path may conservatively retain
		// this box; replay still performs its original validation.
		b.ink(float64(box.x0)-1, float64(box.y0)-1, float64(box.x1)+1, float64(box.y1)+1)
	}
	return true
}

func (b *Backend) drawTexture(texture *gpu.Image, source, destination fluidui.Rect, c color.Color) {
	if b.closed || texture == nil || paintcolor.Alpha(c) == 0 || !validRect(source) || !validRect(destination) {
		return
	}
	destination = b.physical(destination)
	b.prepare(true, texture)
	var sampling [4]float64
	if source.W == destination.W && source.H == destination.H &&
		source.X-destination.X == math.Trunc(source.X-destination.X) && source.Y-destination.Y == math.Trunc(source.Y-destination.Y) {
		// Exact pixel copies must not acquire a second filter from small
		// interpolation errors in texture coordinates, including opacity layers.
		sampling[0] = 1
	}
	b.textureQuad(rectCorners(destination), rectCorners(source), sampling, c)
}

// drawItalicTexture shears the cached glyph quad on the GPU. It keeps glyph
// coverage in the shared atlas and avoids rasterising styled strings on CPU.
func (b *Backend) drawItalicTexture(texture *gpu.Image, source, destination fluidui.Rect, c color.Color) {
	if b.closed || texture == nil || paintcolor.Alpha(c) == 0 || !validRect(source) || !validRect(destination) {
		return
	}
	destination = b.physical(destination)
	shear := destination.H * .2
	b.prepare(true, texture)
	b.textureQuad([4][2]float64{
		{destination.X + shear, destination.Y},
		{destination.X + destination.W + shear, destination.Y},
		{destination.X, destination.Y + destination.H},
		{destination.X + destination.W, destination.Y + destination.H},
	}, rectCorners(source), [4]float64{}, c)
}

// drawTextureTransformed draws a cached glyph quad with a per-cluster motion
// transform. Corners are composed in physical pixels so the glyph keeps its
// cached coverage; a fractional move filters once, as a browser compositor does.
func (b *Backend) drawTextureTransformed(texture *gpu.Image, source, destination fluidui.Rect, c color.Color, t fluidui.Transform, italic bool) {
	if b.closed || texture == nil || paintcolor.Alpha(c) == 0 || !validRect(source) || !validRect(destination) {
		return
	}
	pd := b.physical(destination)
	pt := t
	pt.X *= b.scale
	pt.Y *= b.scale
	corners := rectCorners(pd)
	for i := range corners {
		if italic {
			corners[i][0] += (corners[i][1] - pd.Y) * .2
		}
		corners[i][0], corners[i][1] = pt.Point(pd, corners[i][0], corners[i][1])
	}
	b.prepare(true, texture)
	b.textureQuad(corners, rectCorners(source), [4]float64{}, c)
}

func rectCorners(r fluidui.Rect) [4][2]float64 {
	return [4][2]float64{{r.X, r.Y}, {r.X + r.W, r.Y}, {r.X, r.Y + r.H}, {r.X + r.W, r.Y + r.H}}
}

func triangulate(points [][2]float64) []uint32 {
	remaining := make([]uint32, len(points))
	area := 0.0
	for i, p := range points {
		remaining[i] = uint32(i)
		n := points[(i+1)%len(points)]
		area += p[0]*n[1] - n[0]*p[1]
	}
	direction := 1.0
	if area < 0 {
		direction = -1
	}
	result := make([]uint32, 0, (len(points)-2)*3)
	for len(remaining) > 3 {
		found := false
		for i, current := range remaining {
			previous, next := remaining[(i+len(remaining)-1)%len(remaining)], remaining[(i+1)%len(remaining)]
			a, b, c := points[previous], points[current], points[next]
			if cross(a, b, c)*direction <= 1e-10 {
				continue
			}
			// Thin arcs have many vertices, most well outside this ear.
			x0, x1 := min(a[0], b[0], c[0]), max(a[0], b[0], c[0])
			y0, y1 := min(a[1], b[1], c[1]), max(a[1], b[1], c[1])
			contains := false
			for _, test := range remaining {
				if test == previous || test == current || test == next {
					continue
				}
				p := points[test]
				if p[0] < x0 || p[0] > x1 || p[1] < y0 || p[1] > y1 {
					continue
				}
				if cross(a, b, p)*direction >= 0 && cross(b, c, p)*direction >= 0 && cross(c, a, p)*direction >= 0 {
					contains = true
					break
				}
			}
			if contains {
				continue
			}
			result = append(result, previous, current, next)
			remaining = append(remaining[:i], remaining[i+1:]...)
			found = true
			break
		}
		if !found {
			return nil
		}
	}
	return append(result, remaining...)
}

func cross(a, b, c [2]float64) float64 { return (b[0]-a[0])*(c[1]-a[1]) - (b[1]-a[1])*(c[0]-a[0]) }

func polygonDirection(points [][2]float64) float64 {
	area := 0.0
	for i, p := range points {
		n := points[(i+1)%len(points)]
		area += p[0]*n[1] - n[0]*p[1]
	}
	if area < 0 {
		return -1
	}
	return 1
}

func fringeNormal(previous, point, next [2]float64, direction float64) (float64, float64) {
	ax, ay := point[0]-previous[0], point[1]-previous[1]
	bx, by := next[0]-point[0], next[1]-point[1]
	al, bl := math.Hypot(ax, ay), math.Hypot(bx, by)
	if al < 1e-8 || bl < 1e-8 {
		return 0, 0
	}
	anx, any := direction*ay/al, -direction*ax/al
	bnx, bny := direction*by/bl, -direction*bx/bl
	nx, ny := anx+bnx, any+bny
	denominator := math.Max(1+anx*bnx+any*bny, .25)
	return nx / denominator, ny / denominator
}
