package fluidui

import (
	"fmt"
	"math"
	"reflect"
	"slices"
	"testing"
)

func TestMotionGPUOrderMatchesReference(t *testing.T) {
	settings := []MotionField{
		{Time: 2.125, Trails: true},
		{Time: 19.99}, {Time: 20}, {Time: 20.01},
		{Time: -.25, Spread: .3, Twist: 3, Rotation: .7, Tilt: -.2},
		{Time: 39.75, Spread: 1.8, Twist: .2, Rotation: math.Pi, Tilt: math.Pi / 2},
		{Time: math.Inf(1), Spread: math.NaN(), Twist: -99, Rotation: 1e9, Tilt: 2},
	}
	for _, count := range []int{64, 3000, 12000, 16384} {
		t.Run(fmt.Sprintf("n%d", count), func(t *testing.T) {
			var cache motionGPUCache
			for _, field := range settings {
				field.Shape, field.Count = "wails", count
				field = field.normalized()
				cache.prepareFrame(field)
				want := motionGeometry(Rect{X: 20, Y: 30, W: 700, H: 500}, field)
				for i, particle := range want {
					if cache.order[i] != uint32(particle.index) || cache.depths[particle.index] != particle.depth {
						t.Fatalf("field %+v: order/depth differs at %d: index %d want %d, depth %.17g want %.17g", field, i, cache.order[i], particle.index, cache.depths[particle.index], particle.depth)
					}
					point := motionLogoPoint(particle.index, count)
					if cache.samples[particle.index] != (MotionSample{X: point.x, Y: point.y, Color: particle.color}) {
						t.Fatalf("sample %d changed source position or color", particle.index)
					}
				}
			}
		})
	}
}

func TestMotionGPUOrderBreaksDepthTiesBySampleIndex(t *testing.T) {
	field := MotionField{Shape: "wails", Count: 64}.normalized()
	var cache motionGPUCache
	cache.prepareFrame(field)
	particles := make([]motionParticle, field.Count)
	for i := range cache.samples {
		// Points on the anchored left edge have exactly equal depth at zero yaw/tilt.
		cache.samples[i] = MotionSample{X: -1, Y: float64(i) / 64}
		position := motionFlagPosition(field, cache.samples[i].X, cache.samples[i].Y, field.Time)
		_, depth := motionProject(Rect{W: 700, H: 500}, field, position)
		particles[field.Count-1-i] = motionParticle{index: i, depth: depth}
	}
	sortMotionParticles(particles)
	cache.prepareFrame(field)
	for i, particle := range particles {
		if cache.depths[i] != 0 || cache.order[i] != uint32(particle.index) || particle.index != i {
			t.Fatalf("equal-depth particle %d lost index ordering: got %d reference %d", i, cache.order[i], particle.index)
		}
	}
}

func TestMotionGPUCacheReusesStorageAndKeepsSamplesImmutable(t *testing.T) {
	field := MotionField{Shape: "wails", Count: 3000}.normalized()
	var cache motionGPUCache
	cache.prepareFrame(field)
	samples, depths, order := cache.samples, cache.depths, cache.order
	wantSamples := slices.Clone(samples)
	field.Time, field.Rotation, field.Tilt = 12, .7, -.2
	cache.prepareFrame(field)
	if &cache.samples[0] != &samples[0] || &cache.depths[0] != &depths[0] || &cache.order[0] != &order[0] {
		t.Fatal("advancing a frame replaced cached buffers")
	}
	if !reflect.DeepEqual(cache.samples, wantSamples) {
		t.Fatal("advancing a frame changed static samples")
	}
	field.Count = 64
	cache.prepareFrame(field)
	if len(cache.samples) != 64 || &cache.samples[0] == &samples[0] || !reflect.DeepEqual(samples, wantSamples) {
		t.Fatal("density change mutated sample storage retained by the backend")
	}
	if &cache.depths[0] != &depths[0] || &cache.order[0] != &order[0] {
		t.Fatal("density decrease discarded reusable ordering buffers")
	}
}

