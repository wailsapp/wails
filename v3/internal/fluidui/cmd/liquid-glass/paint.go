package main

import (
	"image/color"
	"math"

	"github.com/wailsapp/wails/v3/internal/fluidui/gpu"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/lucide"
)

func (d *glassDemo) paint(r *fluidui.Renderer) {
	r.Clear()
	mode := 0
	if d.scene == "music" {
		mode = 1
	} else if d.scene == "optics" {
		mode = 2
	}
	phase := 0.
	if d.animate {
		phase = d.ui.AnimationTime
	}
	// The backdrop itself is procedural GPU work: it is never a per-frame bitmap.
	target := d.backend.Image()
	sx := float64(target.Bounds().Dx()) / d.width
	op := &gpu.DrawRectShaderOptions{Uniforms: map[string]any{
		"Stage": []float32{float32(d.stage.X * sx), float32(d.stage.Y * sx), float32(d.stage.W * sx), float32(d.stage.H * sx)},
		"Mode":  mode, "Phase": float32(phase),
	}}
	target.DrawRectShader(target.Bounds().Dx(), target.Bounds().Dy(), d.backdrop, op)
	r.Text(fluidui.Rect{X: 36, Y: 23, W: 500, H: 38}, "Liquid Glass", 29, 600, ink(0x1d1d1f), false)
	if d.width >= 900 {
		r.Text(fluidui.Rect{X: d.width - 345, Y: 28, W: 309, H: 28}, "Apple reference studies · GPU rendering", 12, 400, ink(0x6e6e73), false)
	}
	for _, scene := range []string{"controls", "music", "optics"} {
		d.widgets["scene-"+scene].Variant = fluidui.Ghost
		if d.scene == scene {
			d.widgets["scene-"+scene].Variant = fluidui.Secondary
		}
	}
}

func (d *glassDemo) paintReference(r *fluidui.Renderer, b fluidui.Rect) {
	title := "Apple Developer · Applying Liquid Glass to custom views"
	if d.scene == "music" {
		title = "Apple WWDC25 · Apple Music dynamic tab bars"
	}
	if d.scene == "optics" {
		title = "Apple Human Interface Guidelines · Clear Liquid Glass material"
	}
	r.Text(b, title, 12, 500, ink(0x626269), false)
}

func (d *glassDemo) paintStudy(r *fluidui.Renderer, b fluidui.Rect) {
	// Keep even the thickest material's shadow inside the study canvas.
	d.backend.Clip(b, 20, func() { d.paintStudyContent(r, b) })
}

func (d *glassDemo) paintStudyContent(r *fluidui.Renderer, b fluidui.Rect) {
	options := d.material
	if d.scene == "controls" {
		scale := math.Min(b.W/700, b.H/370)
		radius := 120 * scale
		separation := d.separation
		// Smoothly approach the requested spacing as Update advances the clock.
		dt := math.Max(0, math.Min(.05, d.ui.AnimationTime-d.lastTime))
		d.currentSeparation += (separation - d.currentSeparation) * (1 - math.Exp(-dt*12))
		d.lastTime = d.ui.AnimationTime
		dx := 120 * scale * d.currentSeparation
		cy := b.Y + b.H/2
		centers := []float64{b.X + b.W/2 - dx, b.X + b.W/2 + dx}
		shapes := []fluidui.GlassRegion{
			{Bounds: fluidui.Rect{X: centers[0] - radius, Y: cy - radius, W: radius * 2, H: radius * 2}, Radius: radius},
			{Bounds: fluidui.Rect{X: centers[1] - radius, Y: cy - radius, W: radius * 2, H: radius * 2}, Radius: radius},
		}
		options.MergeDistance = 86 * scale
		r.LiquidGlassGroup(shapes, options)
		size := radius * .98
		d.icon(fluidui.Rect{X: centers[0] - size/2, Y: cy - size/2, W: size, H: size}, "scribble", ink(0x090909))
		d.icon(fluidui.Rect{X: centers[1] - size/2, Y: cy - size/2, W: size, H: size}, "eraser", ink(0x090909))
	} else if d.scene == "optics" {
		diameter := math.Min(b.H*.8, b.W*.47)
		options.Radius = diameter / 2
		r.LiquidGlass(fluidui.Rect{X: b.X + b.W/2 - diameter/2, Y: b.Y + b.H/2 - diameter/2, W: diameter, H: diameter}, options)
	} else {
		d.paintMusicContent(r, b)
	}
}

