package fluidui

import (
	"image/color"
	"math"
	"slices"
)

// MotionField describes a native, projected particle sculpture. Rotation and
// Tilt are radians; Time is seconds and the motion repeats every 20 seconds.
// The zero value draws a helix with 1440 particles. Grid and Trails are optional.
// Particle counts are bounded to between 64 and 4096 (16384 for the dense Wails flag); no
// history is retained between frames.
type MotionField struct {
	Shape                               string
	Time, Spread, Twist, Rotation, Tilt float64
	Count                               int
	Grid, Trails                        bool
}

type motionVector struct{ x, y, z float64 }

type motionParticle struct {
	point, previous, trail, trailEnd [2]float64
	surface                          [4][2]float64
	depth, radius, heat, pulse       float64
	index                            int
	connect, ribbon                  bool
	color                            color.NRGBA
}

func motionSetting(value, fallback, low, high float64) float64 {
	if !finite(value) {
		return fallback
	}
	return clamp(value, low, high)
}

func (f MotionField) normalized() MotionField {
	if f.Shape != "orbit" && f.Shape != "wave" && f.Shape != "wails" {
		f.Shape = "helix"
	}
	if !finite(f.Time) {
		f.Time = 0
	}
	f.Time = math.Mod(f.Time, 20)
	if f.Spread == 0 {
		f.Spread = 1
	}
	if f.Twist == 0 {
		f.Twist = 1
	}
	f.Spread = motionSetting(f.Spread, 1, .3, 1.8)
	f.Twist = motionSetting(f.Twist, 1, .2, 3)
	f.Rotation = motionSetting(f.Rotation, 0, -1e6, 1e6)
	f.Rotation = math.Remainder(f.Rotation, 2*math.Pi)
	f.Tilt = motionSetting(f.Tilt, 0, -math.Pi/2, math.Pi/2)
	if f.Count <= 0 {
		f.Count = 1440
		if f.Shape == "wails" {
			f.Count = 12000
		}
	}
	limit := 4096
	if f.Shape == "wails" {
		limit = 16384
	}
	f.Count = max(64, min(limit, f.Count))
	return f
}

// motionPosition samples ribbons rather than a random volume, preserving the
// sculpture's silhouette when its density changes or the timeline is scrubbed.
func motionPosition(f MotionField, row, lane, rows int, seconds float64) motionVector {
	u := float64(row) / float64(max(1, rows-1))
	phase := seconds * (2 * math.Pi / 20)
	switch f.Shape {
	case "wails":
		return motionWailsPosition(f, row*12+lane, seconds)
	case "orbit":
		band, strand := lane/4, float64(lane%4)/3-.5
		angle := u*2*math.Pi + phase
		radius := (.82 + strand*.14*f.Spread) * (1 + .06*math.Cos(3*angle+phase))
		x, y := radius*math.Cos(angle), radius*math.Sin(angle)
		plane := float64(band)*math.Pi/3 + .18*math.Sin(phase)
		z := (.1 + .06*f.Twist) * math.Sin(3*angle+phase)
		return motionVector{x, y*math.Cos(plane) - z*math.Sin(plane), y*math.Sin(plane) + z*math.Cos(plane)}
	case "wave":
		across := float64(lane)/11 - .5
		x := (u*2 - 1) * 1.35
		y := .35*math.Sin(x*3.2*f.Twist-phase*2+across*2.5) + .11*math.Sin(x*6+phase*3)
		return motionVector{x, y + across*.28, across * 1.45 * f.Spread}
	default:
		band, strand := lane/6, float64(lane%6)/5-.5
		angle := (u*2-1)*math.Pi*1.12*f.Twist + phase + float64(band)*math.Pi
		radius := (.62 + .11*math.Cos((u-.5)*math.Pi*2) + strand*.54*f.Spread)
		return motionVector{radius * math.Cos(angle), (u*2-1)*1.04 + .025*math.Sin(phase*2+strand*4), radius * math.Sin(angle)}
	}
}