// motionOrderFrame keeps correctness and comparative benchmarks on the same
// inputs: ordinary playback crossing the loop seam, seeks, and camera changes.
func motionOrderFrame(frame int, scenario string, count int) MotionField {
	field := MotionField{Shape: "wails", Count: count, Time: 19.75 + float64(frame%1200)/60}
	switch scenario {
	case "seek":
		times := [...]float64{19.99, 0, 15.1, -.25, 20.01, 7.3, 19.75, 3.9}
		field.Time = times[frame%len(times)]
	case "camera":
		field.Rotation = float64((frame*17)%41-20) * math.Pi / 20
		field.Tilt = float64((frame*7)%13-6) * math.Pi / 12
		field.Spread = .3 + float64(frame%8)*.2
		field.Twist = .2 + float64(frame%7)*.4
	}
	return field.normalized()
}

func TestMotionGPUOrderTemporalMatchesAscending(t *testing.T) {
	for _, scenario := range []string{"sequential", "seek", "camera"} {
		t.Run(scenario, func(t *testing.T) {
			var temporal, ascending motionGPUCache
			// Count changes exercise both growing and reusing smaller buffers.
			for _, count := range []int{64, 12000, 3000, 16384, 64} {
				for frame := 0; frame < 40; frame++ {
					field := motionOrderFrame(frame, scenario, count)
					for i := range ascending.order {
						ascending.order[i] = uint32(i)
					}
					ascending.prepareFrame(field)
					temporal.prepareFrame(field)
					if !slices.Equal(temporal.order, ascending.order) || !slices.Equal(temporal.depths, ascending.depths) {
						t.Fatalf("count %d frame %d: temporal order differs from ascending baseline", count, frame)
					}
				}
			}
		})
	}
}

type recordingMotionGPU struct {
	*recordingGPU
	accept                        bool
	calls, priorFills, priorLines int
	bounds                        Rect
	field                         MotionField
	samples                       []MotionSample
	order                         []uint32
	activeClips                   []Rect
}

func (g *recordingMotionGPU) DrawMotionParticles(bounds Rect, field MotionField, samples []MotionSample, order []uint32) bool {
	g.calls++
	g.bounds, g.field, g.samples, g.order = bounds, field, samples, order
	g.priorFills, g.priorLines = g.fills, g.lines
	g.activeClips = slices.Clone(g.clips)
	return g.accept
}

func TestMotionGPUDispatchPreservesBackdropClipAndFallback(t *testing.T) {
	for _, test := range []struct {
		name, shape string
		accept      bool
	}{
		{"accepted", "wails", true},
		{"declined", "wails", false},
		{"unsupported-study", "helix", true},
	} {
		t.Run(test.name, func(t *testing.T) {
			base, reference := gpuRoutingRenderer(t, 800, 600, 1, NeutralDark())
			backend := &recordingMotionGPU{recordingGPU: &recordingGPU{}, accept: test.accept}
			r, err := newGPURenderer(800, 600, 1, NeutralDark(), backend)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(r.Close)
			bounds := Rect{X: 20, Y: 30, W: 700, H: 500}
			field := MotionField{Shape: test.shape, Count: 64, Time: 20.5, Spread: -1, Tilt: 2, Rotation: 7, Trails: true, Grid: true}
			base.MotionField(bounds, field)
			r.MotionField(bounds, field)
			if test.shape == "wails" {
				if backend.calls != 1 || backend.bounds != bounds || backend.field != field.normalized() || len(backend.samples) != 64 || len(backend.order) != 64 {
					t.Fatal("optional backend did not receive the normalized particle batch")
				}
				if !reflect.DeepEqual(backend.activeClips, []Rect{bounds}) || backend.priorFills != 1 || backend.priorLines != 30 {
					t.Fatal("particle dispatch lost its clip or preceded the background/grid/registration marks")
				}
			} else if backend.calls != 0 {
				t.Fatal("unsupported study reached the Wails GPU path")
			}
			if test.shape == "wails" && test.accept {
				if backend.fills != 1 || backend.lines != 30 || backend.polygons != 0 {
					t.Fatal("accepted GPU draw also submitted fallback geometry")
				}
			} else if backend.fills != reference.fills || backend.lines != reference.lines || backend.polygons != reference.polygons || backend.geometryHash != reference.geometryHash {
				t.Fatal("optional dispatch changed the portable fallback output")
			}
			if len(backend.clips) != 0 {
				t.Fatal("particle draw leaked its clip")
			}
			r.Close()
			if r.motionGPU.samples != nil || r.motionGPU.depths != nil || r.motionGPU.order != nil {
				t.Fatal("closing the renderer retained particle storage")
			}
		})
	}
}