func (d *glassDemo) paintMusicContent(r *fluidui.Renderer, b fluidui.Rect) {
	r.Text(fluidui.Rect{X: b.X + 38, Y: b.Y + 24, W: b.W - 240, H: 40}, "Recently played", 27, 650, ink(0x222222), false)
	r.Text(fluidui.Rect{X: b.X + b.W - 176, Y: b.Y + 34, W: 140, H: 24}, "Photos from Unsplash", 12, 400, ink(0x626269), false)
	offset := 0.
	if d.animate {
		offset = math.Sin(d.ui.AnimationTime*.5) * 40
	}
	size := (b.W - 110) / 4
	height := size
	titles := []string{"Open Skies", "Daylight", "Sunday Club", "All the way home", "Golden Hour", "A little closer", "After the rain", "Evening light"}
	// The artwork moves behind the floating controls, below a fixed heading.
	d.backend.Clip(fluidui.Rect{X: b.X, Y: b.Y + 72, W: b.W, H: math.Max(0, b.H-72)}, 0, func() {
		for i, name := range titles {
			x := b.X + 40 + float64(i%4)*(b.W-80)/4
			y := b.Y + 78 + float64(i/4)*(height+48) + offset
			art := fluidui.Rect{X: x, Y: y, W: size, H: height}
			_ = r.DrawBitmap(art, d.photos[i], fluidui.ImageCover, 9)
			r.Text(fluidui.Rect{X: x, Y: y + height + 4, W: size, H: 30}, name, 14, 500, ink(0x292929), false)
		}
	})
}

func (d *glassDemo) paintAlbum(r *fluidui.Renderer, b fluidui.Rect) {
	_ = r.DrawBitmap(b, d.photos[4], fluidui.ImageCover, math.Min(9, b.W*.08))
}

func (d *glassDemo) paintTab(r *fluidui.Renderer, b fluidui.Rect, index int, label string) {
	c := ink(0x242424)
	if d.selected == index {
		r.Fill(b.Inset(1), b.H/2, color.NRGBA{R: 110, G: 110, B: 115, A: 28})
		c = ink(0xf4345c)
	}
	size := math.Min(30, b.H*.4)
	d.icon(fluidui.Rect{X: b.X + b.W/2 - size/2, Y: b.Y + b.H*.13, W: size, H: size}, []string{"home", "new", "radio", "library"}[index], c)
	r.Text(fluidui.Rect{X: b.X, Y: b.Y + b.H*.58, W: b.W, H: b.H * .26}, label, math.Min(12, b.H*.16), 600, c, true)
}

func (d *glassDemo) icon(b fluidui.Rect, name string, c color.NRGBA) {
	s := math.Min(b.W, b.H) * .62
	if name == "scribble" || name == "eraser" {
		s = math.Min(b.W, b.H)
	}
	x, y := b.X+(b.W-s)/2, b.Y+(b.H-s)/2
	if glyph := musicGlyph(name); glyph.Valid() {
		d.backend.DrawIcon(fluidui.Rect{X: x, Y: y, W: s, H: s}, glyph, 2*s/24, c)
		return
	}
	line := func(points [][2]float64, w float64) {
		p := make([][2]float64, len(points))
		for i, q := range points {
			p[i] = [2]float64{x + q[0]*s, y + q[1]*s}
		}
		d.backend.Line(p, w*s, c)
	}
	poly := func(points [][2]float64) {
		p := make([][2]float64, len(points))
		for i, q := range points {
			p[i] = [2]float64{x + q[0]*s, y + q[1]*s}
		}
		d.backend.Polygon(p, c)
	}
	switch name {
	case "scribble":
		points := [][2]float64{}
		for _, curve := range [][8]float64{{.09, .62, .72, -.06, .92, -.05, .58, .48}, {.58, .48, .05, 1.18, .38, .87, .68, .55}, {.68, .55, .99, .28, .96, .61, .82, .81}, {.82, .81, .72, 1.06, .84, .99, .95, .9}} {
			for i := 0; i <= 18; i++ {
				t := float64(i) / 18
				u := 1 - t
				points = append(points, [2]float64{u*u*u*curve[0] + 3*u*u*t*curve[2] + 3*u*t*t*curve[4] + t*t*t*curve[6], u*u*u*curve[1] + 3*u*u*t*curve[3] + 3*u*t*t*curve[5] + t*t*t*curve[7]})
			}
		}
		line(points, .09)
	case "eraser":
		poly([][2]float64{{.13, .43}, {.58, .01}, {.66, .01}, {.98, .34}, {.98, .42}, {.59, .84}})
		poly([][2]float64{{.08, .5}, {.51, .91}, {.41, .99}, {.32, .99}, {.01, .68}, {.01, .59}})
	}
}

// musicGlyph maps app actions to canonical Lucide names. The two Apple
// reference study silhouettes above remain bespoke shapes.
func musicGlyph(name string) lucide.Icon {
	switch name {
	case "play":
		return lucide.Play
	case "pause":
		return lucide.Pause
	case "next":
		return lucide.SkipForward
	case "search":
		return lucide.Search
	case "home":
		return lucide.House
	case "new":
		return lucide.AudioLines
	case "radio":
		return lucide.Radio
	case "library":
		return lucide.Library
	}
	return lucide.Invalid
}
