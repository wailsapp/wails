package gpudraw

import (
	"fmt"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"image/color"
	"testing"
)

// These benchmarks isolate CPU geometry submission using the context-free
// Backend fixture from backend_test.go. Coordinates are prepared before timing;
// buffer capacity is warmed as it is between frames. No GPU draw, upload, or
// synchronisation is included; native frame benchmarks measure those costs.
func BenchmarkMotionDiscBatch(b *testing.B) {
	for _, count := range []int{3000, 12000, 16384} {
		b.Run(fmt.Sprintf("n%d", count), func(b *testing.B) {
			backend := &Backend{scale: 2, shared: &resources{}}
			discs := make([]fluidui.Rect, count)
			for i := range discs {
				discs[i] = fluidui.Rect{X: float64(i % 120), Y: float64(i / 120), W: 2, H: 2}
			}
			benchmarkMotionSubmission(b, backend, count, func() {
				for _, disc := range discs {
					backend.Fill(disc, 1, color.NRGBA{R: 255, A: 128})
				}
			})
		})
	}
}

func BenchmarkMotionTrailBatch(b *testing.B) {
	// One three-point trail per five particles at the ordinary main and max counts.
	for _, count := range []int{360, 820} {
		b.Run(fmt.Sprintf("n%d", count), func(b *testing.B) {
			backend := &Backend{scale: 2, shared: &resources{}}
			trails := make([][3][2]float64, count)
			for i := range trails {
				x, y := float64(i%120), float64(i/120)
				trails[i] = [3][2]float64{{x, y}, {x + 3, y + 1}, {x + 5, y + 4}}
			}
			benchmarkMotionSubmission(b, backend, count, func() {
				for _, trail := range trails {
					backend.Line(trail[:], .8, color.NRGBA{R: 34, G: 156, B: 180, A: 50})
				}
			})
		})
	}
}

func BenchmarkMotionRibbonBatch(b *testing.B) {
	// The 1,800-particle helix emits 150 translucent ribbon quads.
	const count = 150
	backend := &Backend{scale: 2, shared: &resources{}}
	ribbons := make([][4][2]float64, count)
	for i := range ribbons {
		x, y := float64(i%30)*5, float64(i/30)*5
		ribbons[i] = [4][2]float64{{x, y}, {x + 4, y + 1}, {x + 3, y + 4}, {x, y + 3}}
	}
	benchmarkMotionSubmission(b, backend, count, func() {
		for _, ribbon := range ribbons {
			backend.Polygon(ribbon[:], color.NRGBA{R: 100, G: 180, B: 255, A: 50})
		}
	})
}

func benchmarkMotionSubmission(b *testing.B, backend *Backend, count int, submit func()) {
	b.Helper()
	submit()
	if backend.Stats().Primitives != uint64(count) || backend.Stats().DrawCalls != 0 {
		b.Fatalf("workload must remain one unflushed geometry batch: %+v", backend.Stats())
	}
	b.ReportAllocs()
	for b.Loop() {
		backend.vertices = backend.vertices[:0]
		backend.indices = backend.indices[:0]
		backend.shared.stats = Stats{}
		submit()
	}
	b.ReportMetric(float64(count), "primitives/op")
}
