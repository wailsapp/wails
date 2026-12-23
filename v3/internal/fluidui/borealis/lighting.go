package borealis

import (
	"cmp"
	"image/color"
	"math"
	"slices"

	"github.com/wailsapp/wails/v3/pkg/fluidui"
)

// Lighting draws Theme.Lights: up to four soft lights over the window. Under each, a raised surface
// is brighter on the side facing the light than on the far side, catches the light
// on the edge that faces it, is shaded on the opposite one, and casts a shadow away
// from it in two parts: a tight dark one where it meets the plane and a wide faint
// one from the light's size. A field is the same turned over: below the plane, in
// shadow under the edge that faces the light, its far lip lit.
//
// With several lights the strongest is the key light: it alone shades a surface
// from its near side to its far one, and darkens the edges facing away from it. The
// others are fill lights: each adds its own shadow, its colour in a sheen on the side
// facing it, and its own lit edges. Two lights from opposite sides then light both
// edges of a card, as they would.
//
// Everything here is a fill, a border, a two-colour gradient or a shadow, so it costs
// what any control's paint does and nothing moves with the pointer: a lit control is
// redrawn when it changes, as an unlit one is. None of it makes a picture on the CPU.

// lamp is a theme's light, resolved for painting.
type lamp struct {
	amount float64     // intensity, 0 to 2, 1 being a normal light
	ink    color.NRGBA // the light's colour, opaque
	// dx, dy point from a surface towards the light, on the screen: (0, -1) is above.
	dx, dy float64
	// angle is the light's, in degrees clockwise from above.
	angle float64
	// reach scales how far shadows fall: 1 for a light as high as it comes.
	reach float64
}

// rig is a theme's lights that are on, strongest first: the key light, then the fill
// lights. It is an array, so finding it costs a paint call nothing to allocate.
type rig struct {
	lamps [fluidui.MaxLights]lamp
	n     int
}

func rigOf(t fluidui.Theme) (rig, bool) {
	var g rig
	for _, light := range t.Lights {
		if l, ok := lampOf(light); ok {
			g.lamps[g.n] = l
			g.n++
		}
	}
	lit := g.lamps[:g.n]
	slices.SortStableFunc(lit, func(a, b lamp) int { return cmp.Compare(b.amount, a.amount) })
	return g, g.n > 0
}

func (g *rig) all() []lamp { return g.lamps[:g.n] }

func lampOf(l fluidui.Light) (lamp, bool) {
	amount := max(0, min(2, l.Intensity))
	if !(amount > 0) {
		return lamp{}, false
	}
	ink := l.Color
	if ink == (color.NRGBA{}) {
		ink = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	}
	ink.A = 255
	sin, cos := math.Sincos(l.Angle * math.Pi / 180)
	reach := 1.
	if l.Height > 0 {
		reach = 1 / max(.25, min(1, l.Height))
	}
	return lamp{amount: amount, ink: ink, dx: sin, dy: -cos, angle: l.Angle, reach: reach}, true
}

// toward moves c's colour towards to, keeping c's alpha.
func toward(c, to color.NRGBA, amount float64) color.NRGBA {
	a := c.A
	c = Mix(color.NRGBA{R: c.R, G: c.G, B: c.B, A: 255}, color.NRGBA{R: to.R, G: to.G, B: to.B, A: 255}, clampAmount(amount))
	c.A = a
	return c
}

func faded(c color.NRGBA, amount float64) color.NRGBA {
	c.A = uint8(math.Round(float64(c.A) * clampAmount(amount)))
	return c
}

var shadeInk = color.NRGBA{A: 255}

