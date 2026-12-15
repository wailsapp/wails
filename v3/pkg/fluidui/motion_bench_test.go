package fluidui

import (
	"fmt"
	"runtime"
	"testing"
)

// BenchmarkMotionGeometryAdvancing measures normalization, projection, trails,
// and depth ordering at 60 Hz. Preview and main-study counts stay explicit so
// results remain comparable if the application defaults change.
func BenchmarkMotionGeometryAdvancing(b *testing.B) {
	studies := []struct {
		shape string
		count int
	}{
		{"helix", 260}, {"helix", 1800},
		{"orbit", 260}, {"orbit", 1800},
		{"wave", 260}, {"wave", 1800},
		{"wails", 3000}, {"wails", 12000}, {"wails", 16384},
	}
	for _, study := range studies {
		for _, trails := range []bool{false, true} {
			b.Run(fmt.Sprintf("%s/n%d/trails=%t", study.shape, study.count, trails), func(b *testing.B) {
				field := MotionField{Shape: study.shape, Count: study.count, Time: 19.75, Spread: 1, Twist: 1, Trails: trails}
				if field.normalized().Count != study.count {
					b.Fatal("benchmark particle count was clamped")
				}
				box := Rect{W: 700, H: 500}
				frame := 0
				// Warm the study; measured frames still regenerate geometry.
				particles := motionGeometry(box, field.normalized())
				b.ReportAllocs()
				for b.Loop() {
					// Start near the seam and cross 20 seconds after 15 frames.
					// Repeat the same 1,200-frame workload without time drift.
					field.Time = 19.75 + float64(frame%1200)/60
					particles = motionGeometry(box, field.normalized())
					frame++
				}
				b.ReportMetric(float64(study.count), "particles/op")
				runtime.KeepAlive(particles)
			})
		}
	}
}

// BenchmarkMotionGPUOrder isolates the remaining CPU work for a dense GPU flag:
// current depth and translucent draw ordering, with cached immutable samples.
func BenchmarkMotionGPUOrder(b *testing.B) {
	field := MotionField{Shape: "wails", Count: 12000, Time: 19.75}.normalized()
	var cache motionGPUCache
	cache.prepareFrame(field)
	frame := 0
	b.ReportAllocs()
	for b.Loop() {
		field.Time = 19.75 + float64(frame%1200)/60
		cache.prepareFrame(field.normalized())
		frame++
	}
	b.ReportMetric(float64(field.Count), "particles/op")
	runtime.KeepAlive(cache)
}

// BenchmarkMotionGPUOrderStrategies compares previous-frame sorting with an
// ascending permutation on identical playback, seek, and camera workloads.
func BenchmarkMotionGPUOrderStrategies(b *testing.B) {
	for _, scenario := range []string{"sequential", "seek", "camera"} {
		for _, strategy := range []string{"ascending", "temporal"} {
			b.Run(scenario+"/"+strategy, func(b *testing.B) {
				var cache motionGPUCache
				cache.prepareFrame(motionOrderFrame(0, scenario, 12000))
				frame := 0
				b.ReportAllocs()
				for b.Loop() {
					if strategy == "ascending" {
						for i := range cache.order {
							cache.order[i] = uint32(i)
						}
					}
					cache.prepareFrame(motionOrderFrame(frame, scenario, 12000))
					frame++
				}
				b.ReportMetric(12000, "particles/op")
				runtime.KeepAlive(cache)
			})
		}
	}
}
