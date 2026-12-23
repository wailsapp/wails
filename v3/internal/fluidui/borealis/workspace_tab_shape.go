package borealis

import (
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"math"
)

// workspaceTabOutline runs from the left foot, around the rounded top, to the
// right foot. Filling closes the bottom; stroking preserves the open join to
// the document surface. The feet curve inward instead of slanting the sides.
func workspaceTabOutline(b fluidui.Rect) [][2]float64 { return tabOutline(b, false) }

// tabOutline is that, and a leading tab has no left foot: it rises from the strip's edge
// with the same corner as the panel it starts.
func tabOutline(b fluidui.Rect, leads bool) [][2]float64 {
	if b.W <= 0 || b.H <= 0 || math.IsNaN(b.X+b.Y+b.W+b.H) || math.IsInf(b.X+b.Y+b.W+b.H, 0) {
		return nil
	}
	left, top, right, bottom := b.X, b.Y, b.X+b.W, b.Y+b.H
	foot := min(6, b.W*.2, b.H*.25)
	radius := min(8, b.W*.2, b.H*.45)
	const kappa = .5522847498307936
	points := make([][2]float64, 1, 35)
	points[0] = [2]float64{left, bottom}
	curve := func(c1, c2, end [2]float64) {
		start := points[len(points)-1]
		const steps = 8
		for i := 1; i <= steps; i++ {
			t := float64(i) / steps
			u := 1 - t
			points = append(points, [2]float64{
				u*u*u*start[0] + 3*u*u*t*c1[0] + 3*u*t*t*c2[0] + t*t*t*end[0],
				u*u*u*start[1] + 3*u*u*t*c1[1] + 3*u*t*t*c2[1] + t*t*t*end[1],
			})
		}
	}
	shoulder := left + foot
	if leads {
		shoulder = left
	} else {
		curve([2]float64{left + foot*kappa, bottom}, [2]float64{left + foot, bottom - foot*(1-kappa)}, [2]float64{left + foot, bottom - foot})
	}
	points = append(points, [2]float64{shoulder, top + radius})
	curve([2]float64{shoulder, top + radius*(1-kappa)}, [2]float64{shoulder + radius*(1-kappa), top}, [2]float64{shoulder + radius, top})
	points = append(points, [2]float64{right - foot - radius, top})
	curve([2]float64{right - foot - radius*(1-kappa), top}, [2]float64{right - foot, top + radius*(1-kappa)}, [2]float64{right - foot, top + radius})
	points = append(points, [2]float64{right - foot, bottom - foot})
	curve([2]float64{right - foot, bottom - foot*(1-kappa)}, [2]float64{right - foot*kappa, bottom}, [2]float64{right, bottom})
	return points
}
