package fluidui

import (
	"image/color"
	"math"
)

// Kbd draws an inline keyboard shortcut. Kbd groups use a row flex container
// with a four-pixel gap, so each key retains its own natural width.
func (r *Renderer) Kbd(b Rect, text string) {
	var background, foreground color.Color = r.Theme.Muted, r.Theme.MutedForeground
	if r.inTooltip {
		opacity := .2
		if r.Theme.Dark {
			opacity = .1
		}
		background, foreground = alpha(r.Theme.Foreground, opacity), r.Theme.Foreground // (in a tooltip, its ink)
	}
	r.Fill(b, r.Theme.Corner(RadiusSM), background)
	r.Text(b, text, 12, 500, foreground, true)
}

// Spinner uses the upstream Loader2 arc. Phase is measured in clockwise turns;
// the widget uses UI.AnimationTime plus Value for deterministic phase offsets.
func (r *Renderer) Spinner(b Rect, phase float64) {
	if math.IsNaN(phase) || math.IsInf(phase, 0) {
		phase = 0
	}
	size := min(b.W, b.H)
	cx, cy := b.X+b.W/2, b.Y+b.H/2
	points := make([][2]float64, 97)
	for i := range points {
		angle := -math.Pi/2 + math.Mod(phase, 1)*2*math.Pi - float64(i)/96*1.5*math.Pi
		points[i] = [2]float64{cx + size*.375*math.Cos(angle), cy + size*.375*math.Sin(angle)}
	}
	r.line(points, size/12, r.Theme.Foreground)
}

// Empty draws the header/media recipe. Applications place action widgets below
// it in a flex column; this method reserves no space for application actions.
func (r *Renderer) Empty(b Rect, title, description, icon string) {
	r.EmptyWithIcons(b, title, description, IconSlots{legacy: icon})
}

// EmptyWithIcons uses the leading icon as the component media slot.
func (r *Renderer) EmptyWithIcons(b Rect, title, description string, icons IconSlots) {
	width := max(0, min(384, b.W-48))
	lines := r.WrapText(description, width, 14, 400)
	if description == "" {
		lines = nil
	}
	height := 28.
	if len(lines) > 0 {
		height += 8 + float64(len(lines))*22.75
	}
	if icons.hasLeading() {
		height += 56
	}
	y := b.Y + (b.H-height)/2
	if icons.hasLeading() {
		media := Rect{b.X + (b.W-40)/2, y, 40, 40}
		r.Fill(media, r.Theme.Corner(RadiusLG), r.Theme.Muted)
		r.slotIcon(media.Inset(8), icons.Leading, icons.legacy, icons.Options, r.Theme.Foreground)
		y += 56
	}
	titleWidth, _ := r.Measure(title, 18, 500)
	titleWidth -= max(0, float64(len([]rune(title))-1)) * .45
	r.trackedText(Rect{b.X + (b.W-titleWidth)/2, y, titleWidth, 28}, title, 18, 500, r.Theme.Foreground, -.45)
	y += 36
	for _, line := range lines {
		r.Text(Rect{b.X + (b.W-width)/2, y, width, 22.75}, line, 14, 400, r.Theme.MutedForeground, true)
		y += 22.75
	}
}

// Item draws the default-size title/description/icon recipe. Outline adds the
// component border; Secondary selects its upstream muted background variant.
func (r *Renderer) Item(b Rect, title, description, icon string, variant Variant) {
	r.ItemWithIcons(b, title, description, variant, IconSlots{legacy: icon})
}

// ItemWithIcons uses the leading icon as the component media slot.
func (r *Renderer) ItemWithIcons(b Rect, title, description string, variant Variant, icons IconSlots) {
	if variant == Outline {
		r.Border(b, r.Theme.Corner(RadiusSM), 1, r.Theme.Border)
	} else if variant == Secondary {
		r.Fill(b, r.Theme.Corner(RadiusSM), alpha(r.Theme.Muted, .5))
	}
	x, width := b.X+17, max(0, b.W-34)
	if icons.hasLeading() {
		media := Rect{x, b.Y + (b.H-32)/2, 32, 32}
		if description != "" {
			media.Y = b.Y + 19
		}
		r.box(media, r.Theme.Corner(RadiusSM), r.Theme.Muted, r.Theme.Border)
		r.slotIcon(media.Inset(8), icons.Leading, icons.legacy, icons.Options, r.Theme.Foreground)
		x, width = x+48, max(0, width-48)
	}
	lines := r.WrapText(description, width, 14, 400)
	if description == "" {
		lines = nil
	}
	if len(lines) > 2 {
		lines = lines[:2]
		last := []rune(lines[1])
		for len(last) > 0 {
			measured, _ := r.Measure(string(last)+"…", 14, 400)
			if measured <= width {
				break
			}
			last = last[:len(last)-1]
		}
		lines[1] = string(last) + "…"
	}
	height := 19.25
	if len(lines) > 0 {
		height += 4 + float64(len(lines))*21
	}
	y := b.Y + (b.H-height)/2
	r.clip(b.Inset(17), 0, func() {
		r.Text(Rect{x, y, width, 19.25}, title, 14, 500, r.Theme.Foreground, false)
		y += 23.25
		for _, line := range lines {
			r.Text(Rect{x, y, width, 21}, line, 14, 400, r.Theme.MutedForeground, false)
			y += 21
		}
	})
}