func motionProject(b Rect, f MotionField, p motionVector) ([2]float64, float64) {
	yaw, pitch := f.Rotation+.38, f.Tilt-.14
	if f.Shape == "wails" {
		yaw, pitch = f.Rotation, f.Tilt
	}
	sy, cy := math.Sincos(yaw)
	sp, cp := math.Sincos(pitch)
	x := p.x*cy + p.z*sy
	yawDepth, z := motionCameraDepth(p, sy, cy, sp, cp)
	y := p.y*cp - yawDepth*sp
	if f.Shape == "helix" {
		// A fixed roll composes the tall ribbons diagonally. Orbit and tilt
		// remain camera controls around the actual three-dimensional surface.
		sr, cr := math.Sincos(-.4)
		x, y = x*cr-y*sr, x*sr+y*cr
	}
	perspective := 4.8 / (4.8 - z)
	scale := min(b.W, b.H) * .335
	if f.Shape == "wails" {
		scale = min(b.W*.43, b.H*.58)
	}
	return [2]float64{b.X + b.W*.5 + x*scale*perspective, b.Y + b.H*.485 - y*scale*perspective}, z
}

// motionCameraDepth shares exact depth arithmetic between CPU projection and
// GPU ordering. Explicit rounding of the pitch product preserves the default
// arm64/amd64 results and prevents different FMA grouping in amd64/v3 builds.
func motionCameraDepth(p motionVector, sy, cy, sp, cp float64) (yaw, depth float64) {
	yaw = float64(p.z*cy - p.x*sy)
	return yaw, p.y*sp + float64(yaw*cp)
}

func motionGeometry(b Rect, f MotionField) []motionParticle {
	rows := (f.Count + 11) / 12
	segmentStep := 1
	if rows > 80 {
		segmentStep = 2
	}
	particles := make([]motionParticle, f.Count)
	for index := range particles {
		row, lane := index/12, index%12
		position := motionPosition(f, row, lane, rows, f.Time)
		point, depth := motionProject(b, f, position)
		previousRow := max(0, row-segmentStep)
		if row == rows-1 && row%segmentStep != 0 {
			previousRow = row - row%segmentStep
		}
		var previous [2]float64
		if f.Shape != "wails" {
			previous, _ = motionProject(b, f, motionPosition(f, previousRow, lane, rows, f.Time))
		}
		p := motionParticle{point: point, previous: previous, depth: depth, index: index, connect: row > 0 && (row%segmentStep == 0 || row == rows-1)}
		p.heat = clamp((position.y-.3)/.8, 0, 1)
		if f.Shape == "wave" {
			p.heat = clamp((position.y-.08)/.37, 0, 1)
		}
		p.pulse = .5 + .5*math.Sin(float64(row)*.15-f.Time*(2*math.Pi/20)*2+float64(lane)*.37)
		p.radius = (.78 + .65*clamp((depth+1)/2, 0, 1) + .22*p.pulse) * clamp(min(b.W, b.H)/600, .8, 1.4)
		if f.Shape == "wails" {
			p.connect = false
			p.color = motionLogoPoint(index, f.Count).color
			p.radius = (1.3 + .35*p.pulse) * clamp(min(b.W, b.H)/400, .42, 1.5)
		}
		if f.Shape == "helix" && p.connect && lane%6 == 2 {
			p.ribbon = true
			firstLane := lane / 6 * 6
			for corner, sample := range [4][2]int{{previousRow, firstLane}, {previousRow, firstLane + 5}, {row, firstLane + 5}, {row, firstLane}} {
				p.surface[corner], _ = motionProject(b, f, motionPosition(f, sample[0], sample[1], rows, f.Time))
			}
		}
		if f.Trails && index%5 == 0 {
			p.trail, _ = motionProject(b, f, motionPosition(f, row, lane, rows, f.Time-.22))
			p.trailEnd, _ = motionProject(b, f, motionPosition(f, row, lane, rows, f.Time-.44))
		}
		particles[index] = p
	}
	sortMotionParticles(particles)
	return particles
}

// Sort compact depth keys, then apply the permutation in place. Swapping full
// 176-byte particles throughout comparison sorting costs more than the flag
// deformation itself; each particle moves only once during this final pass.
func sortMotionParticles(particles []motionParticle) {
	type depthKey struct {
		depth float64
		index int
	}
	order := make([]depthKey, len(particles))
	for i, p := range particles {
		order[i] = depthKey{p.depth, i}
	}
	slices.SortFunc(order, func(a, b depthKey) int {
		if a.depth < b.depth {
			return -1
		}
		if a.depth > b.depth {
			return 1
		}
		return particles[a.index].index - particles[b.index].index
	})
	for start := range order {
		if order[start].index < 0 {
			continue
		}
		saved, current := particles[start], start
		for {
			source := order[current].index
			order[current].index = -1
			if source == start {
				particles[current] = saved
				break
			}
			particles[current] = particles[source]
			current = source
		}
	}
}

