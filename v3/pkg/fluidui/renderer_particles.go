package fluidui

import (
	"image/color"

	"github.com/wailsapp/wails/v3/internal/fluidui/skia"
)

// motionParticleBatch crosses the Go/native boundary once for the dense Wails
// field. The native loop preserves the same depth order and per-particle effects.
func (r *Renderer) motionParticleBatch(particles []motionParticle, trails bool, trailStep, glowStep int) {
	if r.skia != nil {
		batch := make([]skia.Particle, len(particles))
		for i, p := range particles {
			batch[i] = skia.Particle{X: p.point[0], Y: p.point[1], Radius: p.radius, Trail: p.trail, TrailEnd: p.trailEnd, Color: argb(motionColor(p))}
			if trails && p.index%trailStep == 0 {
				batch[i].Flags |= skia.ParticleTrail
			}
			if p.index%glowStep == 0 && p.depth > -.25 {
				batch[i].Flags |= skia.ParticleGlow
			}
		}
		if r.skia.DrawParticles(batch) == nil {
			return
		}
	}
	// Cairo and older custom Skia bridges retain the ordinary vector path.
	var c, trail, glow color.NRGBA
	for _, p := range particles {
		c = motionColor(p)
		if trails && p.index%trailStep == 0 {
			trail = c
			trail.A = uint8(float64(c.A) * .2)
			r.line([][2]float64{p.trailEnd, p.trail, p.point}, p.radius*1.35, &trail)
		}
		if p.index%glowStep == 0 && p.depth > -.25 {
			glow = c
			glow.A = 28
			radius := p.radius * 2.8
			r.Fill(Rect{p.point[0] - radius, p.point[1] - radius, radius * 2, radius * 2}, radius, &glow)
		}
		r.Fill(Rect{p.point[0] - p.radius, p.point[1] - p.radius, p.radius * 2, p.radius * 2}, p.radius, &c)
	}
}
