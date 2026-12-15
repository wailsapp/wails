package fluidui

import (
	"image/color"
	"math"
	"slices"
)

// MotionSample is an undeformed Wails logo particle. Coordinates are centered,
// y upwards, normalized by the longest side of the source artwork.
type MotionSample struct {
	X, Y  float64
	Color color.NRGBA
}

// MotionParticleBackend optionally moves Wails deformation and projection to
// the GPU. DrawMotionParticles receives normalized settings and logical bounds
// within the renderer's active clip, after the background has been painted.
// Samples are immutable and retain their backing storage while Count is unchanged.
// Order contains sample indices sorted from far to near, with index breaking ties;
// it is borrowed only for this call. Return false without drawing to use the CPU
// geometry fallback. Implementations must not read a frame back from the GPU.
type MotionParticleBackend interface {
	DrawMotionParticles(bounds Rect, field MotionField, samples []MotionSample, order []uint32) bool
}

type motionGPUCache struct {
	samples []MotionSample
	depths  []float64
	order   []uint32
}

func (c *motionGPUCache) prepareFrame(f MotionField) {
	if len(c.samples) != f.Count {
		// Retain only the current count so density scrubbing has bounded memory.
		// A new backing array also preserves any backend's immutable sample key.
		c.samples = make([]MotionSample, f.Count)
		c.depths = slices.Grow(c.depths[:0], f.Count)[:f.Count]
		c.order = slices.Grow(c.order[:0], f.Count)[:f.Count]
		for i := range c.samples {
			point := motionLogoPoint(i, f.Count)
			c.samples[i] = MotionSample{X: point.x, Y: point.y, Color: point.color}
			c.order[i] = uint32(i)
		}
	}
	sy, cy := math.Sincos(f.Rotation)
	sp, cp := math.Sincos(f.Tilt)
	for i, sample := range c.samples {
		position := motionFlagPosition(f, sample.X, sample.Y, f.Time)
		_, c.depths[i] = motionCameraDepth(position, sy, cy, sp, cp)
	}
	// Nearby frames usually retain most of their depth order. The total
	// depth/index comparator still handles arbitrary seeks and camera changes.
	slices.SortFunc(c.order, func(a, b uint32) int {
		if c.depths[a] < c.depths[b] {
			return -1
		}
		if c.depths[a] > c.depths[b] {
			return 1
		}
		return int(a) - int(b)
	})
}

func (r *Renderer) drawMotionParticles(b Rect, f MotionField) bool {
	if f.Shape != "wails" {
		return false
	}
	backend, ok := r.gpu.(MotionParticleBackend)
	if !ok {
		return false
	}
	r.motionGPU.prepareFrame(f)
	return backend.DrawMotionParticles(b, f, r.motionGPU.samples, r.motionGPU.order)
}