func motionColor(p motionParticle) color.NRGBA {
	if p.color.A != 0 {
		return p.color
	}
	depth := clamp((p.depth+1.2)/2.4, 0, 1)
	cool := motionMix(rgb(0x229cb4), rgb(0xd6fffa), depth*.8+p.pulse*.2)
	warm := motionMix(rgb(0xec876b), rgb(0xffdc9c), p.heat)
	c := motionMix(cool, warm, clamp(p.heat*2, 0, 1))
	c.A = uint8(120 + depth*135)
	return c
}

func motionMix(a, b color.NRGBA, amount float64) color.NRGBA {
	amount = clamp(amount, 0, 1)
	return color.NRGBA{
		R: uint8(float64(a.R) + (float64(b.R)-float64(a.R))*amount),
		G: uint8(float64(a.G) + (float64(b.G)-float64(a.G))*amount),
		B: uint8(float64(a.B) + (float64(b.B)-float64(a.B))*amount),
		A: 255,
	}
}

// MotionField paints directly through the native vector renderer. The field
// owns an ink background independently of the surrounding UI's light/dark theme.
// Trails sample previous positions of the same mathematical particles; there
// is no accumulating framebuffer or random frame-to-frame state. The Wails
// study animates coloured points sampled from the original white-text SVG.
func (r *Renderer) MotionField(b Rect, f MotionField) {
	if !validRenderBounds(b) {
		return
	}
	f = f.normalized()
	glowStep, trailStep := 4, 5
	if f.Shape == "wails" {
		// Keep the light accents sparse as the cloth's filled density increases.
		glowStep *= max(1, f.Count/1800)
		trailStep *= max(1, f.Count/1800)
	}
	r.clip(b, 0, func() {
		r.Fill(b, 0, rgb(0x071016))
		r.motionBackdrop(b, f.Grid)
		if r.drawMotionParticles(b, f) {
			return
		}
		particles := motionGeometry(b, f)
		if f.Shape == "wails" {
			r.motionParticleBatch(particles, f.Trails, trailStep, glowStep)
			return
		}
		var c, surface, line, trail, glow color.NRGBA
		for _, p := range particles {
			c = motionColor(p)
			if p.ribbon {
				surface = c
				surface.A = uint8(10 + 13*clamp((p.depth+1)/2, 0, 1))
				r.Polygon(p.surface[:], &surface)
				surface.A = uint8(float64(c.A) * .32)
				r.line(p.surface[2:], .65, &surface)
			}
			if p.connect {
				line = c
				line.A = uint8(float64(c.A) * .4)
				r.line([][2]float64{p.previous, p.point}, .65, &line)
			}
			if f.Trails && p.index%trailStep == 0 {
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
	})
}

func (r *Renderer) motionBackdrop(b Rect, grid bool) {
	if grid {
		// A restrained ground plane gives depth cues without rotating with the
		// sculpture; its vanishing point stays fixed while the camera is dragged.
		vanish := [2]float64{b.X + b.W*.5, b.Y + b.H*.48}
		for i := -10; i <= 10; i++ {
			x := b.X + b.W*.5 + float64(i)*b.W*.13
			r.line([][2]float64{{vanish[0] + (x-vanish[0])*.17, b.Y + b.H*.62}, {x, b.Y + b.H}}, .6, color.NRGBA{R: 83, G: 132, B: 146, A: 24})
		}
		for _, fraction := range [...]float64{.62, .67, .73, .81, .91} {
			r.line([][2]float64{{b.X, b.Y + b.H*fraction}, {b.X + b.W, b.Y + b.H*fraction}}, .6, color.NRGBA{R: 83, G: 132, B: 146, A: 24})
		}
	}
	// Quiet registration marks hold the composition without competing with it.
	margin, arm := min(24., b.W/12, b.H/12), 9.
	for _, corner := range [][4]float64{{b.X + margin, b.Y + margin, 1, 1}, {b.X + b.W - margin, b.Y + margin, -1, 1}, {b.X + margin, b.Y + b.H - margin, 1, -1}, {b.X + b.W - margin, b.Y + b.H - margin, -1, -1}} {
		r.line([][2]float64{{corner[0] + corner[2]*arm, corner[1]}, {corner[0], corner[1]}, {corner[0], corner[1] + corner[3]*arm}}, 1, color.NRGBA{R: 102, G: 153, B: 167, A: 70})
	}
}
