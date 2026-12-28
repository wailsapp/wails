package gpudraw

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
	"math"
	"reflect"
	"testing"
)

func polygonClipShapes() map[string][][2]float64 {
	return map[string][][2]float64{
		"triangle": {{20, 210}, {70, 215}, {35, 250}},
		"concave":  {{20, 210}, {80, 210}, {80, 225}, {40, 225}, {40, 250}, {20, 250}},
		"sharp":    {{20, 210}, {80, 210.001}, {20, 212}},
		"knob":     polygonClipArc(50, 230, 24, .73),
	}
}

func polygonClipArc(x, y, radius, fraction float64) [][2]float64 {
	const steps = 64
	points := make([][2]float64, 0, 2*(steps+1))
	for i := 0; i <= steps; i++ {
		angle := (.75 + float64(i)/steps*1.5*fraction) * math.Pi
		points = append(points, [2]float64{x + radius*math.Cos(angle), y + radius*math.Sin(angle)})
	}
	for i := steps; i >= 0; i-- {
		angle := (.75 + float64(i)/steps*1.5*fraction) * math.Pi
		points = append(points, [2]float64{x + (radius-2)*math.Cos(angle), y + (radius-2)*math.Sin(angle)})
	}
	return points
}

func recordClipPolygon(points [][2]float64, scale float64, clips []clip) (*Backend, Recording) {
	b := &Backend{scale: scale, width: 400, height: 300, clips: clips, shared: &resources{}}
	var recording Recording
	b.Record(&recording, true)
	b.Polygon(points, color.NRGBA{R: 90, G: 120, B: 200, A: 160})
	b.StopRecording()
	return b, recording
}

func TestClippedPolygonPreservesExactFringeRecording(t *testing.T) {
	for name, points := range polygonClipShapes() {
		for _, scale := range []float64{1, 1.25, 2} {
			t.Run(fmt.Sprintf("%s/%gx", name, scale), func(t *testing.T) {
				_, reference := recordClipPolygon(points, scale, nil)
				b, recording := recordClipPolygon(points, scale, []clip{{box: fluidui.Rect{W: 100 * scale, H: 100 * scale}}})
				got, want := recording.Entries[0], reference.Entries[0]
				if want.Raw == ([4]float32{}) || got.Raw != want.Raw || got.Ink != ([4]float32{}) {
					t.Fatalf("clipped path lost exact fringe extent: got=%v/%v want raw=%v", got.Raw, got.Ink, want.Raw)
				}
				if got.Hash != want.Hash || !reflect.DeepEqual(recording.points, reference.points) {
					t.Fatal("clipping changed recorded arguments")
				}
				if b.Stats().Primitives != 0 {
					t.Fatal("fully clipped polygon submitted geometry")
				}
			})
		}
	}
}

func TestPolygonClipKeepsUnknownClipsAndFringe(t *testing.T) {
	for _, tc := range []struct {
		name   string
		clip   clip
		points [][2]float64
	}{
		{"outside", clip{box: fluidui.Rect{W: 100, H: 100}, outside: true}, polygonClipShapes()["concave"]},
		{"transformed", clip{box: fluidui.Rect{W: 100, H: 100}, inverse: [6]float64{1, 0, 0, 1, 0, -200}}, polygonClipShapes()["concave"]},
		{"projected", clip{box: fluidui.Rect{W: 100, H: 100}, projectiveInverse: fluidui.ProjectiveMatrix{1, 0, 0, 0, 1, -200, 0, 0, 1}}, polygonClipShapes()["concave"]},
		{"fringe", clip{box: fluidui.Rect{W: 100, H: 100}}, [][2]float64{{100.25, 10}, {120, 10}, {120, 30}}},
		{"float32 fringe", clip{box: fluidui.Rect{X: 1e7, W: 100, H: 100}}, [][2]float64{{1e7 + 100.5, 10}, {1e7 + 120, 10}, {1e7 + 120, 30}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b, _ := recordClipPolygon(tc.points, 1, []clip{tc.clip})
			if b.Stats().Primitives != 1 {
				t.Fatal("polygon rejected a potentially visible fringe or unknown clip")
			}
		})
	}
}

func TestPolygonClipDoesNotOmitPortalCallbacks(t *testing.T) {
	b := &Backend{scale: 1, width: 400, height: 300, shared: &resources{}, dry: true}
	calls := 0
	b.Clip(fluidui.Rect{W: 100, H: 100}, 0, func() {
		calls++
		b.Polygon(polygonClipShapes()["concave"], color.White)
		b.Portal(func() {
			calls++
			b.Polygon(polygonClipShapes()["concave"], color.White)
		})
	})
	if calls != 2 || b.Stats().Primitives != 1 {
		t.Fatalf("callback/portal changed: calls=%d primitives=%d", calls, b.Stats().Primitives)
	}
}

func TestPolygonClipKeepsMalformedArgumentsEmpty(t *testing.T) {
	for _, points := range [][][2]float64{
		nil,
		{{20, 210}, {30, 220}},
		{{20, 210}, {30, math.NaN()}, {40, 230}},
		{{20, 210}, {math.Inf(1), 220}, {40, 230}},
	} {
		b, recording := recordClipPolygon(points, 1, []clip{{box: fluidui.Rect{W: 100, H: 100}}})
		entry := recording.Entries[0]
		if entry.Raw != ([4]float32{}) || entry.Ink != ([4]float32{}) || b.Stats().Primitives != 0 {
			t.Fatal("malformed polygon changed its original empty drawing")
		}
	}
}

func TestClippedInvalidPolygonRevealKeepsReuseCheck(t *testing.T) {
	for _, points := range [][][2]float64{
		{{20, 210}, {30, 220}, {40, 230}, {50, 240}},
		{{20, 210}, {20, 210}, {20, 210}, {20, 210}},
	} {
		b, recording := recordClipPolygon(points, 1, []clip{{box: fluidui.Rect{W: 100, H: 100}}})
		b.frames.prev = recording
		var revealed Recording
		if !b.copyRange(&revealed, reuseRange{from: 0, to: 1}, [2]float64{0, -200}, false) {
			t.Fatal("integer-coordinate retained polygon was not movable")
		}
		shifted := make([][2]float64, len(points))
		for i, point := range points {
			shifted[i] = [2]float64{point[0], point[1] - 200}
		}
		_, fresh := recordClipPolygon(shifted, 1, b.clips)
		if difference := sameEntries(&fresh, 0, 1, &revealed, 0); difference != "" {
			t.Fatal(difference)
		}
		if revealed.Entries[0].Raw != ([4]float32{}) || revealed.Entries[0].Ink != ([4]float32{}) {
			t.Fatal("invalid revealed path advertised painted ink")
		}
	}
}

func BenchmarkRecordedPolygonPreparation(b *testing.B) {
	for _, visibility := range []string{"unclipped", "visible-clip", "clipped"} {
		b.Run(visibility, func(b *testing.B) {
			backend := &Backend{scale: 1, width: 400, height: 300, shared: &resources{}}
			switch visibility {
			case "visible-clip":
				backend.clips = []clip{{box: fluidui.Rect{W: 100, H: 300}}}
			case "clipped":
				backend.clips = []clip{{box: fluidui.Rect{W: 100, H: 100}}}
			}
			points := polygonClipShapes()["knob"]
			var recording Recording
			ink := color.NRGBA{R: 90, G: 120, B: 200, A: 160}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				backend.Record(&recording, true)
				backend.Polygon(points, ink)
				backend.StopRecording()
			}
		})
	}
}
