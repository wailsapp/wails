package gpudraw

import (
	"math"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/internal/fluidui/paintcolor"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

type motionSpan struct{ first, end uint32 }

type motionBatch struct {
	samples  []fluidui.MotionSample
	trails   bool
	vertices []gpu.Vertex
	spans    []motionSpan
	indices  []uint32
}

func newMotionBatch(samples []fluidui.MotionSample, trails bool) *motionBatch {
	batch := &motionBatch{samples: samples, trails: trails, spans: make([]motionSpan, len(samples))}
	step := max(1, len(samples)/1800)
	for index, sample := range samples {
		first := uint32(len(batch.vertices))
		if trails && index%(5*step) == 0 {
			batch.appendQuad(index, sample, 2)
		}
		if index%(4*step) == 0 {
			batch.appendQuad(index, sample, 1)
		}
		batch.appendQuad(index, sample, 0)
		batch.spans[index] = motionSpan{first, uint32(len(batch.vertices))}
	}
	batch.indices = make([]uint32, 0, len(batch.vertices)/4*6)
	return batch
}

func (m *motionBatch) appendQuad(index int, sample fluidui.MotionSample, kind float32) {
	r, g, b, a := paintcolor.NRGBAComponents(sample.Color)
	for _, corner := range [4][2]float32{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
		m.vertices = append(m.vertices, gpu.Vertex{
			SrcX: corner[0], SrcY: corner[1], ColorR: r, ColorG: g, ColorB: b, ColorA: a,
			Custom0: float32(sample.X), Custom1: float32(sample.Y), Custom2: float32(index), Custom3: kind,
		})
	}
}

func (m *motionBatch) order(order []uint32) bool {
	m.indices = m.indices[:0]
	for _, index := range order {
		if int(index) >= len(m.spans) {
			return false
		}
		span := m.spans[index]
		for first := span.first; first < span.end; first += 4 {
			m.indices = append(m.indices, first, first+1, first+2, first+1, first+3, first+2)
		}
	}
	return true
}

// DrawMotionParticles retains exact CPU depth ordering, while the vertex shader
// computes deformation, projection, trails, pulse and radius from static seeds.
// Ebitengine still uploads the cached vertex data; no pixels are read back.
func (b *Backend) DrawMotionParticles(bounds fluidui.Rect, field fluidui.MotionField, samples []fluidui.MotionSample, order []uint32) bool {
	if b.closed || field.Shape != "wails" || !validRect(bounds) || len(samples) == 0 || len(samples) > 16384 || len(order) != len(samples) {
		return false
	}
	if loadShader(&b.shared.motion, motionShader) != nil {
		return false
	}
	batch := b.motion
	if batch == nil || len(batch.samples) != len(samples) || &batch.samples[0] != &samples[0] || batch.trails != field.Trails {
		batch = newMotionBatch(samples, field.Trails)
		b.motion = batch
	}
	if !batch.order(order) {
		return false
	}
	if b.recording() {
		b.recCall(&Entry{Op: OpParticles, r: bounds, x: &particleCall{field: field, samples: samples, order: append([]uint32(nil), order...)}})
		defer b.recEnd()
	}
	b.Flush()
	b.inkEverywhere() // (the particles' extent is the shader's)
	if b.dry {
		return true
	}
	b.modify()
	physical := b.physical(bounds)
	// The vertex stage adds the origin of the destination itself, which is not zero while
	// a retained frame redraws one region.
	origin := b.origin.Add(b.destination.Bounds().Min)
	physical.X -= float64(origin.X)
	physical.Y -= float64(origin.Y)
	sy, cy := math.Sincos(field.Rotation)
	sp, cp := math.Sincos(field.Tilt)
	uniforms := b.clipUniforms()
	uniforms["MotionBounds"] = []float32{float32(physical.X), float32(physical.Y), float32(physical.W), float32(physical.H)}
	uniforms["MotionParams"] = []float32{float32(field.Time * (2 * math.Pi / 20)), float32(field.Spread), float32(field.Twist), float32(min(1.5, max(.42, min(bounds.W, bounds.H)/400)) * b.scale)}
	uniforms["MotionCamera"] = []float32{float32(sy), float32(cy), float32(sp), float32(cp)}
	b.destination.DrawTrianglesShader32(batch.vertices, batch.indices, b.shared.motion, &gpu.DrawTrianglesShaderOptions{Uniforms: uniforms})
	b.shared.stats.DrawCalls++
	b.shared.stats.Primitives += uint64(len(batch.indices) / 6)
	return true
}