// shadow is a raised surface's shadow, contact and ambient, falling away from the
// light. elevation is 0 for a control on the plane and 1 for a panel.
func (l lamp) shadow(r *fluidui.Renderer, b fluidui.Rect, radius, elevation, amount float64) {
	t := r.Theme
	contact, ambient := .22, .14
	if t.Dark {
		contact, ambient = .38, .3
	}
	fall := func(d float64) (float64, float64) { return -l.dx * d * l.reach, -l.dy * d * l.reach }
	x, y := fall(2 + 3*elevation)
	spread := (4 + 10*elevation) * math.Sqrt(l.reach)
	r.Shadow(fluidui.Rect{X: b.X + x, Y: b.Y + y, W: b.W, H: b.H}, radius, spread, ShadowInk(t, ambient*amount))
	x, y = fall(1)
	r.Shadow(fluidui.Rect{X: b.X + x, Y: b.Y + y, W: b.W, H: b.H}, radius, 1.5, ShadowInk(t, contact*amount))
}

// fill paints fill brighter on the side facing the light, darker on the far side.
// sunken turns it over, for a field.
func (l lamp) fill(r *fluidui.Renderer, b fluidui.Rect, radius float64, fill color.NRGBA, amount float64, sunken bool) {
	if fill.A == 0 {
		return
	}
	up, down := .045, .04 // on a dark surface a little light reads as a lot
	if !r.Theme.Dark {
		up, down = .5, .025
	}
	near, far := toward(fill, l.ink, up*amount), toward(fill, shadeInk, down*amount)
	if sunken {
		near, far = toward(fill, shadeInk, down*1.4*amount), toward(fill, l.ink, up*.3*amount)
	}
	// An angled gradient's first stop is on the side its angle points away from.
	err := r.FillGradient(b, radius, fluidui.Gradient{Kind: fluidui.AngledGradient, X0: l.angle + 180, Stops: []fluidui.ColorStop{{Offset: 0, Color: near}, {Offset: 1, Color: far}}})
	if err != nil {
		r.Fill(b, radius, fill)
	}
}

// edge paints b's border lit: near on the edge facing the light, fading out a little
// way in, and far on the opposite edge, fading out sooner. A light at an angle lights
// two edges, each as much as it faces it. Each is one two-colour gradient over a band
// of the border, which a GPU renderer draws as it draws a border.
func (l lamp) edge(r *fluidui.Renderer, b fluidui.Rect, radius float64, near, far color.NRGBA) {
	if b.H < 4 || b.W < 4 || near.A == 0 && far.A == 0 {
		return
	}
	// band paints a strip reach deep at one end of an axis, ink at that end fading out;
	// angle is the CSS angle pointing from the lit end into the box.
	band := func(ink color.NRGBA, weight, reach float64, vertical, atStart bool) {
		ink = faded(ink, weight)
		if ink.A == 0 || weight < .05 {
			return
		}
		box, angle := fluidui.Rect{X: b.X - 1, Y: b.Y - 1, W: b.W + 2, H: reach + 1}, 180.
		switch {
		case vertical && !atStart:
			box.Y, angle = b.Y+b.H-reach, 0
		case !vertical && atStart:
			box, angle = fluidui.Rect{X: b.X - 1, Y: b.Y - 1, W: reach + 1, H: b.H + 2}, 90
		case !vertical:
			box, angle = fluidui.Rect{X: b.X + b.W - reach, Y: b.Y - 1, W: reach + 1, H: b.H + 2}, 270
		}
		_ = r.FillGradient(box, 0, fluidui.Gradient{Kind: fluidui.AngledGradient, X0: angle, Stops: []fluidui.ColorStop{{Offset: 0, Color: ink}, {Offset: 1, Color: faded(ink, 0)}}})
	}
	r.Clip(b, radius, func() {
		r.ClipOutside(b.Inset(1), max(0, radius-1), func() {
			for _, axis := range [2]struct {
				facing, length float64
				vertical       bool
			}{{l.dy, b.H, true}, {l.dx, b.W, false}} {
				reach := min(axis.length*.55, max(10, radius*2.5))
				lightAtStart := axis.facing < 0 // above, or to the left
				band(near, math.Abs(axis.facing), reach, axis.vertical, lightAtStart)
				band(far, math.Abs(axis.facing), reach*.6, axis.vertical, !lightAtStart)
			}
		})
	})
}

