package fluidui

import (
	"image/color"
	"math"
	"testing"
)

type lineRecordingGPU struct {
	recordingGPU
	segments [][2][2]float64
}

func (g *lineRecordingGPU) Line(points [][2]float64, width float64, c color.Color) {
	g.recordingGPU.Line(points, width, c)
	if len(points) >= 2 {
		g.segments = append(g.segments, [2][2]float64{points[0], points[len(points)-1]})
	}
}

func TestStrokeDashedNegativeOffsetStaysWithinLine(t *testing.T) {
	run := func(offset float64) [][2][2]float64 {
		t.Helper()
		backend := &lineRecordingGPU{
			recordingGPU: recordingGPU{width: 80, height: 16, scale: 1, opacity: 1},
		}
		r, err := newGPURenderer(80, 16, 1, NeutralLight(), backend)
		if err != nil {
			t.Fatal(err)
		}
		defer r.Close()

		r.StrokeDashed([][2]float64{{40, 4.5}, {80, 4.5}}, 1, color.NRGBA{A: 255}, []float64{6, 4}, offset)
		return backend.segments
	}

	assertSegmentsEqual := func(t *testing.T, labelA string, a [][2][2]float64, labelB string, b [][2][2]float64) {
		t.Helper()
		if len(a) != len(b) {
			t.Fatalf("%s produced %d segments, %s produced %d", labelA, len(a), labelB, len(b))
		}
		for i := range a {
			for p := range 2 {
				for c := range 2 {
					if math.Abs(a[i][p][c]-b[i][p][c]) > 1e-6 {
						t.Fatalf("segment %d mismatch between %s (%v) and %s (%v)", i, labelA, a[i], labelB, b[i])
					}
				}
			}
		}
	}

	for _, offset := range []float64{0, -5, -10, -12, -25, -40, 5, 25} {
		segs := run(offset)
		if len(segs) == 0 {
			t.Fatalf("offset %g produced no dash segments", offset)
		}
		for _, seg := range segs {
			if seg[0][0] < 40-1e-6 || seg[1][0] > 80+1e-6 || seg[0][0] > seg[1][0]+1e-6 {
				t.Fatalf("offset %g drew outside [40, 80]: %v", offset, seg)
			}
		}
	}

	// Offsets separated by whole multiples of the 10px cycle must render identically.
	assertSegmentsEqual(t, "offset -5", run(-5), "offset -25", run(-25))
	assertSegmentsEqual(t, "offset 0", run(0), "offset -10", run(-10))
	assertSegmentsEqual(t, "offset 0", run(0), "offset -40", run(-40))
	assertSegmentsEqual(t, "offset 5", run(5), "offset 25", run(25))
}
