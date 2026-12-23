package fluidui

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"strconv"
)

// VectorMatrix is an affine transform as SVG writes it: x' = a*x + c*y + e and
// y' = b*x + d*y + f.
type VectorMatrix [6]float64

// VectorPath is a shape, parsed from SVG path data and flattened to straight lines. It is
// static: draw it by rasterising it with RasterizeVector, which needs doing once, or
// stroke part of it with Portion and Renderer.Stroke.
type VectorPath struct {
	loops  [][][2]float64
	closed []bool
}

// flattenSteps is how many lines stand for a curve, which is plenty at any size a path
// made for a screen is drawn.
const flattenSteps = 24

// ParseVectorPath reads SVG path data: M, L, H, V, C, S, Q, T, A and Z, in either case.
// Curves and arcs are flattened to lines. Anything else is refused rather than drawn wrongly.
func ParseVectorPath(data string) (VectorPath, error) {
	var path VectorPath
	var loop [][2]float64
	var x, y, startX, startY, controlX, controlY float64
	var previous byte
	finish := func(closed bool) {
		if len(loop) > 1 {
			path.loops, path.closed = append(path.loops, loop), append(path.closed, closed)
		}
		loop = nil
	}
	at := 0
	skip := func() {
		for at < len(data) && (data[at] == ' ' || data[at] == ',' || data[at] == '\n' || data[at] == '\t' || data[at] == '\r') {
			at++
		}
	}
	number := func() (float64, error) {
		skip()
		start := at
		if at < len(data) && (data[at] == '-' || data[at] == '+') {
			at++
		}
		dot := false
		for at < len(data) && (data[at] >= '0' && data[at] <= '9' || data[at] == '.' && !dot) {
			dot = dot || data[at] == '.'
			at++
		}
		if at < len(data) && (data[at] == 'e' || data[at] == 'E') {
			at++
			if at < len(data) && (data[at] == '-' || data[at] == '+') {
				at++
			}
			for at < len(data) && data[at] >= '0' && data[at] <= '9' {
				at++
			}
		}
		value, err := strconv.ParseFloat(data[start:at], 64)
		if err != nil {
			return 0, fmt.Errorf("vector path: a number was expected at %d", start)
		}
		return value, nil
	}
	numbers := func(count int) ([]float64, error) {
		values := make([]float64, count)
		for i := range values {
			value, err := number()
			if err != nil {
				return nil, err
			}
			values[i] = value
		}
		return values, nil
	}
	cubic := func(x1, y1, x2, y2, x3, y3 float64) {
		for i := 1; i <= flattenSteps; i++ {
			t := float64(i) / flattenSteps
			u := 1 - t
			a, b, c, d := u*u*u, 3*u*u*t, 3*u*t*t, t*t*t
			loop = append(loop, [2]float64{a*x + b*x1 + c*x2 + d*x3, a*y + b*y1 + c*y2 + d*y3})
		}
		x, y = x3, y3
	}
	// A flag is a single 0 or 1, which an optimiser may write with nothing after it.
	flag := func() (bool, error) {
		skip()
		if at < len(data) && (data[at] == '0' || data[at] == '1') {
			at++
			return data[at-1] == '1', nil
		}
		return false, fmt.Errorf("vector path: a flag was expected at %d", at)
	}
	// arc follows an elliptical arc to (x2, y2), as the SVG implementation notes work it out:
	// from the two endpoints to the centre and the angles it sweeps.
	arc := func(rx, ry, rotation float64, large, sweep bool, x2, y2 float64) {
		x1, y1 := x, y
		x, y = x2, y2
		if x1 == x2 && y1 == y2 {
			return
		}
		rx, ry = math.Abs(rx), math.Abs(ry)
		if rx == 0 || ry == 0 {
			loop = append(loop, [2]float64{x2, y2})
			return
		}
		sin, cos := math.Sincos(rotation * math.Pi / 180)
		dx, dy := (x1-x2)/2, (y1-y2)/2
		x1p, y1p := cos*dx+sin*dy, -sin*dx+cos*dy
		// Radii too small to reach the end are grown until they just do.
		if scale := x1p*x1p/(rx*rx) + y1p*y1p/(ry*ry); scale > 1 {
			rx, ry = rx*math.Sqrt(scale), ry*math.Sqrt(scale)
		}
		numerator := rx*rx*ry*ry - rx*rx*y1p*y1p - ry*ry*x1p*x1p
		coefficient := math.Sqrt(math.Max(0, numerator/(rx*rx*y1p*y1p+ry*ry*x1p*x1p)))
		if large == sweep {
			coefficient = -coefficient
		}
		cxp, cyp := coefficient*rx*y1p/ry, -coefficient*ry*x1p/rx
		cx, cy := cos*cxp-sin*cyp+(x1+x2)/2, sin*cxp+cos*cyp+(y1+y2)/2
		start := math.Atan2((y1p-cyp)/ry, (x1p-cxp)/rx)
		end := math.Atan2((-y1p-cyp)/ry, (-x1p-cxp)/rx)
		sweepAngle := end - start
		if sweep && sweepAngle < 0 {
			sweepAngle += 2 * math.Pi
		} else if !sweep && sweepAngle > 0 {
			sweepAngle -= 2 * math.Pi
		}
		// As fine as a curve is per quarter turn.
		steps := max(1, int(math.Ceil(math.Abs(sweepAngle)/(math.Pi/2)*flattenSteps)))
		for i := 1; i < steps; i++ {
			sinT, cosT := math.Sincos(start + sweepAngle*float64(i)/float64(steps))
			loop = append(loop, [2]float64{cx + rx*cosT*cos - ry*sinT*sin, cy + rx*cosT*sin + ry*sinT*cos})
		}
		loop = append(loop, [2]float64{x2, y2})
	}
	var command byte
	for {
		skip()
		if at >= len(data) {
			break
		}
		if c := data[at]; c >= 'A' && c <= 'Z' || c >= 'a' && c <= 'z' {
			command = c
			at++
		} else if command == 0 {
			return VectorPath{}, fmt.Errorf("vector path: a command was expected at %d", at)
		}
		relative := command >= 'a'
		base := func(value, origin float64) float64 {
			if relative {
				return value + origin
			}
			return value
		}
		upper := command &^ 0x20
		switch upper {
		case 'M':
			v, err := numbers(2)
			if err != nil {
				return VectorPath{}, err
			}
			finish(false)
			x, y = base(v[0], x), base(v[1], y)
			startX, startY = x, y
			loop = [][2]float64{{x, y}}
			// What follows a move without a command of its own is a line.
			if relative {
				command = 'l'
			} else {
				command = 'L'
			}
		case 'L':
			v, err := numbers(2)
			if err != nil {
				return VectorPath{}, err
			}
			x, y = base(v[0], x), base(v[1], y)
			loop = append(loop, [2]float64{x, y})
		case 'H':
			v, err := numbers(1)
			if err != nil {
				return VectorPath{}, err
			}
			x = base(v[0], x)
			loop = append(loop, [2]float64{x, y})
		case 'V':
			v, err := numbers(1)
			if err != nil {
				return VectorPath{}, err
			}
			y = base(v[0], y)
			loop = append(loop, [2]float64{x, y})
		case 'C':
			v, err := numbers(6)
			if err != nil {
				return VectorPath{}, err
			}
			x1, y1, x2, y2, x3, y3 := base(v[0], x), base(v[1], y), base(v[2], x), base(v[3], y), base(v[4], x), base(v[5], y)
			cubic(x1, y1, x2, y2, x3, y3)
			controlX, controlY = x2, y2
		case 'S':
			v, err := numbers(4)
			if err != nil {
				return VectorPath{}, err
			}
			x1, y1 := x, y
			if previous == 'C' || previous == 'S' {
				x1, y1 = 2*x-controlX, 2*y-controlY
			}
			x2, y2, x3, y3 := base(v[0], x), base(v[1], y), base(v[2], x), base(v[3], y)
			cubic(x1, y1, x2, y2, x3, y3)
			controlX, controlY = x2, y2
		case 'Q', 'T':
			var qx, qy, x3, y3 float64
			if upper == 'Q' {
				v, err := numbers(4)
				if err != nil {
					return VectorPath{}, err
				}
				qx, qy, x3, y3 = base(v[0], x), base(v[1], y), base(v[2], x), base(v[3], y)
			} else {
				v, err := numbers(2)
				if err != nil {
					return VectorPath{}, err
				}
				qx, qy = x, y
				if previous == 'Q' || previous == 'T' {
					qx, qy = 2*x-controlX, 2*y-controlY
				}
				x3, y3 = base(v[0], x), base(v[1], y)
			}
			cubic(x+2*(qx-x)/3, y+2*(qy-y)/3, x3+2*(qx-x3)/3, y3+2*(qy-y3)/3, x3, y3)
			controlX, controlY = qx, qy
		case 'A':
			v, err := numbers(3)
			if err != nil {
				return VectorPath{}, err
			}
			large, err := flag()
			if err != nil {
				return VectorPath{}, err
			}
			sweep, err := flag()
			if err != nil {
				return VectorPath{}, err
			}
			end, err := numbers(2)
			if err != nil {
				return VectorPath{}, err
			}
			arc(v[0], v[1], v[2], large, sweep, base(end[0], x), base(end[1], y))
		case 'Z':
			finish(true)
			x, y = startX, startY
			loop = [][2]float64{{x, y}}
		default:
			return VectorPath{}, fmt.Errorf("vector path: command %q is not supported", string(command))
		}
		previous = upper
	}
	finish(false)
	return path, nil
}