// raisedEdges are the colours a raised surface's border takes facing the light and
// away from it.
func (l lamp) raisedEdges(t fluidui.Theme, edge color.NRGBA, amount float64) (near, far color.NRGBA) {
	if t.Dark {
		// Against dark panels a near-white rim makes every control glow: a soft one.
		return faded(toward(edge, l.ink, .3), .5*amount), faded(toward(edge, shadeInk, .5), .5*amount)
	}
	return faded(l.ink, .9*amount), faded(toward(edge, shadeInk, .25), .7*amount)
}

// innerShadow shades a recess under its edges that face the light. Each edge's is the
// shadow of a slab just past it, falling inside, as strong as the edge faces the light.
func (l lamp) innerShadow(r *fluidui.Renderer, b fluidui.Rect, radius, strength float64) {
	const depth = 10.
	r.Clip(b.Inset(1), max(0, radius-1), func() {
		if w := math.Abs(l.dy); w >= .05 {
			slab := b.Inset(-depth)
			slab.Y += math.Copysign(b.H+depth+1, l.dy)
			r.Shadow(slab, 0, depth/2, ShadowInk(r.Theme, strength*w))
		}
		if w := math.Abs(l.dx); w >= .05 {
			slab := b.Inset(-depth)
			slab.X += math.Copysign(b.W+depth+1, l.dx)
			r.Shadow(slab, 0, depth/2, ShadowInk(r.Theme, strength*w))
		}
	})
}

// over lights a surface already painted at b, without painting b again: a sheen,
// the light's colour on the side facing it fading out across the surface, and the
// lit and shaded edges. A card's own fill and border stay exactly at its bounds,
// where an application's Background and Border find them. strength scales it: a
// card is broader than a control, and the same sheen over it reads as stronger.
func (l lamp) over(r *fluidui.Renderer, b fluidui.Rect, radius float64, edge color.NRGBA, strength float64, key bool) {
	t, amount := r.Theme, l.amount*strength
	sheen, shade := .035, .06
	if !t.Dark {
		sheen, shade = .35, .03
	}
	_ = r.FillGradient(b.Inset(1), max(0, radius-1), fluidui.Gradient{Kind: fluidui.AngledGradient, X0: l.angle + 180, Stops: []fluidui.ColorStop{
		{Offset: 0, Color: faded(l.ink, sheen*amount)},
		{Offset: 1, Color: faded(l.ink, 0)},
	}})
	_ = r.FillGradient(b.Inset(1), max(0, radius-1), fluidui.Gradient{Kind: fluidui.AngledGradient, X0: l.angle + 180, Stops: []fluidui.ColorStop{
		{Offset: 0, Color: faded(shadeInk, 0)},
		{Offset: 1, Color: faded(shadeInk, shade*amount)},
	}})
	near, far := l.raisedEdges(t, edge, amount)
	if !key {
		far = color.NRGBA{}
	}
	l.edge(r, b, radius, near, far)
}

// sheen is a fill light on a surface already painted: its colour on the side facing
// it, gone by the far side. On a field, below the plane, it lights the far side.
func (l lamp) sheen(r *fluidui.Renderer, b fluidui.Rect, radius, amount float64, sunken bool) {
	strength, angle := .035, l.angle+180
	if !r.Theme.Dark {
		strength = .3
	}
	if sunken {
		strength, angle = strength*.4, l.angle
	}
	_ = r.FillGradient(b, radius, fluidui.Gradient{Kind: fluidui.AngledGradient, X0: angle, Stops: []fluidui.ColorStop{
		{Offset: 0, Color: faded(l.ink, strength*amount)},
		{Offset: 1, Color: faded(l.ink, 0)},
	}})
}

