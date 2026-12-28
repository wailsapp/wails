// Package tabshape contains the rounded document-tab geometry shared by visual families.
package tabshape

import "math"

// Outline returns a clockwise slanted tab with independently rounded top and
// bottom corners. Degenerate bounds produce no polygon.
func Outline(x, y, width, height, slant, bottomRadius, topRadius float64) (points [][2]float64) {
	if width <= 0 || height <= 0 {
		return nil
	}
	slant = max(0, min(slant, width/2-.001))
	left, right, top, bottom := x, x+width, y, y+height
	bl, tl := [2]float64{left, bottom}, [2]float64{left + slant, top}
	tr, br := [2]float64{right - slant, top}, [2]float64{right, bottom}
	points = corner(points, br, bl, tl, bottomRadius)
	points = corner(points, bl, tl, tr, topRadius)
	points = corner(points, tl, tr, br, topRadius)
	return corner(points, tr, br, bl, bottomRadius)
}

func corner(points [][2]float64, previous, vertex, next [2]float64, radius float64) [][2]float64 {
	toward := func(to [2]float64) [2]float64 {
		dx, dy := to[0]-vertex[0], to[1]-vertex[1]
		length := math.Hypot(dx, dy)
		if length == 0 {
			return vertex
		}
		distance := min(max(0, radius), length*.45)
		return [2]float64{vertex[0] + dx/length*distance, vertex[1] + dy/length*distance}
	}
	a, c := toward(previous), toward(next)
	const steps = 10
	for i := 0; i <= steps; i++ {
		s := float64(i) / steps
		u := 1 - s
		points = append(points, [2]float64{u*u*a[0] + 2*u*s*vertex[0] + s*s*c[0], u*u*a[1] + 2*u*s*vertex[1] + s*s*c[1]})
	}
	return points
}