// Transform is the path moved by m.
func (p VectorPath) Transform(m VectorMatrix) VectorPath {
	moved := VectorPath{loops: make([][][2]float64, len(p.loops)), closed: p.closed}
	for i, loop := range p.loops {
		moved.loops[i] = make([][2]float64, len(loop))
		for j, point := range loop {
			moved.loops[i][j] = [2]float64{m[0]*point[0] + m[2]*point[1] + m[4], m[1]*point[0] + m[3]*point[1] + m[5]}
		}
	}
	return moved
}

// Length is how long the path's outline is.
func (p VectorPath) Length() float64 {
	total := 0.
	for i := range p.loops {
		total += loopLength(p.loopPoints(i))
	}
	return total
}

func (p VectorPath) loopPoints(i int) [][2]float64 {
	if p.closed[i] {
		return append(slices.Clone(p.loops[i]), p.loops[i][0])
	}
	return p.loops[i]
}

func loopLength(points [][2]float64) float64 {
	total := 0.
	for i := 1; i < len(points); i++ {
		total += math.Hypot(points[i][0]-points[i-1][0], points[i][1]-points[i-1][1])
	}
	return total
}

// Portion is the part of the outline between two fractions of its length, for
// Renderer.Stroke: one list of points for each stretch. It is what a dash along the path
// is, so moving the fractions draws the path being traced.
func (p VectorPath) Portion(from, to float64) [][][2]float64 {
	total := p.Length()
	from, to = max(from, 0)*total, min(to, 1)*total
	if total == 0 || to <= from {
		return nil
	}
	var parts [][][2]float64
	walked := 0.
	for i := range p.loops {
		var part [][2]float64
		points := p.loopPoints(i)
		for j := 1; j < len(points); j++ {
			a, b := points[j-1], points[j]
			length := math.Hypot(b[0]-a[0], b[1]-a[1])
			if length == 0 {
				continue
			}
			start, end := max(from, walked), min(to, walked+length)
			if start < end {
				along := func(at float64) [2]float64 {
					t := (at - walked) / length
					return [2]float64{a[0] + (b[0]-a[0])*t, a[1] + (b[1]-a[1])*t}
				}
				if len(part) == 0 {
					part = append(part, along(start))
				}
				part = append(part, along(end))
			}
			walked += length
		}
		if len(part) > 1 {
			parts = append(parts, part)
		}
	}
	return parts
}

