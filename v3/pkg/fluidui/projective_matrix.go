package fluidui

import "math"

// ProjectiveMatrix is a row-major planar homography. The zero value is identity.
// Points map to (m0*x+m1*y+m2, m3*x+m4*y+m5) / (m6*x+m7*y+m8).
// A positive denominator lies in front of the projection plane.
type ProjectiveMatrix [9]float64

const projectionNear = 1e-6

func (m ProjectiveMatrix) resolved() ProjectiveMatrix {
	if m == (ProjectiveMatrix{}) {
		return ProjectiveMatrix{1, 0, 0, 0, 1, 0, 0, 0, 1}
	}
	return m
}

// Point maps a point. Points on or behind the projection plane return infinity.
func (m ProjectiveMatrix) Point(x, y float64) (float64, float64) {
	m = m.resolved()
	w := m[6]*x + m[7]*y + m[8]
	if w < projectionNear || !finite(w) {
		return math.Inf(1), math.Inf(1)
	}
	return (m[0]*x + m[1]*y + m[2]) / w, (m[3]*x + m[4]*y + m[5]) / w
}

// Then applies next after m.
func (m ProjectiveMatrix) Then(next ProjectiveMatrix) ProjectiveMatrix {
	m, next = m.resolved(), next.resolved()
	var out ProjectiveMatrix
	for row := 0; row < 3; row++ {
		for col := 0; col < 3; col++ {
			for k := 0; k < 3; k++ {
				out[row*3+col] += next[row*3+k] * m[k*3+col]
			}
		}
	}
	return out
}

// Inverse rejects singular mappings rather than manufacturing an input target.
func (m ProjectiveMatrix) Inverse() (ProjectiveMatrix, bool) {
	m = m.resolved()
	c := ProjectiveMatrix{m[4]*m[8] - m[5]*m[7], m[2]*m[7] - m[1]*m[8], m[1]*m[5] - m[2]*m[4], m[5]*m[6] - m[3]*m[8], m[0]*m[8] - m[2]*m[6], m[2]*m[3] - m[0]*m[5], m[3]*m[7] - m[4]*m[6], m[1]*m[6] - m[0]*m[7], m[0]*m[4] - m[1]*m[3]}
	det := m[0]*c[0] + m[1]*c[3] + m[2]*c[6]
	if !finite(det) || math.Abs(det) < 1e-12 {
		return ProjectiveMatrix{}, false
	}
	for i := range c {
		c[i] /= det
		if !finite(c[i]) {
			return ProjectiveMatrix{}, false
		}
	}
	return c, true
}

// Bounds clips the source rectangle at the projection plane before computing
// its screen enclosure. Hosts still intersect this with their viewport.
func (m ProjectiveMatrix) Bounds(b Rect) Rect {
	m = m.resolved()
	corners := [4][2]float64{{b.X, b.Y}, {b.X + b.W, b.Y}, {b.X + b.W, b.Y + b.H}, {b.X, b.Y + b.H}}
	var clipped [8][2]float64
	n := 0
	depth := func(p [2]float64) float64 { return m[6]*p[0] + m[7]*p[1] + m[8] }
	for i, p := range corners {
		q := corners[(i+1)%4]
		pw, qw := depth(p), depth(q)
		if pw >= projectionNear {
			clipped[n] = p
			n++
		}
		if (pw >= projectionNear) != (qw >= projectionNear) {
			t := (projectionNear - pw) / (qw - pw)
			clipped[n] = [2]float64{p[0] + (q[0]-p[0])*t, p[1] + (q[1]-p[1])*t}
			n++
		}
	}
	if n == 0 {
		return Rect{}
	}
	x0, y0, x1, y1 := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, p := range clipped[:n] {
		w := max(projectionNear, depth(p))
		x, y := (m[0]*p[0]+m[1]*p[1]+m[2])/w, (m[3]*p[0]+m[4]*p[1]+m[5])/w
		if !finite(x) || !finite(y) {
			return Rect{}
		}
		x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x), max(y1, y)
	}
	return Rect{X: x0, Y: y0, W: x1 - x0, H: y1 - y0}
}

// ProjectiveMatrix maps the widget's plane after scale, skew, X/Y rotation,
// Z rotation, perspective, and translation. Nested widgets flatten into their
// parent's plane; they do not participate in a global depth-sorted 3D scene.
func (t Transform) ProjectiveMatrix(b Rect) ProjectiveMatrix {
	sx, sy := t.scales()
	ox, oy := b.X+b.W*t.OriginX, b.Y+b.H*t.OriginY
	sxr, cxr := math.Sincos(t.RotationX)
	syr, cyr := math.Sincos(t.RotationY)
	sz, cz := math.Sincos(t.Rotation)
	// Initial columns after scale and skew, then Rx and Ry.
	ax, ay := sx, math.Tan(t.SkewY)*sx
	bx, by := math.Tan(t.SkewX)*sy, sy
	aX, aY, aZ := cyr*ax+syr*sxr*ay, cxr*ay, -syr*ax+cyr*sxr*ay
	bX, bY, bZ := cyr*bx+syr*sxr*by, cxr*by, -syr*bx+cyr*sxr*by
	aX, aY = cz*aX-sz*aY, sz*aX+cz*aY
	bX, bY = cz*bX-sz*bY, sz*bX+cz*bY
	p, q, w := 0., 0., 1.
	if t.Perspective > 0 {
		p, q, w = -aZ/t.Perspective, -bZ/t.Perspective, 1-t.Z/t.Perspective
	}
	tx, ty := ox+t.X, oy+t.Y
	return ProjectiveMatrix{aX + tx*p, bX + tx*q, tx*w - (aX+tx*p)*ox - (bX+tx*q)*oy, aY + ty*p, bY + ty*q, ty*w - (aY+ty*p)*ox - (bY+ty*q)*oy, p, q, w - p*ox - q*oy}
}

// UsesProjection reports additional planar or perspective transform operations.
func (t Transform) UsesProjection() bool {
	return t.SkewX != 0 || t.SkewY != 0 || t.RotationX != 0 || t.RotationY != 0 || t.Perspective != 0 || t.Z != 0
}

// BackfaceCulled reports a back-facing plane hidden by BackfaceHidden.
func (t Transform) BackfaceCulled() bool {
	facing := math.Cos(t.RotationX) * math.Cos(t.RotationY)
	if t.Perspective > 0 {
		facing *= 1 - t.Z/t.Perspective
	}
	return t.BackfaceHidden && facing <= 1e-12
}
