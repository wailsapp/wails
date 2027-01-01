package fluidui

import (
	"image/color"
)

// motionParticleBatch crosses the Go/native boundary once for the dense Wails
// field. The native loop preserves the same depth order and per-particle effects.
func (r *Renderer) motionParticleBatch(particles []motionParticle, trails bool, trailStep, glowStep int) {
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