// VectorStop is a colour at a place along a gradient, from 0 to 1.
type VectorStop struct {
	Offset float64
	Color  color.NRGBA
}

// VectorGradient runs in a straight line between two points, in the coordinates of the
// path it fills, and holds its end colours beyond them.
type VectorGradient struct {
	X1, Y1, X2, Y2 float64
	Stops          []VectorStop
}

// Transform is the gradient moved by m, which goes with a path moved by the same.
func (g VectorGradient) Transform(m VectorMatrix) VectorGradient {
	g.X1, g.Y1 = m[0]*g.X1+m[2]*g.Y1+m[4], m[1]*g.X1+m[3]*g.Y1+m[5]
	g.X2, g.Y2 = m[0]*g.X2+m[2]*g.Y2+m[4], m[1]*g.X2+m[3]*g.Y2+m[5]
	return g
}

func (g VectorGradient) at(x, y float64) color.NRGBA {
	dx, dy := g.X2-g.X1, g.Y2-g.Y1
	span := dx*dx + dy*dy
	t := 0.
	if span > 0 {
		t = clamp(((x-g.X1)*dx+(y-g.Y1)*dy)/span, 0, 1)
	}
	if len(g.Stops) == 0 {
		return color.NRGBA{}
	}
	if t <= g.Stops[0].Offset {
		return g.Stops[0].Color
	}
	for i := 1; i < len(g.Stops); i++ {
		a, b := g.Stops[i-1], g.Stops[i]
		if t <= b.Offset {
			f := 0.
			if b.Offset > a.Offset {
				f = (t - a.Offset) / (b.Offset - a.Offset)
			}
			mix := func(p, q uint8) uint8 { return uint8(math.Round(float64(p) + (float64(q)-float64(p))*f)) }
			return color.NRGBA{mix(a.Color.R, b.Color.R), mix(a.Color.G, b.Color.G), mix(a.Color.B, b.Color.B), mix(a.Color.A, b.Color.A)}
		}
	}
	return g.Stops[len(g.Stops)-1].Color
}