// The rig paints what a lamp does, for each light that is on.

// shadow is every light's shadow. scale is how much of each light's strength.
func (g *rig) shadow(r *fluidui.Renderer, b fluidui.Rect, radius, elevation, scale float64) {
	for _, l := range g.all() {
		l.shadow(r, b, radius, elevation, l.amount*scale)
	}
}

// fill is the key light's shading across the surface, with a sheen for each other.
func (g *rig) fill(r *fluidui.Renderer, b fluidui.Rect, radius float64, fill color.NRGBA, scale float64, sunken bool) {
	for i, l := range g.all() {
		if i == 0 {
			l.fill(r, b, radius, fill, l.amount*scale, sunken)
			continue
		}
		if fill.A != 0 {
			l.sheen(r, b, radius, l.amount*scale, sunken)
		}
	}
}

// edges lights a raised surface's border by every light, shaded away from the key.
func (g *rig) edges(r *fluidui.Renderer, b fluidui.Rect, radius float64, edge color.NRGBA, scale float64) {
	for i, l := range g.all() {
		near, far := l.raisedEdges(r.Theme, edge, l.amount*scale)
		if i > 0 {
			far = color.NRGBA{}
		}
		l.edge(r, b, radius, near, far)
	}
}

// surface is Surface under the lights.
func (g *rig) surface(r *fluidui.Renderer, b fluidui.Rect, fill, edge color.NRGBA, radius float64, raised bool) {
	if raised {
		g.shadow(r, b, radius, 0, 1)
		g.fill(r, b, radius, fill, 1, false)
	} else {
		r.Fill(b, radius, fill)
	}
	r.Border(b, radius, 1, edge)
	if raised {
		g.edges(r, b, radius, edge, 1)
		return
	}
	// Pressed or chosen: flush with the plane, in shadow under each light's edge.
	for _, l := range g.all() {
		l.innerShadow(r, b, radius, .25*l.amount)
	}
}

// field is a field under the lights: below the plane, in shadow under the edge facing
// each, its far lip lit by each. Only the key light darkens the edge facing it.
func (g *rig) field(r *fluidui.Renderer, b fluidui.Rect, radius float64, fill, edge color.NRGBA, scale float64) {
	t := r.Theme
	g.fill(r, b, radius, fill, scale, true)
	r.Border(b, radius, 1, edge)
	inner := .3
	if !t.Dark {
		inner = .1
	}
	for i, l := range g.all() {
		amount := l.amount * scale
		l.innerShadow(r, b, radius, inner*amount)
		lip := faded(toward(edge, l.ink, .3), .35*amount)
		if !t.Dark {
			lip = faded(l.ink, amount)
		}
		shade := faded(toward(edge, shadeInk, .4), .7*amount)
		if i > 0 {
			shade = color.NRGBA{}
		}
		l.edge(r, b, radius, shade, lip)
	}
}

// over lights a surface already painted at b: see lamp.over.
func (g *rig) over(r *fluidui.Renderer, b fluidui.Rect, radius float64, edge color.NRGBA, strength float64) {
	for i, l := range g.all() {
		l.over(r, b, radius, edge, strength, i == 0)
	}
}

// knob is a raised round knob, such as a switch's: white, shaded by the key light and
// lit on its edge by each.
func (g *rig) knob(r *fluidui.Renderer, b fluidui.Rect, ink color.NRGBA) {
	radius := b.H / 2
	g.shadow(r, b, radius, 0, 1)
	for i, l := range g.all() {
		if i == 0 {
			l.fill(r, b, radius, ink, l.amount*2, false)
		}
		far := faded(shadeInk, .18*l.amount)
		if i > 0 {
			far = color.NRGBA{}
		}
		lit := faded(l.ink, l.amount)
		if r.Theme.Dark {
			lit = faded(l.ink, .5*l.amount)
		}
		l.edge(r, b, radius, lit, far)
	}
}
