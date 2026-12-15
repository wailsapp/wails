package fluidui

import (
	"math"
	"reflect"
	"testing"
)

func TestMotionFieldFiniteBoundedGeometry(t *testing.T) {
	settings := []MotionField{
		{},
		{Time: math.NaN(), Spread: math.Inf(1), Twist: math.Inf(-1), Rotation: math.NaN(), Tilt: math.Inf(1), Count: -100},
		{Time: math.MaxFloat64, Spread: math.MaxFloat64, Twist: -math.MaxFloat64, Rotation: math.MaxFloat64, Tilt: -math.MaxFloat64, Count: 1000000, Trails: true},
		{Time: -1e12, Spread: .3, Twist: 3, Rotation: -12345, Tilt: math.Pi / 2, Count: 64, Trails: true},
	}
	for _, shape := range []string{"helix", "orbit", "wave", "wails"} {
		limit := 4096
		if shape == "wails" {
			limit = 16384
		}
		for _, f := range settings {
			f.Shape = shape
			requested := f.Count
			f = f.normalized()
			if f.Shape != shape {
				t.Fatalf("normalization changed study %s to %s", shape, f.Shape)
			}
			if requested > limit && f.Count != limit {
				t.Fatalf("%s particle cap=%d, want %d", shape, f.Count, limit)
			}
			b := Rect{20, 30, 700, 500}
			points := motionGeometry(b, f)
			if len(points) != f.Count || len(points) > limit || len(points) < 64 {
				t.Fatalf("unbounded count %d", len(points))
			}
			last := math.Inf(-1)
			for _, p := range points {
				for _, value := range []float64{p.point[0], p.point[1], p.previous[0], p.previous[1], p.trail[0], p.trail[1], p.trailEnd[0], p.trailEnd[1], p.depth, p.radius, p.heat, p.pulse} {
					if !finite(value) || math.Abs(value) > 10000 {
						t.Fatalf("%s generated invalid geometry %+v", shape, p)
					}
				}
				if p.depth < last || p.radius <= 0 || p.radius > 3 || p.heat < 0 || p.heat > 1 {
					t.Fatalf("%s invalid depth/radius/color %+v", shape, p)
				}
				last = p.depth
				for _, corner := range p.surface {
					if !finite(corner[0]) || !finite(corner[1]) || math.Abs(corner[0]) > 10000 || math.Abs(corner[1]) > 10000 {
						t.Fatalf("%s generated invalid ribbon corner %v", shape, corner)
					}
				}
			}
		}
	}
}

func TestMotionFieldDeterminismAndTwentySecondLoop(t *testing.T) {
	b := Rect{W: 700, H: 500}
	for _, shape := range []string{"helix", "orbit", "wave", "wails"} {
		f := MotionField{Shape: shape, Time: 2.125, Spread: 1.3, Twist: 1.43, Rotation: .7, Tilt: .2, Trails: true}.normalized()
		first := motionGeometry(b, f)
		if !reflect.DeepEqual(first, motionGeometry(b, f)) {
			t.Fatalf("%s changed at the same timestamp", shape)
		}
		f.Time += 20
		if !reflect.DeepEqual(first, motionGeometry(b, f.normalized())) {
			t.Fatalf("%s did not loop at20s", shape)
		}
		f.Time += .5
		if reflect.DeepEqual(first, motionGeometry(b, f.normalized())) {
			t.Fatalf("%s has no temporal motion", shape)
		}
	}
}

func TestMotionFieldTrailsFollowHistoricalPosition(t *testing.T) {
	b := Rect{W: 700, H: 500}
	for _, shape := range []string{"helix", "orbit", "wave", "wails"} {
		f := MotionField{Shape: shape, Time: .1, Trails: true}.normalized()
		points := motionGeometry(b, f)
		rows := (f.Count + 11) / 12
		moving := false
		for _, p := range points {
			if p.index%5 != 0 {
				continue
			}
			want, _ := motionProject(b, f, motionPosition(f, p.index/12, p.index%12, rows, f.Time-.44))
			if p.trailEnd != want {
				t.Fatalf("%s trail is not the historical particle location", shape)
			}
			moving = moving || p.trailEnd != p.point
		}
		if !moving {
			t.Fatalf("%s trails have zero displacement", shape)
		}
	}
}

func TestMotionFieldShapesAreDistinct(t *testing.T) {
	b := Rect{W: 700, H: 500}
	var last []motionParticle
	for _, shape := range []string{"helix", "orbit", "wave", "wails"} {
		points := motionGeometry(b, MotionField{Shape: shape, Time: 2}.normalized())
		if reflect.DeepEqual(last, points) {
			t.Fatal("shape selection did not change geometry")
		}
		last = points
	}
}

func TestMotionFieldControlsChangeProjectedSculpture(t *testing.T) {
	b := Rect{W: 700, H: 500}
	for _, shape := range []string{"helix", "orbit", "wave", "wails"} {
		base := MotionField{Shape: shape, Time: 2}.normalized()
		original := motionGeometry(b, base)
		byIndex := make(map[int][2]float64, len(original))
		for _, p := range original {
			byIndex[p.index] = p.point
		}
		for _, control := range []string{"spread", "twist", "rotation", "tilt"} {
			changed := base
			switch control {
			case "spread":
				changed.Spread = 1.7
			case "twist":
				changed.Twist = 2.3
			case "rotation":
				changed.Rotation = .8
			case "tilt":
				changed.Tilt = .6
			}
			var displacement float64
			for _, p := range motionGeometry(b, changed) {
				previous := byIndex[p.index]
				displacement += math.Hypot(p.point[0]-previous[0], p.point[1]-previous[1])
			}
			if displacement/float64(base.Count) < 1 {
				t.Fatalf("%s/%s has less than one pixel average effect", shape, control)
			}
		}
	}
}

func TestMotionFieldRejectsInvalidBounds(t *testing.T) {
	for _, b := range []Rect{{}, {W: -1, H: 10}, {W: 10, H: math.NaN()}, {X: math.Inf(1), W: 10, H: 10}, {W: math.MaxFloat64, H: 10}} {
		if validRenderBounds(b) {
			t.Fatalf("accepted invalid bounds %+v", b)
		}
		// Invalid bounds return before touching any native renderer state.
		(&Renderer{}).MotionField(b, MotionField{})
	}
}

func BenchmarkMotionFieldGeometry(b *testing.B) {
	f := MotionField{Count: 1800, Time: 2, Trails: true}.normalized()
	box := Rect{W: 700, H: 500}
	b.ReportAllocs()
	for b.Loop() {
		_ = motionGeometry(box, f)
	}
}
