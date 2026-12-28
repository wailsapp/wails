package fluidui

import (
	"math"
	"testing"
)

func TestMotionFlagPinnedEdgeAndPeriodicSurface(t *testing.T) {
	for _, spread := range []float64{.3, 1, 1.8} {
		for _, twist := range []float64{.2, 1.43, 3} {
			f := MotionField{Shape: "wails", Spread: spread, Twist: twist}.normalized()
			for _, seconds := range []float64{0, 2.125, 7.5, 15, 19.75} {
				for _, y := range []float64{-1, -.5, 0, .5, 1} {
					if p := motionFlagPosition(f, -1, y, seconds); p != (motionVector{-1, y, 0}) {
						t.Fatalf("left edge moved: %+v", p)
					}
					for _, x := range []float64{-1, -.6, 0, .4, 1} {
						p := motionFlagPosition(f, x, y, seconds)
						if p != motionFlagPosition(f, x, y, seconds+20) {
							t.Fatalf("flag does not loop exactly at (%v,%v), t=%v", x, y, seconds)
						}
						if !finite(p.x) || !finite(p.y) || !finite(p.z) || math.Abs(p.x) > 1 || math.Abs(p.y) > 1.18 || math.Abs(p.z) > .532 {
							t.Fatalf("flag escaped bounded plane: %+v", p)
						}
					}
				}
			}
		}
	}
}

func TestMotionFlagNeighboringPointsStayCoherent(t *testing.T) {
	f := MotionField{Shape: "wails", Spread: 1.8, Twist: 3}.normalized()
	const step = .001
	for _, seconds := range []float64{0, 2.5, 7, 10, 17.5} {
		for row := range 21 {
			y := float64(row)/10 - 1
			for column := range 20 {
				x := float64(column)/10 - 1
				p := motionFlagPosition(f, x, y, seconds)
				for _, neighbor := range [][2]float64{{x + step, y}, {x, y + step}} {
					q := motionFlagPosition(f, neighbor[0], neighbor[1], seconds)
					distance := math.Sqrt((q.x-p.x)*(q.x-p.x) + (q.y-p.y)*(q.y-p.y) + (q.z-p.z)*(q.z-p.z))
					if distance > step*5 {
						t.Fatalf("neighboring cloth points separated at (%v,%v), t=%v: %v", x, y, seconds, distance)
					}
				}
			}
		}
	}
}

func TestMotionLogoSamplesRemainAttachedToFlag(t *testing.T) {
	f := MotionField{Shape: "wails", Spread: 1.3, Twist: 1.43, Count: 1800}.normalized()
	for _, seconds := range []float64{0, 4, 10, 17} {
		for index := range f.Count {
			sample := motionLogoPoint(index, f.Count)
			if got, want := motionWailsPosition(f, index, seconds), motionFlagPosition(f, sample.x, sample.y, seconds); got != want {
				t.Fatalf("logo sample %d detached from flag at t=%v", index, seconds)
			}
		}
	}
}