// VectorLayer is a filled path. A nil Gradient fills with Color.
type VectorLayer struct {
	Path     VectorPath
	Color    color.NRGBA
	Gradient *VectorGradient
	// EvenOdd makes a shape inside a shape a hole whichever way it runs. Otherwise a hole
	// has to run the other way, as with SVG's nonzero.
	EvenOdd bool
}

// vectorSamples is how many scanlines stand for a row of pixels.
const vectorSamples = 4

// RasterizeVector draws layers in order into a bitmap of width by height, showing the
// view rectangle of their coordinates. Blur softens the result by a Gaussian of that
// standard deviation, in the view's units. Rasterizing is slow next to drawing: do it
// once and draw the bitmap.
func RasterizeVector(width, height int, view Rect, blur float64, layers ...VectorLayer) (*Bitmap, error) {
	if width <= 0 || height <= 0 || view.W <= 0 || view.H <= 0 || !finite(blur) || blur < 0 {
		return nil, fmt.Errorf("vector raster needs a size and a view")
	}
	scaleX, scaleY := float64(width)/view.W, float64(height)/view.H
	// Colors add up premultiplied, as compositing and blurring both need.
	pixels := make([][4]float64, width*height)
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
	if blur > 0 {
		gaussian(pixels, width, height, blur*scaleX)
	}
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

type vectorCrossing struct {
	x       float64
	winding int
}

// span adds what one scanline covers to coverage, in whole pixels of a scanline each.
func (l VectorLayer) span(y, viewX, scale float64, coverage []float64) {
	var crossings []vectorCrossing
	for i := range l.Path.loops {
		points := l.Path.loops[i]
		for j := range points {
			a, b := points[j], points[(j+1)%len(points)]
			if (a[1] <= y) == (b[1] <= y) {
				continue
			}
			x := a[0] + (y-a[1])/(b[1]-a[1])*(b[0]-a[0])
			winding := 1
			if a[1] > b[1] {
				winding = -1
			}
			crossings = append(crossings, vectorCrossing{(x - viewX) * scale, winding})
		}
	}
	slices.SortFunc(crossings, func(a, b vectorCrossing) int {
		switch {
		case a.x < b.x:
			return -1
		case a.x > b.x:
			return 1
		}
		return 0
	})
	inside := 0
	for i := 0; i+1 < len(crossings); i++ {
		inside += crossings[i].winding
		filled := inside != 0
		if l.EvenOdd {
			filled = (i+1)%2 == 1
		}
		if !filled {
			continue
		}
		from, to := max(crossings[i].x, 0), min(crossings[i+1].x, float64(len(coverage)))
		for column := int(from); column < len(coverage) && float64(column) < to; column++ {
			coverage[column] += min(to, float64(column+1)) - max(from, float64(column))
		}
	}
}

// gaussian blurs premultiplied pixels with three box passes each way, the usual stand-in,
// which is what SVG's own feGaussianBlur specifies for a deviation this size.
func gaussian(pixels [][4]float64, width, height int, deviation float64) {
	size := int(math.Floor(deviation*3*math.Sqrt(2*math.Pi)/4 + .5))
	if size < 2 {
		return
	}
	buffer := make([][4]float64, max(width, height))
	box := func(start, stride, count, radiusBefore, radiusAfter int) {
		var sum [4]float64
		read := func(i int) [4]float64 {
			if i < 0 || i >= count {
				return [4]float64{}
			}
			return pixels[start+i*stride]
		}
		for i := -radiusBefore; i <= radiusAfter; i++ {
			v := read(i)
			for c := range sum {
				sum[c] += v[c]
			}
		}
		span := float64(radiusBefore + radiusAfter + 1)
		for i := range count {
			for c := range sum {
				buffer[i][c] = sum[c] / span
			}
			gone, come := read(i-radiusBefore), read(i+radiusAfter+1)
			for c := range sum {
				sum[c] += come[c] - gone[c]
			}
		}
		for i := range count {
			pixels[start+i*stride] = buffer[i]
		}
	}
	before, after := size/2, size/2
	third := size / 2
	if size%2 == 0 {
		after = size/2 - 1
	}
	passes := [3][2]int{{before, after}, {after, before}, {third, third}}
	for _, pass := range passes {
		for row := range height {
			box(row*width, 1, width, pass[0], pass[1])
		}
	}
	for _, pass := range passes {
		for column := range width {
			box(column, width, height, pass[0], pass[1])
		}
	}
}
