package fluidui

import (
	"math"
)

func (r *Renderer) TabsList(b Rect, variant Variant) {
	if variant != Line {
		r.Fill(b.pixelSnapped(), r.Theme.Corner(RadiusLG), r.Theme.Muted)
	}
}

func (r *Renderer) TabTrigger(b Rect, text string, variant Variant, s State) {
	r.TabTriggerWithIcons(b, text, variant, s, IconSlots{})
}

func (r *Renderer) TabTriggerWithIcons(b Rect, text string, variant Variant, s State, icons IconSlots) {
	r.tabTriggerIcons(b, text, variant, s, false, icons)
}

func (r *Renderer) tabTrigger(b Rect, text string, variant Variant, s State, vertical bool) {
	r.tabTriggerIcons(b, text, variant, s, vertical, IconSlots{})
}

func (r *Renderer) tabTriggerIcons(b Rect, text string, variant Variant, s State, vertical bool, icons IconSlots) {
	r.control(b, r.Theme.Corner(RadiusMD), s, func() {
		fg := alpha(r.Theme.Foreground, .6)
		if r.Theme.Dark {
			fg = r.Theme.MutedForeground
		}
		fg = mixColor(fg, r.Theme.Foreground, max(s.hoverAmount(), s.checkedAmount()))
		// The selected highlight is drawn once: by the shared sliding indicator
		// when the UI animates selection, otherwise here. (A second, unconditional
		// copy of it used to repaint the destination tab and hid the slide.)
		if s.Checked && !s.sharedIndicator {
			if vertical && variant == Line {
				r.Fill(Rect{b.X + b.W + 2, b.Y + 1, 2, b.H - 2}, 0, r.Theme.Foreground)
			} else {
				r.tabIndicator(b, variant)
			}
		}
		if vertical {
			b.X += 9
			b.W -= 18
		}
		style := tabLabelStyle
		if vertical {
			style.centered = false
		}
		r.iconLabel(b, text, icons, style, fg)
	})
}

func (r *Renderer) AccordionTrigger(b Rect, text string, s State) {
	r.AccordionTriggerWithIcons(b, text, s, IconSlots{})
}

// AccordionTriggerWithIcons leaves the disclosure arrow in its own end slot.
func (r *Renderer) AccordionTriggerWithIcons(b Rect, text string, s State, icons IconSlots) {
	r.control(b, r.Theme.Corner(RadiusMD), s, func() {
		style := menuLabelStyle
		style.weight = 500
		label := r.iconLabel(Rect{b.X, b.Y + 16, max(0, b.W-32), 20}, text, icons, style, r.Theme.Foreground)
		points := [][2]float64{{6, 9}, {12, 15}, {18, 9}}
		sine, cosine := math.Sincos(math.Pi * s.checkedAmount())
		for i, p := range points {
			x, y := p[0]-12, p[1]-12
			points[i] = [2]float64{12 + x*cosine - y*sine, 12 + x*sine + y*cosine}
		}
		r.svgLine(b.X+b.W-16, b.Y+18, 16, points, r.Theme.MutedForeground)
		if amount := s.hoverAmount(); amount > 0 {
			width, _ := r.Measure(text, 14, 500)
			r.Fill(Rect{label.X, b.Y + b.H/2 + 9, min(width, label.W), 1}, 0, alpha(r.Theme.Foreground, amount))
		}
	})
}

func (r *Renderer) AccordionContent(b Rect, text string) {
	r.clip(b, 0, func() {
		for i, line := range r.WrapText(text, b.W, 14, 400) {
			r.Text(Rect{b.X, b.Y + float64(i)*20, b.W, 20}, line, 14, 400, r.Theme.Foreground, false)
		}
	})
}

func (r *Renderer) Textarea(b Rect, value, placeholder string, s State) {
	size, lineHeight := r.editorTypography()
	r.textareaFrame(b, s, func() {
		fg := r.Theme.Foreground
		if value == "" {
			value = placeholder
			fg = r.Theme.MutedForeground
		}
		r.clip(b.Inset(1), max(0, r.Theme.Corner(RadiusMD)-1), func() {
			for i, line := range r.WrapText(value, b.W-26, size, 400) {
				r.Text(Rect{b.X + 13, b.Y + 9 + float64(i)*lineHeight, b.W - 26, lineHeight}, line, size, 400, fg, false)
			}
		})
	})
}

// WrapText preserves whitespace and explicit LF/CRLF line breaks. Long words
// wrap only between graphemes; an oversized grapheme stays whole.
func (r *Renderer) WrapText(text string, width, size float64, weight int) []string {
	return wrapMeasuredText(text, width, func(s string) float64 {
		width, _ := r.Measure(s, size, weight)
		return width
	})
}
