package gpudraw

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
	"math"
)

// FillVerticalGradient uses vertex interpolation and the existing rounded shape
// shader. Constant-color fringe strips preserve endpoint colours and antialiasing
// without extrapolating alpha into the shader's signed-alpha line encoding.
func (b *Backend) FillVerticalGradient(bounds fluidui.Rect, radius float64, top, bottom color.Color) {
	if b.closed || !validRect(bounds) || !finite(radius) {
		return
	}
	if b.recording() {
		e := Entry{Op: OpGradient, r: bounds, f: [4]float64{radius}, c: top}
		if c, ok := bottom.(color.NRGBA); ok { // (in n, which is no allocation: the usual case)
			e.n = 1<<32 | int(c.R)<<24 | int(c.G)<<16 | int(c.B)<<8 | int(c.A)
		} else {
			e.x = gradientBottom{bottom}
		}
		b.recCall(&e)
		defer b.recEnd()
	}
	r := b.physical(bounds)
	hw, hh := r.W/2, r.H/2
	radius = max(0, min(radius*b.scale, math.Min(hw, hh)))
	topR, topG, topB, topA := colorFloats(top)
	bottomR, bottomG, bottomB, bottomA := colorFloats(bottom)
	if topA == 0 && bottomA == 0 {
		return
	}
	b.prepare(false, nil)
	rows := [4]float64{-hh - 1, -hh, hh, hh + 1}
	for i := 0; i < 3; i++ {
		local := [4][2]float64{{-hw - 1, rows[i]}, {hw + 1, rows[i]}, {-hw - 1, rows[i+1]}, {hw + 1, rows[i+1]}}
		var destination [4][2]float64
		for j, p := range local {
			destination[j] = [2]float64{r.X + hw + p[0], r.Y + hh + p[1]}
		}
		if !b.quad(destination, local, [4]float64{hw, hh, radius, 0}, top) {
			continue
		}
		vertices := b.vertices[len(b.vertices)-4:]
		for j := range vertices {
			v := &vertices[j]
			v.ColorR, v.ColorG, v.ColorB, v.ColorA = topR, topG, topB, topA
			if i == 2 || i == 1 && j >= 2 {
				v.ColorR, v.ColorG, v.ColorB, v.ColorA = bottomR, bottomG, bottomB, bottomA
			}
		}
	}
}

// FillLinearGradient is FillVerticalGradient at any angle: from at the side the angle
// points away from, to at the side it points towards. The angle is CSS's, in degrees
// clockwise from pointing up, so 180 is FillVerticalGradient. A two-stop linear gradient is linear
// across the box, so one quad whose corners carry their colours draws it exactly. The
// antialiasing fringe takes the colour of the box edge it is beside rather than running
// the gradient on past the stops.
func (b *Backend) FillLinearGradient(bounds fluidui.Rect, radius, angle float64, from, to color.Color) {
	if b.closed || !validRect(bounds) || !finite(radius) || !finite(angle) {
		return
	}
	if b.recording() {
		e := Entry{Op: OpGradient, r: bounds, f: [4]float64{radius, angle, 1}, c: from}
		if c, ok := to.(color.NRGBA); ok {
			e.n = 1<<32 | int(c.R)<<24 | int(c.G)<<16 | int(c.B)<<8 | int(c.A)
		} else {
			e.x = gradientBottom{to}
		}
		b.recCall(&e)
		defer b.recEnd()
	}
	r := b.physical(bounds)
	hw, hh := r.W/2, r.H/2
	radius = max(0, min(radius*b.scale, math.Min(hw, hh)))
	fr, fg, fb, fa := colorFloats(from)
	tr, tg, tb, ta := colorFloats(to)
	if fa == 0 && ta == 0 {
		return
	}
	sin, cos := math.Sincos(angle * math.Pi / 180)
	dx, dy := sin, -cos // towards to, on the screen
	half := math.Abs(dx)*hw + math.Abs(dy)*hh
	if half <= 0 {
		half = 1
	}
	b.prepare(false, nil)
	local := [4][2]float64{{-hw - 1, -hh - 1}, {hw + 1, -hh - 1}, {-hw - 1, hh + 1}, {hw + 1, hh + 1}}
	var destination [4][2]float64
	for j, p := range local {
		destination[j] = [2]float64{r.X + hw + p[0], r.Y + hh + p[1]}
	}
	if !b.quad(destination, local, [4]float64{hw, hh, radius, 0}, from) {
		return
	}
	vertices := b.vertices[len(b.vertices)-4:]
	for j := range vertices {
		p := local[j]
		x, y := max(-hw, min(hw, p[0])), max(-hh, min(hh, p[1]))
		t := float32(max(0, min(1, ((x*dx+y*dy)/half+1)/2)))
		v := &vertices[j]
		v.ColorR, v.ColorG, v.ColorB, v.ColorA = fr+(tr-fr)*t, fg+(tg-fg)*t, fb+(tb-fb)*t, fa+(ta-fa)*t
	}
}
