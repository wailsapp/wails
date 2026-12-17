//go:build linux || darwin || windows

package skia

import (
	"fmt"
	"math"
	"runtime"
	"unsafe"
)

// DrawParticles borrows a depth-sorted batch for one synchronous native call.
// It preserves each particle's trail, glow and dot order and literal ARGB colour.
// Older custom libraries can omit this optional ABI and use the caller's fallback.
func (s *Surface) DrawParticles(particles []Particle) error {
	if s == nil || s.native == 0 || s.api.DrawParticles == nil {
		return fmt.Errorf("native particle batches are unavailable")
	}
	if len(particles) > 16384 {
		return fmt.Errorf("particle batch exceeds 16384 particles")
	}
	if len(particles) == 0 {
		return nil
	}
	for _, p := range particles {
		if p.Radius <= 0 || p.Flags & ^uint32(ParticleTrail|ParticleGlow) != 0 {
			return fmt.Errorf("invalid particle radius or flags")
		}
		for _, v := range [...]float64{p.X, p.Y, p.Radius, p.Trail[0], p.Trail[1], p.TrailEnd[0], p.TrailEnd[1]} {
			if math.IsNaN(v) || math.IsInf(v, 0) || math.Abs(v) > 1e8 {
				return fmt.Errorf("invalid particle coordinates")
			}
		}
	}
	var pin runtime.Pinner
	pin.Pin(&particles[0])
	defer pin.Unpin()
	s.api.DrawParticles(s.canvas, &particles[0], int32(len(particles)))
	runtime.KeepAlive(particles)
	return nil
}

// Keep the Go ABI assertions beside the type; the bridge asserts the same offsets.
var (
	_ [64 - unsafe.Sizeof(Particle{})]byte
	_ [unsafe.Sizeof(Particle{}) - 64]byte
	_ [56 - unsafe.Offsetof(Particle{}.Color)]byte
	_ [unsafe.Offsetof(Particle{}.Color) - 56]byte
	_ [60 - unsafe.Offsetof(Particle{}.Flags)]byte
	_ [unsafe.Offsetof(Particle{}.Flags) - 60]byte
)
